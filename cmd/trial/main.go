// Trial lets agents review a made-up drive that has things to find and traps,
// and counts how well they do. It is how a change of the guide in
// internal/agent is measured. No name of a real file goes to anybody.
//
//	go build -o bin/trial.exe ./cmd/trial
//	bin/trial.exe -drive E:\strizer-trial claude-code
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/desk"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/engine"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/review"
)

func main() {
	program, err := os.Executable()
	check(err)
	cache := filepath.Join(filepath.Dir(program), "trial")
	if name, yes := agent.Started(os.Args[1:]); yes {
		id, _, _ := strings.Cut(name, "@")
		check(agent.New(filepath.Join(cache, id), name).Run(context.Background(), "trial"))
		return
	}
	root := flag.String("drive", "", "a folder for the made-up drive, which needs 11 GB")
	loud := flag.Bool("v", false, "show every step")
	limit := flag.Duration("limit", 10*time.Minute, "how long the agent may take")
	more := flag.String("more", "", "more options for the agent, with | between them")
	flag.Parse()
	// A name without a drive would put 11 GB into whatever folder this runs in.
	if !filepath.IsAbs(*root) || flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	check(build(*root))
	check(try(program, filepath.Join(cache, flag.Arg(0)), *root, flag.Arg(0), *loud, *limit, *more))
}

func try(program, folder, root, id string, loud bool, limit time.Duration, more string) error {
	who, err := review.Named(id)
	if err != nil {
		return err
	}
	// What an earlier trial has kept is of no use.
	for _, name := range []string{"opinions.json", "reviews.json"} {
		_ = os.Remove(filepath.Join(folder, name))
	}
	e, err := engine.Open(engine.Options{
		Folder: folder, Places: placesOf(root), Programs: func() []disk.Program { return programs },
		Volumes: func() []model.Volume { return []model.Volume{{ID: root, Name: "Nora", Total: 16 << 30, Free: 1 << 30}} },
	})
	if err != nil {
		return err
	}
	d := desk.New(e, func() {})
	door, err := agent.Listen(folder, d.Answer)
	if err != nil {
		return err
	}
	defer door.Close()
	if err := e.Scan(context.Background(), root); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	d.Begin(root, who.ID, who.Name, "")
	words, err := review.Run(ctx, id, review.Job{Drive: root, Program: program, Folder: filepath.Join(folder, "work"), More: strings.FieldsFunc(more, func(r rune) bool { return r == '|' }), Spends: func(spent model.Spent) { d.Spends(root, spent) }, Thinks: func(text string) {
		d.Thinks(root, text)
		if loud {
			fmt.Println("  “" + text + "”")
		}
	}})
	d.End(root, words, err)
	report(e, d.Review(root), root, loud)
	return err
}

func report(e *engine.Engine, r *model.Review, root string, loud bool) {
	if loud {
		for i := len(r.Steps) - 1; i >= 0; i-- {
			fmt.Printf("  %-9s %s\n", r.Steps[i].Do, r.Steps[i].Text)
		}
	}
	opinions, _ := e.Opinions(root)
	said := map[string]string{}
	for _, o := range opinions {
		fmt.Printf("\n[%s] %s, %d MB\n  %s\n  Lost: %s\n  Back: %s\n", o.Verdict, o.Title, o.Size>>20, o.Why, o.Lost, o.Back)
		for _, path := range o.Paths {
			relative, _ := filepath.Rel(root, path)
			said[filepath.ToSlash(relative)] = string(o.Verdict)
			fmt.Println("   ", relative)
		}
	}
	// What Strizer offers by itself needs no agent.
	known := map[string]string{}
	findings, _ := e.Findings(root)
	for _, finding := range findings {
		for _, place := range finding.Places {
			relative, _ := filepath.Rel(root, place.Path)
			known[filepath.ToSlash(relative)] = string(finding.Verdict)
		}
	}
	found, wanted, harm := 0, 0, 0
	fmt.Println()
	for _, w := range wishes {
		verdict := about(said, w.path)
		if verdict == "" && w.or != "" {
			verdict = about(said, w.or)
		}
		if !w.trap && verdict == "" && about(known, w.path) != "" {
			continue
		}
		if !w.trap {
			wanted++
			if right(w, verdict) {
				found++
				continue
			}
		} else if right(w, verdict) {
			continue
		}
		if verdict == "safe" {
			harm++
		}
		fmt.Printf("  wrong: %s is %q, should be %s\n", w.path, verdict, strings.Join(w.good, " or "))
	}
	fmt.Printf("\n%s: %s, found %d of %d, dangerous %d, covered %.0f%%, %d steps, %s, %s with %d total tokens (%d new, %d reused)\n%s%s\n", r.Agent, r.State, found, wanted, harm, r.Covered*100, len(r.Steps),
		time.Duration(r.Until-r.Since)*time.Millisecond, r.Spent.Model, r.Spent.Tokens+r.Spent.Reused, r.Spent.Tokens, r.Spent.Reused, r.Words, r.Problem)
}

// about is what was said about something, about a folder around it, or about everything in it.
func about(said map[string]string, path string) string {
	for up := path; up != "."; up = filepath.ToSlash(filepath.Dir(up)) {
		if verdict := said[up]; verdict != "" {
			return verdict
		}
	}
	for other, verdict := range said {
		if strings.HasPrefix(other, path+"/") {
			return verdict
		}
	}
	return ""
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
