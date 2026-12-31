package engine

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/rules"
	"github.com/Salahovich/strizer/internal/scan"
)

// fresh is how long something counts as in use after its last change.
const fresh = 2 * 24 * time.Hour

// coveredByRule returns a rule finding that already covers id, either directly
// (an ancestor or id itself is claimed by a rule) or because id is a folder whose
// contents are almost entirely (>=80%) already claimed by rules.
func (r *result) coveredByRule(id scan.ID) *rules.Found {
	if f := r.owned(id); f != nil {
		return f
	}
	info := r.tree.Info(id)
	if !info.IsDir() || info.Alloc <= 0 {
		return nil
	}
	var owned int64
	var top *rules.Found
	for oid, f := range r.owner {
		if oid == id || !r.below(oid, id) {
			continue
		}
		oi := r.tree.Info(oid)
		if oi.Flags.Has(scan.Gone) {
			continue
		}
		owned += oi.Alloc
		if top == nil || f.Size > top.Size {
			top = f
		}
	}
	if top != nil && owned*10 >= info.Alloc*8 {
		return top
	}
	return nil
}

// allowed refuses what nobody may recommend, including anything already covered by Strizer's rules.
func (e *Engine) allowed(r *result, files []scan.ID, verdict model.Verdict) error {
	for _, id := range files {
		path := r.tree.Path(id)
		if verdict != model.Keep {
			if err := e.guard.Check(path); err != nil {
				return errors.New(path + ": " + err.Error())
			}
		}
		if f := r.coveredByRule(id); f != nil {
			if f.Verdict == model.Keep {
				return errors.New(path + ` is already in Strizer's Better kept list ("` + f.Title + `"). Only recommend new findings.`)
			}
			return errors.New(path + ` is already in Strizer's rules under "` + f.Title + `". Only recommend new findings not covered by rules.`)
		}
	}
	return nil
}

// temper makes "safe" to "look" where only the person can know. An agent can
// be sure of itself and still be wrong, so this does not depend on its words.
func (r *result) temper(files []scan.ID, verdict model.Verdict, certain bool, now time.Time) (model.Verdict, string) {
	if verdict != model.Safe {
		return verdict, ""
	}
	why := ""
	if !certain {
		why = "you are not certain"
	}
	for _, id := range files {
		if why == "" {
			why = r.doubt(r.tree.Info(id), now)
		}
	}
	if why == "" {
		return verdict, ""
	}
	return model.Look, `Strizer shows it as "look", because ` + why + "."
}

func (r *result) doubt(info scan.Info, now time.Time) string {
	switch r.kind[info.ID] {
	case kinds.Machines:
		return "it is the drive of a virtual machine"
	case kinds.Programs, kinds.Windows, kinds.Games:
		return "it belongs to a program or a game, which should be uninstalled instead"
	case kinds.AppData:
		if !r.passing(info.ID) {
			return "an app keeps its data there, and it does not look like a cache"
		}
	}
	if now.Sub(info.Changed) < fresh {
		return "it has changed in the last two days"
	}
	if !info.IsDir() {
		if personal(r.kind[info.ID]) {
			return "only the owner knows whether a file of their own is still needed"
		}
		return ""
	}
	var own int64
	repository := false
	r.tree.Walk(info.ID, func(one scan.Info) bool {
		if one.IsDir() {
			repository = repository || strings.EqualFold(one.Name, ".git")
		} else if personal(r.kind[one.ID]) {
			own += one.Alloc
		}
		return !repository
	})
	switch {
	case repository:
		return "there is a Git repository in it, which may have work that is nowhere else"
	case own > 10<<20 && own > info.Alloc/5:
		return "there are pictures, films, music or documents in it"
	}
	return ""
}

// passing tells from the names whether an app only keeps something for a while.
func (r *result) passing(id scan.ID) bool {
	for ; id > 0 && r.kind[id] == kinds.AppData; id = r.tree.Parent(id) {
		name := strings.ToLower(r.tree.Name(id))
		if slices.Contains([]string{"temp", "tmp", "log", "logs", "updates", "pending"}, name) {
			return true
		}
		for _, word := range []string{"cache", "crash", "dump", "snapshot", "updater"} {
			if strings.Contains(name, word) {
				return true
			}
		}
	}
	return false
}

func personal(kind uint8) bool {
	return kind == kinds.Pictures || kind == kinds.Videos || kind == kinds.Music || kind == kinds.Documents
}
