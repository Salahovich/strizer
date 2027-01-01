package desk

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Salahovich/strizer/internal/advise"
	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/model"
)

// The states of a review.
const (
	Working = "working"
	Done    = "done"
	Stopped = "stopped"
	Failed  = "failed"
)

// trail is which folders of a scan somebody has opened.
type trail struct {
	scan    int64
	folders map[int32]bool
}

// Begin starts to follow a review that Strizer has asked for.
func (d *Desk) Begin(drive, by, name, note string) {
	d.mu.Lock()
	d.reviews[drive] = &model.Review{By: by, Agent: name, Drive: drive, Note: note, Since: time.Now().UnixMilli(), State: Working, Steps: []model.Act{}}
	delete(d.opened, name+drive)
	d.mu.Unlock()
	d.happened()
}

// Thinks notes what the agent says while it works.
func (d *Desk) Thinks(drive, thought string) {
	d.mu.Lock()
	if review := d.reviews[drive]; review != nil && review.State == Working {
		review.Thought = thought
	}
	d.mu.Unlock()
	d.happened()
}

// Spends notes what it has cost so far.
func (d *Desk) Spends(drive string, spent model.Spent) {
	d.mu.Lock()
	if review := d.reviews[drive]; review != nil && review.State == Working {
		review.Spent = spent
	}
	d.mu.Unlock()
	d.happened()
}

// End notes how a review went. What the same agent has said before is replaced by it.
func (d *Desk) End(drive, words string, err error) {
	d.mu.Lock()
	review := d.reviews[drive]
	if review == nil {
		d.mu.Unlock()
		return
	}
	review.Until, review.Thought, review.Words, review.State = time.Now().UnixMilli(), "", advise.Last(words), Done
	switch {
	case errors.Is(err, context.Canceled):
		review.State = Stopped
	case err != nil:
		review.State, review.Problem = Failed, err.Error()
	case len(review.Steps) == 0:
		// Without a single question it knows nothing, whatever it says.
		review.State, review.Problem = Failed, review.Agent+" ended without looking at anything. It said: "+words
	}
	kept := *review
	kept.Steps = slices.Clone(review.Steps)
	d.mu.Unlock()
	// Replace any older agent's results once a review completes or is stopped mid-work,
	// so only the latest finished or cancelled AI run is shown (never mixing two agents).
	if kept.State == Done || kept.State == Stopped {
		_ = d.drives.DismissBefore(drive, "", time.UnixMilli(kept.Since))
	}
	_ = d.drives.KeepReview(kept)
	d.happened()
}

// Review is the last one of a drive, or nil.
func (d *Desk) Review(drive string) *model.Review {
	d.mu.Lock()
	defer d.mu.Unlock()
	review := d.reviews[drive]
	if review == nil {
		return nil
	}
	copied := *review
	copied.Steps = append([]model.Act{}, review.Steps...)
	return &copied
}

// Reviews are the last ones of all drives, the newest first.
func (d *Desk) Reviews() []model.Review {
	d.mu.Lock()
	defer d.mu.Unlock()
	list := []model.Review{}
	for _, review := range d.reviews {
		copied := *review
		copied.Steps = append([]model.Act{}, review.Steps...)
		list = append(list, copied)
	}
	slices.SortFunc(list, func(a, b model.Review) int { return cmp.Compare(b.Since, a.Since) })
	return list
}

// note adds an act to the review that it belongs to, or to what agents did in their own apps.
func (d *Desk) note(request agent.Request, act model.Act) {
	act.At, act.Agent = time.Now().UnixMilli(), request.Agent
	add := func(list []model.Act) []model.Act {
		return append([]model.Act{act}, list[:min(len(list), mostSteps-1)]...)
	}
	d.mu.Lock()
	mine := false
	if request.Review {
		for _, review := range d.reviews {
			if review.State == Working && review.Agent == request.Agent {
				review.Steps, mine = add(review.Steps), true
			}
		}
	}
	if !mine {
		d.steps = add(d.steps)
	}
	d.mu.Unlock()
	d.happened()
}

// open notes that an agent has seen what is in some folders, and says how much of the drive that is.
func (d *Desk) open(request agent.Request, drive string, folders []int32) (covered float64, left []model.File) {
	var scan int64
	for _, volume := range d.drives.State().Volumes {
		if volume.ID == drive {
			scan = volume.ScannedAt
		}
	}
	d.mu.Lock()
	key := request.Agent + drive
	if d.opened[key] == nil || d.opened[key].scan != scan {
		// The numbers of folders are only good for one scan.
		d.opened[key] = &trail{scan, map[int32]bool{0: true}}
	}
	opened := map[int32]bool{}
	for _, id := range folders {
		d.opened[key].folders[id] = true
	}
	for id := range d.opened[key].folders {
		opened[id] = true
	}
	d.mu.Unlock()
	covered, left, err := d.drives.Cover(drive, opened)
	if err != nil {
		return 0, nil
	}
	d.mu.Lock()
	if review := d.reviews[drive]; request.Review && review != nil && review.State == Working {
		review.Covered = cmp.Or(max(review.Covered, covered), 0)
	}
	d.mu.Unlock()
	d.happened()
	return covered, left
}

// enough is how much of a drive a review should have looked at.
const enough = 0.8

// goOn says what is left to look at. Small models like to end after their first finds, and they
// listen to what they have read last.
func (d *Desk) goOn(request agent.Request) string {
	drive := ""
	d.mu.Lock()
	for id, review := range d.reviews {
		if review.State == Working && review.Agent == request.Agent {
			drive = id
		}
	}
	d.mu.Unlock()
	if drive == "" {
		return ""
	}
	covered, left := d.open(request, drive, nil)
	if covered >= enough || len(left) == 0 {
		return ""
	}
	limit := min(len(left), 5)
	text := fmt.Sprintf("\n\nCovered %.0f%% of %s. Open remaining big folders in parallel with list_folder (depth 2):\n", covered*100, drive)
	for _, file := range left[:limit] {
		text += "  " + described(file, file.Path) + "\n"
	}
	return text
}
