// Package review asks an agent that is installed on this computer to look at a
// drive. It runs with the account of the person, and only gets the tools of Strizer.
//
// Two things keep it from changing anything. Its own options take away every
// tool but those of Strizer. And Strizer reads what it does: the first sign of
// another tool ends it.
package review

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/model"
)

// longest is how long a review may take.
const longest = 20 * time.Minute

// Reviewer is an agent that can be started without a window.
type Reviewer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Job is what an agent has to do.
type Job struct {
	Drive string
	// Note is what the person wants to say about it.
	Note string
	// Program is the Strizer that the agent has to start for its tools.
	Program string
	// Folder is an empty one to work in.
	Folder string
	// More are options for the agent. Only tests need them.
	More []string
	// Thinks gets every sentence that the agent says while it works.
	Thinks func(string)
	// Spends gets what it has cost so far, whenever that changes.
	Spends func(model.Spent)
}

// kind is how to start an agent, and how to understand it.
type kind struct {
	Reviewer
	command string
	// start returns the options and the environment, and writes the settings that they need.
	start func(Job) (options, environment []string, err error)
	// light chooses its smallest model and the least thinking. The guide does the
	// thinking, and the account of the person is for other things.
	light []string
	// model resolves the model name to display immediately while the agent is working.
	model func(light []string) string
	// read understands a line of what the agent writes.
	read func(line []byte) heard
	// harmless are tools of its own that only change what is in its head.
	harmless []string
	// signIn is what the person can do when the agent has no account.
	signIn string
}

// heard is what a line says. Most lines say nothing.
type heard struct {
	// said is a sentence for the person, and part is one that goes on in the next line.
	said, part string
	// last are the words at the end.
	last string
	// tools are those that the agent uses, or that it has when it only lists them.
	tools   []string
	lists   bool
	problem string
	cost    cost
}

var reviewers = []kind{claude, codex, gemini, copilot, opencode}

// Reviewers are those on this computer.
func Reviewers() []Reviewer {
	list := []Reviewer{}
	for _, one := range reviewers {
		if agent.Find(one.command) != "" {
			list = append(list, one.Reviewer)
		}
	}
	return list
}

// Named finds one by its id.
func Named(id string) (Reviewer, error) {
	for _, one := range reviewers {
		if one.ID == id {
			return one.Reviewer, nil
		}
	}
	return Reviewer{}, errors.New("Strizer does not know this agent.")
}

// ours recognises the tools of Strizer. Every agent puts something else in front of their names.
var ours = regexp.MustCompile(`^(mcp_{1,2})?strizer(__|_|-|/|\.)`)

// locked tells whether a tool cannot do any harm.
func (k kind) locked(tool string) bool {
	if slices.Contains(k.harmless, tool) {
		return true
	}
	name := ours.ReplaceAllString(tool, "")
	return name != tool && slices.Contains(agent.Tools, name)
}

// Run waits for the agent and returns its last words. What it recommends arrives through its tools.
func Run(ctx context.Context, id string, job Job) (string, error) {
	at := slices.IndexFunc(reviewers, func(k kind) bool { return k.ID == id })
	if at < 0 {
		return "", errors.New("Strizer does not know this agent.")
	}
	one := reviewers[at]
	path := agent.Find(one.command)
	if path == "" {
		return "", errors.New("Strizer cannot find " + one.Name + " on this computer.")
	}
	words, err := one.run(ctx, path, job, one.light)
	if errors.Is(err, errRefused) && ctx.Err() == nil {
		// The account or the version does not know the small model, so the agent takes its own.
		words, err = one.run(ctx, path, job, nil)
	}
	return words, err
}

// errRefused is for an agent that did not even begin with the options for its model.
var errRefused = errors.New("The agent does not know its small model.")

var refused = regexp.MustCompile(`(?i)(unknown|unexpected|invalid) (option|argument|flag)|(unknown|invalid|unsupported|no such) model|model\b.{0,90}(not (be )?(found|supported|available|exist)|unavailable|unknown|invalid|no access|not have access)`)

func (k kind) run(ctx context.Context, path string, job Job, light []string) (string, error) {
	one := k
	job.Folder = filepath.Join(job.Folder, one.ID)
	if err := os.MkdirAll(job.Folder, 0o700); err != nil {
		return "", err
	}
	options, environment, err := one.start(job)
	if err != nil {
		return "", err
	}
	asked := ctx
	ctx, cancel := context.WithTimeout(asked, longest)
	defer cancel()
	command := exec.CommandContext(ctx, path, slices.Concat(options, light, job.More)...)
	agent.Hide(command)
	command.Cancel = func() error { return agent.End(command) }
	command.Dir = job.Folder
	command.Env = append(clean(os.Environ()), environment...)
	command.Stdin = strings.NewReader(agent.Task(job.Drive, job.Note))
	command.WaitDelay = 5 * time.Second
	trouble := &tail{}
	command.Stderr = trouble
	out, err := command.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := command.Start(); err != nil {
		return "", err
	}
	w := watch{kind: one, thinks: job.Thinks, bill: bill{tell: job.Spends}}
	if initial := one.initialModel(light); initial != "" {
		w.bill.add(cost{model: initial})
	}
	if w.follow(out); w.foreign != "" || w.problem != "" {
		cancel()
		// What it still wants to say does not matter any more.
		go func() { _, _ = io.Copy(io.Discard, out) }()
	}
	err = command.Wait()
	complaint := cmp.Or(w.problem, trouble.last())
	switch {
	case asked.Err() != nil:
		return "", asked.Err()
	case len(light) > 0 && !w.busy && w.foreign == "" && refused.MatchString(complaint):
		return "", errRefused
	case w.foreign != "":
		return "", errors.New(one.Name + " had a tool that does not belong to Strizer (" + short(w.foreign) + "), so Strizer stopped it. Nothing was changed.")
	case w.problem != "":
		return "", one.explain(w.problem)
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "", errors.New(one.Name + " took too long, so Strizer stopped it. What it has recommended until then is still here.")
	case err != nil || w.last == "":
		return "", one.explain(cmp.Or(trouble.last(), w.last, "it ended without an answer"))
	}
	return w.last, nil
}

func (k kind) initialModel(light []string) string {
	if k.model != nil {
		return k.model(light)
	}
	for i := 0; i+1 < len(light); i++ {
		if light[i] == "--model" || light[i] == "-m" {
			return light[i+1]
		}
	}
	return ""
}

var signedOut = regexp.MustCompile(`(?i)not logged in|log ?in|sign(ed)? ?in|unauthorized|401|authenticat|api key|auth method|no provider|credential`)
var spent = regexp.MustCompile(`(?i)usage limit|rate limit|quota|429|credit|billing|overloaded`)

// explain turns what an agent complains about into what the person can do.
func (k kind) explain(problem string) error {
	switch {
	case spent.MatchString(problem):
		return errors.New(k.Name + " has no more use left in your account right now. Try again later, or ask another agent. It said: " + short(problem))
	case signedOut.MatchString(problem):
		return errors.New(k.Name + " is not signed in. " + k.signIn)
	}
	return errors.New(k.Name + " could not do it: " + short(problem))
}

// watch follows what an agent writes.
type watch struct {
	kind
	thinks func(string)

	last, problem, foreign string
	// parts is a sentence that is not complete yet.
	parts string
	// busy is true once it has used a tool.
	busy bool
	bill bill
}

func (w *watch) follow(from io.Reader) {
	lines := bufio.NewReader(from)
	for w.foreign == "" && !signedOut.MatchString(w.problem) {
		line, err := lines.ReadBytes('\n')
		if len(line) > 1 {
			w.hear(w.read(line))
		}
		if err != nil {
			w.say("")
			return
		}
	}
}

func (w *watch) hear(h heard) {
	for _, tool := range h.tools {
		if !w.locked(tool) {
			w.foreign = tool
			return
		}
	}
	w.bill.add(h.cost)
	// The first line of some only lists the tools that there are.
	w.busy = w.busy || len(h.tools) > 0 && !h.lists
	w.parts += h.part
	if h.said != "" || len(h.tools) > 0 {
		w.say(h.said)
		// It goes on, so what went wrong before does not matter any more.
		w.problem = ""
	}
	w.last, w.problem = cmp.Or(h.last, w.last), cmp.Or(h.problem, w.problem)
}

// say passes on a thought. The last one is also the last words, unless the agent marks those.
func (w *watch) say(said string) {
	for _, text := range []string{w.parts, said} {
		if text = plain(text); text != "" {
			w.last = text
			w.thinks(short(text))
		}
	}
	w.parts = ""
}

var marks = regexp.MustCompile("[*`#]+|^\\s*[-•]\\s+")

// plain takes the marks of a formatted text away.
func plain(text string) string {
	return strings.Join(strings.Fields(marks.ReplaceAllString(text, "")), " ")
}

// clean lets an agent begin on its own, also when Strizer was started by one.
func clean(environment []string) []string {
	return slices.DeleteFunc(environment, func(one string) bool {
		name, _, _ := strings.Cut(one, "=")
		return name == "CLAUDECODE" || strings.HasPrefix(name, "CLAUDE_CODE_") || strings.HasPrefix(name, "CODEX_") && name != "CODEX_HOME" && name != "CODEX_API_KEY" ||
			strings.HasPrefix(name, "OPENCODE") || strings.HasPrefix(name, "GEMINI_CLI") || name == "COPILOT_ALLOW_ALL"
	})
}

// tail keeps the end of what is written to it.
type tail struct{ text []byte }

func (t *tail) Write(text []byte) (int, error) {
	t.text = append(t.text, text...)
	t.text = t.text[max(0, len(t.text)-4<<10):]
	return len(text), nil
}

func (t *tail) last() string {
	lines := strings.Split(strings.TrimSpace(string(t.text)), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func short(text string) string {
	if letters := []rune(text); len(letters) > 280 {
		return string(letters[:279]) + "…"
	}
	return text
}
