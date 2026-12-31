package desk

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/engine"
	"github.com/Salahovich/strizer/internal/model"
)

func TestAnAgentFindsItsWayAndCannotDelete(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	film := filepath.Join(root, "films", "export.mov")
	if err := os.MkdirAll(filepath.Dir(film), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(film, make([]byte, 60<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := engine.Open(engine.Options{
		Folder: t.TempDir(), Places: disk.Places{Home: filepath.Join(root, "home")},
		Volumes: func() []model.Volume { return []model.Volume{{ID: root}} },
	})
	if err != nil {
		t.Fatal(err)
	}
	d := New(e, func() {})
	ask := func(do string, with any) (string, string) {
		text, _ := json.Marshal(with)
		reply := d.Answer(context.Background(), agent.Request{Do: do, Agent: "Tester", With: text})
		answer := ""
		_ = json.Unmarshal(reply.Result, &answer)
		return answer, reply.Problem
	}
	if _, problem := ask(agent.Findings, agent.OfDrive{Drive: root}); !strings.Contains(problem, "scan_drive") {
		t.Error("does not say what to do:", problem)
	}
	if _, problem := ask(agent.Scan, agent.OfDrive{Drive: `Z:\nowhere`}); problem == "" {
		t.Error("scanned a drive that is not there")
	}
	if got, problem := ask(agent.Scan, agent.OfDrive{Drive: root}); problem != "" || strings.Contains(got, "call scan_drive") || !strings.Contains(got, "60 MB") {
		t.Error(got, problem)
	}
	if got, problem := ask(agent.Files, agent.OfFiles{Drive: root, Kind: "videos"}); problem != "" || !strings.Contains(got, "export.mov") {
		t.Error(got, problem)
	}
	if got, problem := ask(agent.Folder, agent.OfFolder{Path: filepath.Dir(film)}); problem != "" || !strings.Contains(got, "export.mov") {
		t.Error(got, problem)
	}
	advice := agent.OfAdvice{Items: []agent.Advice{
		{Title: "An old export", Paths: []string{film}, Verdict: "look", Why: "It is an export."},
		{Title: "Nothing", Paths: []string{film + "x"}, Verdict: "look", Why: "It is not there."},
	}}
	if got, problem := ask(agent.Recommend, advice); problem != "" || !strings.Contains(got, "sees 1 of 2") || !strings.Contains(got, `refused "Nothing"`) {
		t.Error(got, problem)
	}
	for _, do := range []string{"delete", "clean", "Clean", ""} {
		if _, problem := ask(do, agent.OfAdvice{}); problem == "" {
			t.Error("there is an answer to", do)
		}
	}
	if _, err := os.Stat(film); err != nil {
		t.Error("the film is gone")
	}
	settings := e.Settings()
	settings.Agents = false
	if err := e.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	if got, problem := ask(agent.Overview, struct{}{}); got != "" || problem == "" {
		t.Error("an agent gets an answer although the person said no")
	}
}

func TestAnAgentThatSawNothingHasFailed(t *testing.T) {
	d := New(&nothing{}, func() {})
	d.Begin("C", "one", "Tester", "")
	d.End("C", "Nothing can go.", nil)
	if got := d.Review("C"); got.State != Failed || !strings.Contains(got.Problem, "without looking") {
		t.Errorf("the review is %s: %s", got.State, got.Problem)
	}
	d.Begin("C", "one", "Tester", "")
	d.note(agent.Request{Agent: "Tester", Review: true}, model.Act{Do: "read"})
	d.End("C", "Nothing can go.", nil)
	if got := d.Reviews(); len(got) != 1 || got[0].State != Done || len(got[0].Steps) != 1 {
		t.Errorf("the reviews are %+v", got)
	}
}

// nothing has no drives, and forgets everything.
type nothing struct{ Drives }

func (nothing) LastReviews() map[string]model.Review          { return nil }
func (nothing) KeepReview(model.Review) error                 { return nil }
func (nothing) DismissBefore(string, string, time.Time) error { return nil }
