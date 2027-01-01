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
	model:  func([]string) string { return opencodeModel() },
	start: func(job Job) ([]string, []string, error) {
		// OpenCode's free-model gateway refuses sessions with zero built-in tools (HTTP 429).
		// Keeping "read": "ask" satisfies the gateway while OpenCode auto-rejects "read" in
		// non-interactive `run` mode, and Strizer's watcher still terminates on any non-Strizer tool.
		only := object{"*": "deny", "read": "ask", "strizer_*": "allow"}
		settings := object{
			"mcp": object{"strizer": object{"type": "local", "command": append([]string{job.Program}, agent.ArgumentsOfReview("opencode")...), "enabled": true, "timeout": 120_000}},
			"agent": object{"strizer-review": object{
				"mode":        "primary",
				"steps":       10,
				"description": "Reviews a drive with Strizer using only strizer_* MCP tools",
				"prompt":      "You are reviewing a drive inside Strizer. Use ONLY strizer_* MCP tools in 4–7 batched parallel turns, then call recommend once and finish. Never call read or how_to_review.",
				"permission":  only,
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
		return []string{"run", "--standalone", "--format", "json", "--archived", "--agent", "strizer-review"},
			[]string{"OPENCODE_CONFIG_CONTENT=" + string(content), "OPENCODE_DISABLE_AUTOUPDATE=true", "OPENCODE_DISABLE_CLAUDE_CODE=true", "XDG_CONFIG_HOME=" + empty}, err
	},
	read: func(line []byte) heard {
		var event struct {
			Type, Model string
			Part        struct {
				Text, Tool, Model string
				Tokens            struct {
					Input, Output, Reasoning int64
					Cache                    struct{ Read, Write int64 }
				}
			}
			Error struct {
				Type, Name, Message string
				Data                struct{ Message string }
			}
		}
		if json.Unmarshal(line, &event) != nil {
			return heard{}
		}
		model := cmp.Or(event.Part.Model, event.Model)
		switch event.Type {
		case "text":
			return heard{said: event.Part.Text, cost: cost{model: model}}
		case "tool_use", "tool":
			return heard{tools: []string{event.Part.Tool}, cost: cost{model: model}}
		case "step_finish":
			used := event.Part.Tokens
			return heard{cost: cost{model: model, tokens: used.Input + used.Output + used.Reasoning + used.Cache.Write, reused: used.Cache.Read}}
		case "error":
			return heard{problem: cmp.Or(event.Error.Message, event.Error.Data.Message, event.Error.Name, event.Error.Type)}
		}
		return heard{}
	},
}

// opencodeModel returns the model OpenCode will use (from user config or recent state).
func opencodeModel() string {
	if m, ok := models(ownSettings())["model"].(string); ok && m != "" {
		return m
	}
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "state")
	}
	text, err := os.ReadFile(filepath.Join(base, "opencode", "model.json"))
	if err != nil {
		return ""
	}
	var state struct {
		Recent []struct {
			ProviderID string `json:"providerID"`
			ModelID    string `json:"modelID"`
		} `json:"recent"`
	}
	if json.Unmarshal(text, &state) == nil && len(state.Recent) > 0 && state.Recent[0].ModelID != "" {
		if state.Recent[0].ProviderID != "" {
			return state.Recent[0].ProviderID + "/" + state.Recent[0].ModelID
		}
		return state.Recent[0].ModelID
	}
	return ""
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
