package review

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/Salahovich/strizer/internal/agent"
)

// settings writes a file that an agent reads at its start.
func settings(job Job, name string, content any) (string, error) {
	path := filepath.Join(job.Folder, name)
	text, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, text, 0o600)
}

type object = map[string]any

var claude = kind{
	Reviewer: Reviewer{"claude-code", "Claude Code"}, command: "claude",
	light:  []string{"--model", "haiku", "--effort", "low"},
	signIn: "Open a terminal, run “claude”, and sign in. Then ask again.",
	start: func(job Job) ([]string, []string, error) {
		// As a file, because the quotes would not survive every way of starting a program.
		path, err := settings(job, "servers.json", object{"mcpServers": object{
			"strizer": object{"command": job.Program, "args": agent.ArgumentsOfReview("claude-code")},
		}})
		return []string{
			"-p", "--mcp-config", path, "--strict-mcp-config", "--allowedTools", "mcp__strizer", "--tools=",
			"--setting-sources=", "--disable-slash-commands", "--no-session-persistence", "--output-format", "stream-json", "--verbose",
		}, []string{"ENABLE_TOOL_SEARCH=false"}, err
	},
	read: func(line []byte) heard {
		var event struct {
			Type, Subtype, Result string
			IsError               bool `json:"is_error"`
			Tools                 []string
			Message               struct {
				ID, Model string
				Content   json.RawMessage
				Usage     claudeUsage
			}
			Usage claudeUsage
		}
		if json.Unmarshal(line, &event) != nil {
			return heard{}
		}
		switch event.Type {
		case "system":
			// It tells which tools it has before it uses the first one.
			return heard{tools: event.Tools, lists: true}
		case "result":
			if event.IsError {
				return heard{problem: event.Result}
			}
			return heard{last: plain(event.Result), cost: event.Usage.cost("", true)}
		case "assistant":
			var parts []struct{ Type, Text, Name string }
			_ = json.Unmarshal(event.Message.Content, &parts)
			h := heard{cost: event.Message.Usage.cost(event.Message.ID, false)}
			h.cost.model = event.Message.Model
			for _, part := range parts {
				switch part.Type {
				case "text":
					h.said = part.Text
				case "tool_use":
					h.tools = append(h.tools, part.Name)
				}
			}
			return h
		}
		return heard{}
	},
}

type claudeUsage struct {
	Input  int64 `json:"input_tokens"`
	Kept   int64 `json:"cache_creation_input_tokens"`
	Reused int64 `json:"cache_read_input_tokens"`
	Output int64 `json:"output_tokens"`
}

func (u claudeUsage) cost(id string, all bool) cost {
	return cost{id: id, all: all, tokens: u.Input + u.Kept + u.Output, reused: u.Reused}
}

var codex = kind{
	Reviewer: Reviewer{"codex", "Codex"}, command: "codex",
	light:  []string{"-m", "gpt-6-luna", "-c", "model_reasoning_effort='low'"},
	signIn: "Open a terminal, run “codex login”, and sign in. Then ask again.",
	start: func(job Job) ([]string, []string, error) {
		options := []string{"exec", "--skip-git-repo-check", "--ephemeral", "--json", "-s", "read-only", "--ignore-user-config", "--ignore-rules"}
		// Everything that is more than thinking.
		for _, feature := range []string{"shell_tool", "unified_exec", "view_image", "image_generation", "multi_agent", "apps", "plugins", "browser_use", "computer_use", "hooks", "skill_search", "goals"} {
			options = append(options, "--disable", feature)
		}
		arguments, err := json.Marshal(agent.ArgumentsOfReview("codex"))
		return append(options,
			"-c", "web_search='disabled'",
			// In single quotes, TOML takes every letter as it is.
			"-c", "mcp_servers.strizer.command='"+job.Program+"'",
			"-c", "mcp_servers.strizer.args="+strings.ReplaceAll(string(arguments), `"`, "'"),
			"-c", "mcp_servers.strizer.tool_timeout_sec=120",
			"-c", "mcp_servers.strizer.default_tools_approval_mode='approve'",
			"-",
		), nil, err
	},
	read: func(line []byte) heard {
		var event struct {
			Type, Message string
			Error         struct{ Message string }
			Item          struct{ Type, Text, Server, Tool, Message string }
			Usage         struct {
				Input  int64 `json:"input_tokens"`
				Reused int64 `json:"cached_input_tokens"`
				Output int64 `json:"output_tokens"`
			}
		}
		if json.Unmarshal(line, &event) != nil {
			return heard{}
		}
		switch event.Type {
		case "error":
			return heard{problem: event.Message}
		case "turn.completed":
			// What was reused is a part of what went in.
			return heard{cost: cost{tokens: event.Usage.Input - event.Usage.Reused + event.Usage.Output, reused: event.Usage.Reused}}
		case "turn.failed":
			return heard{problem: event.Error.Message}
		case "item.started", "item.completed", "item.updated":
			switch event.Item.Type {
			case "agent_message":
				return heard{said: event.Item.Text}
			case "mcp_tool_call":
				return heard{tools: []string{event.Item.Server + "/" + event.Item.Tool}}
			case "reasoning", "todo_list", "error":
				return heard{}
			}
			return heard{tools: []string{event.Item.Type}}
		}
		return heard{}
	},
}

var gemini = kind{
	Reviewer: Reviewer{"gemini", "Gemini CLI"}, command: "gemini",
	light:  []string{"--model", "flash-lite"},
	signIn: "Open a terminal, run “gemini”, and sign in. Then ask again.",
	start: func(job Job) ([]string, []string, error) {
		// These settings count more than those of the person.
		path, err := settings(job, "system.json", object{
			"mcpServers":  object{"strizer": object{"command": job.Program, "args": agent.ArgumentsOfReview("gemini"), "trust": true, "timeout": 120_000}},
			"tools":       object{"core": []string{"none"}},
			"hooksConfig": object{"enabled": false}, "skills": object{"enabled": false}, "experimental": object{"enableAgents": false},
		})
		if err != nil {
			return nil, nil, err
		}
		policy := filepath.Join(job.Folder, "policy.toml")
		err = os.WriteFile(policy, []byte("[[rule]]\ntoolName = \"*\"\ndecision = \"deny\"\npriority = 1\n\n[[rule]]\nmcpName = \"strizer\"\ntoolName = \"*\"\ndecision = \"allow\"\npriority = 900\n"), 0o600)
		return []string{"--output-format", "stream-json", "--allowed-mcp-server-names", "strizer", "--extensions", "none", "--admin-policy", policy},
			[]string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH=" + path, "GEMINI_CLI_TRUST_WORKSPACE=true"}, err
	},
	read: func(line []byte) heard {
		var event struct {
			Type, Role, Content, Message, Model string
			Tool                                string `json:"tool_name"`
			Severity                            string
			Error                               struct{ Message string }
			Stats                               struct {
				Total  int64 `json:"total_tokens"`
				Reused int64 `json:"cached"`
			}
		}
		if json.Unmarshal(line, &event) != nil {
			return heard{}
		}
		switch event.Type {
		case "init":
			return heard{cost: cost{model: event.Model}}
		case "message":
			if event.Role == "assistant" {
				return heard{part: event.Content}
			}
		case "tool_use":
			return heard{tools: []string{event.Tool}}
		case "error":
			if event.Severity != "warning" {
				return heard{problem: event.Message}
			}
		case "result":
			return heard{problem: event.Error.Message, cost: cost{all: true, tokens: event.Stats.Total - event.Stats.Reused, reused: event.Stats.Reused}}
		}
		return heard{}
	},
}

var copilot = kind{
	Reviewer: Reviewer{"copilot", "GitHub Copilot"}, command: "copilot",
	light:    []string{"--model", "gpt-5-mini", "--effort", "low"},
	signIn:   "Open a terminal, run “copilot login”, and sign in. Then ask again.",
	harmless: []string{"report_intent"},
	start: func(job Job) ([]string, []string, error) {
		path, err := settings(job, "servers.json", object{"mcpServers": object{
			"strizer": object{"type": "local", "command": job.Program, "args": agent.ArgumentsOfReview("copilot"), "tools": []string{"*"}},
		}})
		tools := []string{}
		for _, tool := range agent.Tools {
			tools = append(tools, "strizer-"+tool)
		}
		return []string{
			"--additional-mcp-config", "@" + path, "--available-tools=" + strings.Join(tools, ","), "--allow-tool=strizer",
			"--deny-tool=shell", "--deny-tool=write", "--deny-tool=url", "--disable-builtin-mcps", "--no-custom-instructions", "--no-ask-user",
			"--no-auto-update", "--no-remote", "--disallow-temp-dir", "--output-format", "json", "--stream", "off",
		}, nil, err
	},
	read: func(line []byte) heard {
		var event struct {
			Type string
			Data struct {
				Content, Message, Model string
				ToolName                string
				InputTokens             int64
				OutputTokens            int64
				CacheReadTokens         int64
				ToolRequests            []struct{ Name string }
			}
		}
		if json.Unmarshal(line, &event) != nil {
			return heard{}
		}
		switch event.Type {
		case "assistant.message":
			h := heard{said: event.Data.Content}
			for _, tool := range event.Data.ToolRequests {
				h.tools = append(h.tools, tool.Name)
			}
			return h
		case "tool.execution_start":
			return heard{tools: []string{event.Data.ToolName}}
		case "assistant.usage":
			d := event.Data
			return heard{cost: cost{model: d.Model, tokens: d.InputTokens - d.CacheReadTokens + d.OutputTokens, reused: d.CacheReadTokens}}
		case "session.error":
			return heard{problem: event.Data.Message}
		}
		return heard{}
	},
}
