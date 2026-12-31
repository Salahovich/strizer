package agent

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// key is the name of Strizer among the servers of an app.
const key = "strizer"

// App is one with agents in it that Strizer can be added to.
type App struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// SetUp is true once the app starts this Strizer.
	SetUp bool `json:"setUp"`
	// Seen is when it last did, in milliseconds since 1970. 0 means never.
	Seen int64 `json:"seen"`
}

// Places are the folders where apps keep their settings.
type Places struct {
	// Home is the folder of the person, Roaming and Local the two for programs in it.
	Home, Roaming, Local string
}

type known struct {
	id, name string
	// program is there when the app is a command. Then it can add a server itself.
	program string
	// files are its settings. Those count whose folder is there.
	files func(Places) []string
	read  func(file string) (command string)
	add   func(file, id, program string) error
	leave func(file string) error
}

// apps have their settings as JSON, each in its own form, except where something else is said.
var apps = []known{
	{
		id: "claude-code", name: "Claude Code", program: "claude",
		files: in(func(p Places) string { return filepath.Join(p.Home, ".claude.json") }),
		// It writes this file all the time while it runs, so only its own command can change it safely.
		read: usualForm.read, add: byCommand("claude", "-s", "user"), leave: leaveByCommand("claude", "-s", "user"),
	},
	{
		id: "claude", name: "Claude Desktop",
		files: claudeFiles, read: usualForm.read, add: usualForm.add, leave: usualForm.leave,
	},
	{
		id: "codex", name: "Codex", program: "codex",
		files: in(func(p Places) string { return filepath.Join(p.Home, ".codex", "config.toml") }),
		read:  readTOML, add: byCommand("codex"), leave: leaveByCommand("codex"),
	},
	{
		id: "cursor", name: "Cursor",
		files: in(func(p Places) string { return filepath.Join(p.Home, ".cursor", "mcp.json") }),
		read:  typedForm.read, add: typedForm.add, leave: typedForm.leave,
	},
	{
		id: "copilot", name: "GitHub Copilot",
		files: in(func(p Places) string { return filepath.Join(p.Home, ".copilot", "mcp-config.json") }),
		read:  typedForm.read, add: typedForm.add, leave: typedForm.leave,
	},
	{
		id: "gemini", name: "Gemini CLI",
		files: in(func(p Places) string { return filepath.Join(p.Home, ".gemini", "settings.json") }),
		read:  usualForm.read, add: usualForm.add, leave: usualForm.leave,
	},
	{
		id: "vscode", name: "VS Code",
		files: in(func(p Places) string { return filepath.Join(p.Roaming, "Code", "User", "mcp.json") }),
		read:  codeForm.read, add: codeForm.add, leave: codeForm.leave,
	},
	{
		id: "opencode", name: "opencode",
		files: in(func(p Places) string { return filepath.Join(p.Home, ".config", "opencode", "opencode.json") }),
		read:  openForm.read, add: openForm.add, leave: openForm.leave,
	},
	{
		id: "windsurf", name: "Windsurf",
		files: in(func(p Places) string { return filepath.Join(p.Home, ".codeium", "windsurf", "mcp_config.json") }),
		read:  usualForm.read, add: usualForm.add, leave: usualForm.leave,
	},
}

func in(file func(Places) string) func(Places) []string {
	return func(p Places) []string { return []string{file(p)} }
}

// claudeFiles are more than one, because the desktop app can come as a package.
// Windows then shows it another folder than everybody else.
func claudeFiles(p Places) []string {
	const name = "claude_desktop_config.json"
	files := []string{filepath.Join(p.Roaming, "Claude", name)}
	packages, _ := filepath.Glob(filepath.Join(p.Local, "Packages", "*Claude_*", "LocalCache", "Roaming", "Claude"))
	for _, folder := range packages {
		files = append(files, filepath.Join(folder, name))
	}
	return files
}

// present returns the settings of an app that is on this computer.
func (k known) present(p Places) []string {
	files := slices.DeleteFunc(k.files(p), func(file string) bool {
		if k.program != "" {
			return false
		}
		_, err := os.Stat(filepath.Dir(file))
		return err != nil
	})
	if k.program != "" && find(k.program, p) == "" {
		return nil
	}
	return files
}

// Apps knows the apps on this computer that can use Strizer.
type Apps struct {
	folder  string
	program string
	places  Places
}

// NewApps keeps its notes in the folder. The program is what the apps have to start.
func NewApps(folder, program string, places Places) *Apps {
	return &Apps{folder: folder, program: program, places: places}
}

// Here are the places of the person who runs Strizer.
func Here() Places {
	home, _ := os.UserHomeDir()
	roaming, _ := os.UserConfigDir()
	local, _ := os.UserCacheDir()
	return Places{Home: home, Roaming: roaming, Local: local}
}

// Program is what any other app has to start, with Arguments("").
func (a *Apps) Program() string { return a.program }

// List returns the apps on this computer.
func (a *Apps) List() []App {
	found := []App{}
	for _, k := range apps {
		files := k.present(a.places)
		if len(files) == 0 {
			continue
		}
		app := App{ID: k.id, Name: k.name, SetUp: true}
		for _, file := range files {
			// It can also be there for a Strizer that was in another folder.
			app.SetUp = app.SetUp && samePath(k.read(file), a.program)
		}
		if info, err := os.Stat(seen(a.folder, k.id)); err == nil && app.SetUp {
			app.Seen = info.ModTime().UnixMilli()
		}
		found = append(found, app)
	}
	return found
}

// SetUp adds Strizer to the servers of an app. Everything else in its settings stays as it is.
func (a *Apps) SetUp(id string) error {
	return a.each(id, func(k known, file string) error { return k.add(file, k.id, a.program) })
}

// Disconnect takes back what SetUp gave.
func (a *Apps) Disconnect(id string) error {
	_ = os.Remove(seen(a.folder, id))
	return a.each(id, func(k known, file string) error {
		if k.read(file) == "" {
			return nil
		}
		return k.leave(file)
	})
}

func (a *Apps) each(id string, do func(known, string) error) error {
	at := slices.IndexFunc(apps, func(k known) bool { return k.id == id })
	if at < 0 {
		return errors.New("Strizer does not know this app.")
	}
	files := apps[at].present(a.places)
	if len(files) == 0 {
		return errors.New("Strizer cannot find " + apps[at].name + " on this computer.")
	}
	var problems error
	for _, file := range files {
		problems = errors.Join(problems, do(apps[at], file))
	}
	return problems
}

func seen(folder, app string) string { return filepath.Join(folder, "seen", app) }

// saw notes that an app has started its agent just now.
func saw(folder, app string) {
	if !slices.ContainsFunc(apps, func(k known) bool { return k.id == app }) {
		return
	}
	path := seen(folder, app)
	if os.MkdirAll(filepath.Dir(path), 0o700) == nil && os.WriteFile(path, nil, 0o600) == nil {
		_ = os.Chtimes(path, time.Time{}, time.Now())
	}
}
