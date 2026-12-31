package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/tailscale/hujson"
)

// server is how a server looks in the settings of most apps.
type server struct {
	// Type is wanted by some, and others do not know it.
	Type    string   `json:"type,omitempty" toml:"type"`
	Command string   `json:"command" toml:"command"`
	Args    []string `json:"args" toml:"args"`
}

func samePath(a, b string) bool {
	return a != "" && strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// form is how an app writes its servers down as JSON.
type form struct {
	// under is where they are.
	under string
	entry func(id, program string) any
}

var (
	usualForm = form{"mcpServers", func(id, program string) any { return server{Command: program, Args: Arguments(id)} }}
	typedForm = form{"mcpServers", typed}
	codeForm  = form{"servers", typed}
	// openForm is the one of opencode, where the program is the first argument.
	openForm = form{"mcp", func(id, program string) any {
		return map[string]any{"type": "local", "command": append([]string{program}, Arguments(id)...), "enabled": true}
	}}
)

func typed(id, program string) any {
	return server{Type: "stdio", Command: program, Args: Arguments(id)}
}

// read returns the program that is there for Strizer.
func (f form) read(file string) string {
	text, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	// Some apps allow comments in there.
	if text, err = hujson.Standardize(text); err != nil {
		return ""
	}
	var settings map[string]json.RawMessage
	var servers map[string]struct{ Command any }
	if json.Unmarshal(text, &settings) != nil || json.Unmarshal(settings[f.under], &servers) != nil {
		return ""
	}
	command := servers[key].Command
	if list, isList := command.([]any); isList && len(list) > 0 {
		command = list[0]
	}
	program, _ := command.(string)
	return program
}

func readTOML(file string) string {
	var settings struct {
		Servers map[string]server `toml:"mcp_servers"`
	}
	if _, err := toml.DecodeFile(file, &settings); err != nil {
		return ""
	}
	return settings.Servers[key].Command
}

func (f form) add(file, id, program string) error {
	return changeJSON(file, func(settings *hujson.Value) error {
		if settings.Find("/"+f.under) == nil {
			if err := patch(settings, "add", "/"+f.under, struct{}{}); err != nil {
				return err
			}
		}
		return patch(settings, "add", "/"+f.under+"/"+key, f.entry(id, program))
	})
}

func (f form) leave(file string) error {
	return changeJSON(file, func(settings *hujson.Value) error {
		return patch(settings, "remove", "/"+f.under+"/"+key, nil)
	})
}

func patch(settings *hujson.Value, op, path string, value any) error {
	text, err := json.Marshal([]any{map[string]any{"op": op, "path": path, "value": value}})
	if err != nil {
		return err
	}
	return settings.Patch(text)
}

// changeJSON leaves the comments and the order of the settings as they are.
func changeJSON(file string, change func(*hujson.Value) error) error {
	// The settings can be in another place, with only a link to them here.
	if real, err := filepath.EvalSymlinks(file); err == nil {
		file = real
	}
	broken := errors.New("Strizer cannot read " + file + ". Correct it, or add Strizer by hand.")
	old, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return broken
	}
	text := bytes.TrimPrefix(old, []byte("\xef\xbb\xbf"))
	fresh := len(bytes.TrimSpace(text)) == 0
	if fresh {
		text = []byte("{}")
	}
	settings, err := hujson.Parse(text)
	if err != nil {
		return broken
	}
	if _, isObject := settings.Value.(*hujson.Object); !isObject || change(&settings) != nil {
		return broken
	}
	if fresh {
		settings.Format()
	}
	return replace(file, settings.Pack())
}

// replace never leaves half a file behind.
func replace(file string, content []byte) error {
	draft, err := os.CreateTemp(filepath.Dir(file), ".strizer-*")
	if err != nil {
		return err
	}
	defer os.Remove(draft.Name())
	_, err = draft.Write(content)
	if err = errors.Join(err, draft.Sync(), draft.Close()); err != nil {
		return err
	}
	return os.Rename(draft.Name(), file)
}
