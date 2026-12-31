package engine

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"github.com/Salahovich/strizer/internal/clean"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/model"
)

func TestWhatNeedsAnAdministratorGoesAfterTheQuestion(t *testing.T) {
	if runtime.GOOS != "windows" || disk.Admin() {
		t.Skip("only Windows asks, and only those who are no administrator")
	}
	w := newWorld(t)
	old := w.file("Windows/SoftwareDistribution/Download/a1/update.cab", big, 30)
	fresh := w.file("Windows/SoftwareDistribution/Download/b2/update.cab", big, 1)
	dump := w.file("Windows/MEMORY.DMP", big, 1)
	system := w.file("Windows/System32/driver.sys", big, 900)
	other := w.file("Windows/SoftwareDistribution/DataStore/store.edb", big, 900)
	w.scan()
	update, ok := w.finding("update")
	if !ok || !update.Admin {
		t.Fatal("there is no finding for the updates")
	}
	choice := w.choice()
	choice.Findings = []model.PlacesFrom{{Finding: "update", Places: []int{0}}}
	if _, err := w.engine.Plan(choice); err == nil {
		t.Error("there is a plan, but nobody who can do it")
	}

	w.engine.elevate = func([]string) error { return errors.New("No.") }
	if got, err := w.engine.Clean(context.Background(), choice); err != nil || got.Freed != 0 || got.Left != 1 || !there(old) {
		t.Errorf("the person said no: %+v %v", got, err)
	}
	asked := []string{}
	w.engine.elevate = func(names []string) error {
		asked = names
		return clean.AsAdministrator(w.places, names[0])
	}
	choice.Revision = w.choice().Revision
	plan, err := w.engine.Plan(choice)
	if err != nil || plan.Admin == 0 || plan.Admin != plan.ForGood {
		t.Errorf("the plan is %+v %v", plan, err)
	}
	got, err := w.engine.Clean(context.Background(), choice)
	if err != nil || got.Freed != update.Size || got.Left != 0 || len(asked) != 1 {
		t.Errorf("the result is %+v %v", got, err)
	}
	if there(old) {
		t.Error("the old update is still there")
	}
	for _, path := range []string{fresh, dump, system, other} {
		if !there(path) {
			t.Error("this should have stayed:", path)
		}
	}
	// Other names do nothing, whoever says them.
	for _, names := range []string{"", "temp", "bin", system, "../update"} {
		if err := clean.AsAdministrator(w.places, names); err != nil || !there(dump) || !there(system) {
			t.Error("something happened for", names, err)
		}
	}
}
