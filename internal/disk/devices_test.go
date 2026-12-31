package disk

import (
	"testing"

	"github.com/Salahovich/strizer/internal/model"
)

func TestPartsAreInOrderWithWhatNobodyUses(t *testing.T) {
	const gb = 1 << 30
	list := parts(100*gb, []piece{{at: 50 * gb, size: 20 * gb, volume: "D"}, {at: 1 << 20, size: 40 * gb, volume: "C"}})
	want := []model.Part{{Volume: "C", Size: 40 * gb}, {Name: "Not used", Size: 10*gb - 1<<20}, {Volume: "D", Size: 20 * gb}, {Name: "Not used", Size: 30 * gb}}
	if len(list) != len(want) {
		t.Fatalf("%+v", list)
	}
	for i := range want {
		if list[i] != want[i] {
			t.Errorf("%d: %+v, want %+v", i, list[i], want[i])
		}
	}
}

// The devices of this computer are not known here, but each of them has to make sense.
func TestDevicesOfThisComputer(t *testing.T) {
	seen := map[string]bool{}
	for _, device := range Devices(Volumes()) {
		var sum int64
		for _, part := range device.Parts {
			if part.Volume != "" && seen[part.Volume] {
				t.Errorf("%s is on two devices", part.Volume)
			}
			seen[part.Volume] = true
			sum += part.Size
		}
		if device.Size <= 0 || device.Kind == "" || sum > device.Size {
			t.Errorf("%+v", device)
		}
		t.Logf("%+v", device)
	}
}
