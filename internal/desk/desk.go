// Package desk answers what agents ask, with what the engine knows. It is the
// only way from an agent to the engine, and it has no answer that deletes.
package desk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Salahovich/strizer/internal/advise"
	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/engine"
	"github.com/Salahovich/strizer/internal/leads"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
)

const (
	usual, most = 30, 100
	mostAdvice  = 20
	mostSteps   = 120
	mostCloser  = 20
)

// Drives is all that an agent can reach of the engine. Nothing in here changes
// a file, so no answer can either, whatever an agent asks. Keep it that way.
type Drives interface {
	Settings() model.Settings
	State() model.State
	Scan(ctx context.Context, volume string) error
	Compare(ctx context.Context, volume string) error
	Overview(volume string) (model.Overview, error)
	Findings(volume string) ([]model.Finding, error)
	Programs() []disk.Program
	Leads(volume string) ([]leads.Lead, error)
	Describe(volume string, files []scan.ID) ([]model.File, error)
	LookClosely(path string) (engine.Close, error)
	Cover(volume string, opened map[int32]bool) (float64, []model.File, error)
	Folder(volume string, id int32) (model.Folder, error)
	Large(volume string, filter model.Filter) ([]model.File, error)
	Twins(volume string) (engine.TwinList, error)
	At(path string) (volume string, id int32, err error)
	Advise(agent string, tip model.Tip) (note string, err error)
	DismissBefore(volume, agent string, at time.Time) error
	LastReviews() map[string]model.Review
	KeepReview(review model.Review) error
}

// Desk can be used by many agents at once.
type Desk struct {
	drives Drives
	// happened is called after every step.
	happened func()

	mu    sync.Mutex
	steps []model.Act
	// asked is when the last question came.
	asked time.Time
	// reviews are the last ones, one for each drive.
	reviews map[string]*model.Review
	// opened are the folders that somebody has looked into, for each agent and drive.
	opened map[string]*trail
	// comparing ends when a search for duplicates does. An agent may ask again meanwhile.
	comparing map[string]chan error
}

// New answers with what some drives have.
func New(drives Drives, happened func()) *Desk {
	d := &Desk{drives: drives, happened: happened, asked: time.Now(), reviews: map[string]*model.Review{}, opened: map[string]*trail{}, comparing: map[string]chan error{}}
	for drive, review := range drives.LastReviews() {
		// Those of earlier versions were longer.
		review.Words = advise.Last(review.Words)
		d.reviews[drive] = &review
	}
	return d
}

// Quiet is how long nobody has asked anything.
func (d *Desk) Quiet() time.Duration {
	d.mu.Lock()
	defer d.mu.Unlock()
	return time.Since(d.asked)
}

// Steps are the last things that agents did in their own apps, the newest first.
func (d *Desk) Steps() []model.Act {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]model.Act{}, d.steps...)
}

// Answer is what agent.Listen needs.
func (d *Desk) Answer(ctx context.Context, request agent.Request) agent.Reply {
	d.mu.Lock()
	d.asked = time.Now()
	d.mu.Unlock()
	if !d.drives.Settings().Agents {
		return agent.Reply{Problem: "The user does not let agents look at the drives. It can be changed in the settings of Strizer."}
	}
	result, err := d.answer(ctx, request)
	if err != nil {
		return agent.Reply{Problem: err.Error()}
	}
	// Only nudge on recommend (list_folder already reports coverage), avoiding repeated bloat in every tool result.
	if request.Review && request.Do == agent.Recommend {
		result += d.goOn(request)
	}
	text, err := json.Marshal(result)
	if err != nil {
		return agent.Reply{Problem: err.Error()}
	}
	return agent.Reply{Result: text}
}

func (d *Desk) answer(ctx context.Context, request agent.Request) (string, error) {
	note := func(do, path, text string, values ...any) {
		d.note(request, model.Act{Do: do, Path: path, Text: fmt.Sprintf(text, values...)})
	}
	switch request.Do {
	case agent.Overview:
		note("read", "", "Getting an overview of your drives")
		return d.overview(), nil
	case agent.Scan:
		return with(request, func(in agent.OfDrive) (string, error) {
			note("read", in.Drive, "Reading %s", in.Drive)
			if err := d.known(in.Drive); err != nil {
				return "", err
			}
			if err := d.drives.Scan(ctx, in.Drive); err != nil {
				return "", err
			}
			return d.overview(), nil
		})
	case agent.Findings:
		return with(request, func(in agent.OfDrive) (string, error) {
			note("read", "", "Reading what Strizer has found already")
			return d.findings(in)
		})
	case agent.Leads:
		return with(request, func(in agent.OfDrive) (string, error) {
			note("search", "", "Searching for old versions, copies and leftovers")
			return d.leads(in)
		})
	case agent.Programs:
		return with(request, func(in agent.OfPrograms) (string, error) {
			note("check", "", "Checking which programs are installed")
			return d.programs(in), nil
		})
	case agent.Folder:
		return with(request, func(in agent.OfFolder) (string, error) {
			note("look", in.Path, "Looking into %s", named(in.Path))
			return d.folder(request, in)
		})
	case agent.Files:
		return with(request, func(in agent.OfFiles) (string, error) {
			note("search", in.Folder, "%s", searching(in))
			return d.files(in)
		})
	case agent.Closer:
		return with(request, func(in agent.OfPaths) (string, error) {
			if len(in.Paths) == 0 || len(in.Paths) > mostCloser {
				return "", fmt.Errorf("give between 1 and %d paths", mostCloser)
			}
			more := ""
			if len(in.Paths) > 1 {
				more = fmt.Sprintf(" and %d more", len(in.Paths)-1)
			}
			note("check", in.Paths[0], "Checking %s%s", named(in.Paths[0]), more)
			return d.closer(in)
		})
	case agent.Duplicates:
		return with(request, func(in agent.OfDrive) (string, error) {
			note("compare", "", "Comparing files that could be the same")
			return d.duplicates(ctx, in)
		})
	case agent.Recommend:
		return with(request, func(in agent.OfAdvice) (string, error) { return d.recommend(request, in) })
	}
	return "", errors.New("Strizer has no such tool. If it should have one, ask the user to restart Strizer.")
}

func with[In any](request agent.Request, do func(In) (string, error)) (string, error) {
	var in In
	if err := json.Unmarshal(request.With, &in); err != nil {
		return "", err
	}
	return do(in)
}

func (d *Desk) known(drive string) error {
	if slices.ContainsFunc(d.drives.State().Volumes, func(v model.Volume) bool { return v.ID == drive }) {
		return nil
	}
	return errors.New("There is no drive with this id. storage_overview lists them.")
}

// named is how a person would call a folder.
func named(path string) string {
	name := filepath.Base(filepath.Clean(path))
	if name == string(filepath.Separator) || name == "." {
		return path
	}
	return name
}

func searching(in agent.OfFiles) string {
	what := "big files"
	if in.Kind != "" {
		what = "big " + map[string]string{"machines": "virtual machines", "models": "AI models", "developer": "developer files", "programs": "program files", "appdata": "app data", "system": "system files", "other": "files"}[in.Kind]
		if what == "big " {
			what += in.Kind
		}
	}
	text := "Searching for " + what
	if in.Text != "" {
		text += " called “" + in.Text + "”"
	}
	if in.Days > 0 {
		text = strings.Replace(text, "big", "big old", 1)
	}
	if in.Folder != "" {
		text += " in " + named(in.Folder)
	}
	return text
}

func (d *Desk) recommend(request agent.Request, in agent.OfAdvice) (string, error) {
	if len(in.Items) == 0 || len(in.Items) > mostAdvice {
		return "", fmt.Errorf("give between 1 and %d recommendations", mostAdvice)
	}
	answer := &strings.Builder{}
	shown := 0
	for _, item := range in.Items {
		tip := model.Tip{Title: item.Title, Paths: item.Paths, Verdict: model.Verdict(item.Verdict), Why: item.Why, Lost: item.Lost, Back: item.Back, Certain: item.Certain}
		note, err := d.drives.Advise(request.Agent, tip)
		switch {
		case err != nil:
			fmt.Fprintf(answer, "refused %q: %s\n", item.Title, err)
			continue
		case note != "":
			fmt.Fprintf(answer, "changed %q: %s\n", item.Title, note)
		}
		shown++
		d.note(request, model.Act{Do: "recommend", Path: item.Paths[0], Text: item.Title})
	}
	fmt.Fprintf(answer, "The user sees %d of %d.", shown, len(in.Items))
	return answer.String(), nil
}
