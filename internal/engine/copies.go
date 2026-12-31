package engine

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Salahovich/strizer/internal/dupes"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/rules"
	"github.com/Salahovich/strizer/internal/scan"
)

const (
	// extraCopies were made by accident, and otherCopies may be where they are on purpose.
	extraCopies, otherCopies = "copies", "copies-apart"
	// leastCopies is the smallest sum worth a line.
	leastCopies = 1 << 20
)

func isCopies(id string) bool { return id == extraCopies || id == otherCopies }

// copies turns files with the same content into findings, like those of the
// rules. One of each always stays. What another finding has is left to it, so
// that nothing counts twice and the one that stays is not deleted elsewhere.
func (e *Engine) copies(r *result, taken func(scan.ID) bool) []*rules.Found {
	extra := &rules.Found{Finding: model.Finding{
		ID: extraCopies, Title: "Extra copies of files", Group: "Duplicates", Verdict: model.Safe, How: model.Recycle,
		What:   "Second copies in Downloads, or with a name such as “film (1)”.",
		Effect: "Strizer has compared the whole content. The same file stays in another place, which you see under each copy.",
	}}
	apart := &rules.Found{Finding: model.Finding{
		ID: otherCopies, Title: "The same file in several places", Group: "Duplicates", Verdict: model.Look, How: model.Recycle,
		What:   "The content is exactly the same, but each copy may be where it is on purpose.",
		Effect: "One copy stays. Something that needs the other one may miss it.",
	}}
	for _, group := range r.twins {
		left := slices.DeleteFunc(r.there(group.Files), taken)
		if len(left) < 2 {
			continue
		}
		stays := &model.Stays{ID: int32(left[0]), Path: r.tree.Path(left[0]), Size: r.tree.Info(left[0]).Alloc}
		for _, id := range left[1:] {
			path, info := r.tree.Path(id), r.tree.Info(id)
			if info.Alloc == 0 || e.guard.Check(path) != nil {
				continue
			}
			to := apart
			if dupes.LooksCopied(info.Name) || inside(path, e.places.Downloads) {
				to = extra
			}
			to.Size += info.Alloc
			to.Files++
			to.Places = append(to.Places, model.Place{Path: path, Size: info.Alloc, Files: 1, Changed: milli(info.Changed), Stays: stays})
			to.Take = append(to.Take, []scan.ID{id})
		}
	}
	found := []*rules.Found{}
	for _, one := range []*rules.Found{extra, apart} {
		if one.Size >= leastCopies {
			one.Sort()
			found = append(found, one)
		}
	}
	return found
}

func inside(path, folder string) bool {
	return folder != "" && strings.HasPrefix(strings.ToLower(path), strings.ToLower(folder)+string(filepath.Separator))
}

// take puts the findings in order, and the copies among them.
func (e *Engine) take(r *result, found []*rules.Found) []*rules.Found {
	found = slices.DeleteFunc(slices.Clone(found), func(f *rules.Found) bool { return isCopies(f.ID) })
	owned := map[scan.ID]bool{}
	for _, f := range found {
		for _, take := range f.Take {
			for _, id := range take {
				owned[id] = true
			}
		}
	}
	found = append(found, e.copies(r, func(id scan.ID) bool { return r.within(id, owned) })...)
	slices.SortStableFunc(found, func(a, b *rules.Found) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.ID, b.ID))
	})
	return found
}
