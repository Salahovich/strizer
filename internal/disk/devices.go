package disk

import (
	"cmp"
	"slices"

	"github.com/Salahovich/strizer/internal/model"
)

// gap is the smallest piece without a partition that is worth to be shown.
const gap = 1 << 30

// piece is a part of a device, as the system describes it.
type piece struct {
	at, size int64
	volume   string
	name     string
}

// parts brings the pieces into their order, and adds what no partition uses.
func parts(size int64, pieces []piece) []model.Part {
	list := []model.Part{}
	slices.SortFunc(pieces, func(a, b piece) int { return cmp.Compare(a.at, b.at) })
	var end int64
	add := func(to int64) {
		if to-end >= gap {
			list = append(list, model.Part{Name: "Not used", Size: to - end})
		}
	}
	for _, one := range pieces {
		add(one.at)
		list = append(list, model.Part{Volume: one.volume, Name: one.name, Size: one.size})
		end = max(end, one.at+one.size)
	}
	add(size)
	return list
}
