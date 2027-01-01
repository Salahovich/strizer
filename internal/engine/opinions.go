package engine

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/Salahovich/strizer/internal/advise"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
)

const (
	mostOpinions = 200
	mostPaths    = 40
)

type opinion struct {
	id string
	model.Kept
	files []scan.ID
}

// Advise notes what an agent thinks of some files or folders. Nothing is
// deleted because of it: the person sees it and decides. The note says what
// Strizer has changed about it.
func (e *Engine) Advise(agent string, a model.Tip) (note string, err error) {
	if a.Verdict != model.Safe && a.Verdict != model.Look && a.Verdict != model.Keep {
		return "", errors.New(`The verdict has to be "safe", "look" or "keep".`)
	}
	a.Title = advise.Reasonable(a.Title, 80)
	a.Why, a.Lost, a.Back = briefly(a)
	if a.Title == "" || a.Why == "" {
		return "", errors.New("Give a title and say why, because the person decides with it.")
	}
	if len(a.Paths) == 0 || len(a.Paths) > mostPaths {
		return "", errors.New("Give between 1 and " + strconv.Itoa(mostPaths) + " paths for one recommendation.")
	}
	volume, files, err := e.locate(a.Paths)
	if err != nil {
		return "", err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.results[volume]
	if err := e.allowed(r, files, a.Verdict); err != nil {
		return "", err
	}
	a.Verdict, note = r.temper(files, a.Verdict, a.Certain, time.Now())
	// A second opinion of the same agent replaces its first.
	r.opinions = slices.DeleteFunc(r.opinions, func(o opinion) bool {
		return o.Agent == agent && slices.ContainsFunc(o.files, func(id scan.ID) bool { return slices.Contains(files, id) })
	})
	for _, o := range r.opinions {
		for _, id := range files {
			if o.Agent == agent && slices.ContainsFunc(o.files, func(other scan.ID) bool { return r.below(id, other) || r.below(other, id) }) {
				return "", errors.New(r.tree.Path(id) + ` is a part of your recommendation "` + o.Title + `", or the other way around. Recommend each thing once.`)
			}
		}
	}
	if len(r.opinions) >= mostOpinions {
		return "", errors.New("There are too many recommendations already. Let the user decide about them first.")
	}
	e.revision++
	r.opinions = append(r.opinions, opinion{strconv.Itoa(e.revision), model.Kept{Tip: a, Agent: agent, At: time.Now().UnixMilli()}, files})
	e.keep(r)
	return note, nil
}

// briefly makes the texts short enough to be read at a glance.
func briefly(a model.Tip) (why, lost, back string) {
	return advise.Brief(a.Why, 20), advise.Brief(a.Lost, 12), advise.Brief(a.Back, 12)
}

// locate finds the files of some paths, which have to be on the same drive.
func (e *Engine) locate(paths []string) (volume string, files []scan.ID, err error) {
	for _, path := range paths {
		on, id, err := e.At(path)
		if err != nil {
			return "", nil, errors.New("The scan has no such file or folder: " + path)
		}
		if volume != "" && on != volume {
			return "", nil, errors.New("One recommendation can only be about one drive.")
		}
		volume = on
		if !slices.Contains(files, scan.ID(id)) {
			files = append(files, scan.ID(id))
		}
	}
	return volume, files, nil
}

// keep saves the opinions of a drive, so that they are still there after a restart.
func (e *Engine) keep(r *result) {
	list := []model.Kept{}
	for _, o := range r.opinions {
		if o.Paths = r.paths(o.files); len(o.Paths) > 0 {
			list = append(list, o.Kept)
		}
	}
	_ = e.store.SaveOpinions(r.volume, list)
	go e.changed()
}

func (r *result) paths(files []scan.ID) (paths []string) {
	for _, id := range r.there(files) {
		paths = append(paths, r.tree.Path(id))
	}
	return paths
}

// remember finds the files of saved opinions in the tree of a new scan.
func (r *result) remember(list []model.Kept) {
	for i, kept := range list {
		// Those of earlier versions were longer.
		kept.Why, kept.Lost, kept.Back = briefly(kept.Tip)
		o := opinion{id: "kept" + strconv.Itoa(i), Kept: kept}
		for _, path := range kept.Paths {
			if id, ok := r.tree.Find(path); ok {
				o.files = append(o.files, id)
			}
		}
		if len(o.files) > 0 {
			r.opinions = append(r.opinions, o)
		}
	}
}

// novel returns files of an opinion that still exist and are not already covered by Strizer's rules.
func (r *result) novel(files []scan.ID) []scan.ID {
	var out []scan.ID
	for _, id := range r.there(files) {
		if r.coveredByRule(id) == nil {
			out = append(out, id)
		}
	}
	return out
}

func (r *result) undecided() (count int) {
	for _, o := range r.opinions {
		if len(r.novel(o.files)) > 0 {
			count++
		}
	}
	return count
}

// Opinions are what agents have said that Strizer's rules do not already cover, biggest first.
func (e *Engine) Opinions(volume string) ([]model.Opinion, error) {
	r, err := e.result(volume)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	list := []model.Opinion{}
	for _, o := range r.opinions {
		fresh := r.novel(o.files)
		if len(fresh) == 0 {
			continue
		}
		one := model.Opinion{ID: o.id, Kept: o.Kept, Files: []model.File{}}
		one.Paths = make([]string, 0, len(fresh))
		for _, id := range fresh {
			file := e.describe(r, r.tree.Info(id))
			one.Paths = append(one.Paths, file.Path)
			one.Size += file.Size
			one.Files = append(one.Files, file)
		}
		list = append(list, one)
	}
	slices.SortStableFunc(list, func(a, b model.Opinion) int { return cmp.Compare(b.Size, a.Size) })
	return list, nil
}

// Dismiss takes opinions away. Without an id, all of them.
func (e *Engine) Dismiss(volume, id string) error {
	return e.forget(volume, func(o opinion) bool { return id == "" || o.id == id })
}

// DismissBefore takes away older opinions before a new review. When agent is empty, it clears all agents.
func (e *Engine) DismissBefore(volume, agent string, at time.Time) error {
	return e.forget(volume, func(o opinion) bool { return (agent == "" || o.Agent == agent) && o.At < at.UnixMilli() })
}

func (e *Engine) forget(volume string, which func(opinion) bool) error {
	r, err := e.result(volume)
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	r.opinions = slices.DeleteFunc(r.opinions, which)
	e.keep(r)
	return nil
}
