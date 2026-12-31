package review

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tailscale/hujson"

	"github.com/Salahovich/strizer/internal/agent"
)

var opencode = kind{
	Reviewer: Reviewer{"opencode", "opencode"}, command: "opencode",
	signIn: "Open a terminal, run “opencode auth login”, and choose a provider. Then ask again.",
	start: func(job Job) ([]string, []string, error) {
		only := object{"*": "deny", "strizer_*": "allow"}
		settings := object{
			"mcp": object{"strizer": object{"type": "local", "command": append([]string{job.Program}, agent.ArgumentsOfReview("opencode")...), "enabled": true, "timeout": 120_000}},
			"agent": object{"strizer-review": object{
				"mode": "primary", "description": "Reviews a drive with Strizer", "permission": only,
			}},
			"permission": only, "share": "disabled",
		}
		for name, value := range models(ownSettings()) {
			settings[name] = value
		}
		content, err := json.Marshal(settings)
		// An empty folder for its settings leaves out the plugins, servers and rules
		// of the person. Those could do more than look.
		empty := filepath.Join(job.Folder, "settings")
		return []string{"run", "--standalone", "--format", "json", "--agent", "strizer-review"},
			[]string{"OPENCODE_CONFIG_CONTENT=" + string(content), "OPENCODE_DISABLE_AUTOUPDATE=true", "OPENCODE_DISABLE_CLAUDE_CODE=true", "XDG_CONFIG_HOME=" + empty}, err
	},
	read: func(line []byte) heard {
		var event struct {
			Type string
			Part struct {
				Text, Tool string
				Tokens     struct {
					Input, Output, Reasoning int64
					Cache                    struct{ Read, Write int64 }
				}
			}
			Error struct {
				Name, Message string
				Data          struct{ Message string }
			}
		}
		if json.Unmarshal(line, &event) != nil {
			return heard{}
		}
		switch event.Type {
		case "text":
			return heard{said: event.Part.Text}
		case "tool_use", "tool":
			return heard{tools: []string{event.Part.Tool}}
		case "step_finish":
			used := event.Part.Tokens
			return heard{cost: cost{tokens: used.Input + used.Output + used.Reasoning + used.Cache.Write, reused: used.Cache.Read}}
		case "error":
			return heard{problem: cmp.Or(event.Error.Message, event.Error.Data.Message, event.Error.Name)}
		}
		return heard{}
	},
}

// ownSettings is the folder where opencode has the settings of the person.
func ownSettings() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "opencode")
}

// models are the choices of the person that say which model answers. Nothing else is taken over.
func models(folder string) object {
	chosen := object{}
	for _, file := range []string{"config.json", "opencode.json", "opencode.jsonc"} {
		text, err := os.ReadFile(filepath.Join(folder, file))
		if err != nil {
			continue
		}
		if text, err = hujson.Standardize(text); err != nil {
			continue
		}
		var all object
		if json.Unmarshal(text, &all) != nil {
			continue
		}
		for _, name := range []string{"model", "small_model", "provider", "enabled_providers", "disabled_providers"} {
			if value, there := all[name]; there {
				chosen[name] = value
			}
		}
	}
	// Its own choice for small work is the one for this.
	if small := chosen["small_model"]; small != nil {
		chosen["model"] = small
	}
	return chosen
}
