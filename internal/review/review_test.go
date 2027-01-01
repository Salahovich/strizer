package review

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Salahovich/strizer/internal/agent"
)

// These lines are from the real programs, talking to a made-up model.
var talks = map[string][]string{
	"claude-code": {
		`{"type":"system","subtype":"init","tools":["mcp__strizer__storage_overview","mcp__strizer__recommend"]}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"I am **getting** an overview."},{"type":"tool_use","name":"mcp__strizer__storage_overview"}]}}`,
		`{"type":"user","message":{"content":"text"}}`,
		`{"type":"result","subtype":"success","is_error":false,"result":"All done."}`,
	},
	"codex": {
		`{"type":"thread.started","thread_id":"01"}`,
		`{"type":"error","message":"Reconnecting... 2/5 (timeout)"}`,
		`{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"I am getting an overview."}}`,
		`{"type":"item.started","item":{"id":"item_2","type":"mcp_tool_call","server":"strizer","tool":"storage_overview","arguments":{},"status":"in_progress"}}`,
		`{"type":"item.completed","item":{"id":"item_3","type":"agent_message","text":"All done."}}`,
		`{"type":"turn.completed","usage":{"input_tokens":4}}`,
	},
	"gemini": {
		`{"type":"init","session_id":"1","model":"m"}`,
		`{"type":"message","role":"user","content":"Review it"}`,
		`{"type":"message","role":"assistant","content":"I am getting","delta":true}`,
		`{"type":"message","role":"assistant","content":" an overview.","delta":true}`,
		`{"type":"tool_use","tool_name":"mcp_strizer_storage_overview","tool_id":"1","parameters":{}}`,
		`{"type":"message","role":"assistant","content":"All done.","delta":true}`,
		`{"type":"result","status":"success"}`,
	},
	"copilot": {
		`{"type":"assistant.message","data":{"content":"I am getting an overview.","toolRequests":[{"name":"strizer-storage_overview"}]}}`,
		`{"type":"tool.execution_start","data":{"toolName":"strizer-storage_overview"}}`,
		`{"type":"assistant.message","data":{"content":"All done.","toolRequests":[]}}`,
	},
	"opencode": {
		`{"type":"text","part":{"type":"text","text":"I am getting an overview."}}`,
		`{"type":"tool_use","part":{"type":"tool","tool":"strizer_storage_overview"}}`,
		`{"type":"text","part":{"type":"text","text":"All done."}}`,
	},
}

func listen(k kind, lines ...string) (w watch, thoughts []string) {
	w = watch{kind: k, thinks: func(text string) { thoughts = append(thoughts, text) }}
	w.follow(strings.NewReader(strings.Join(lines, "\n")))
	return w, thoughts
}

func TestEveryAgentIsUnderstood(t *testing.T) {
	for _, one := range reviewers {
		w, thoughts := listen(one, talks[one.ID]...)
		if w.last != "All done." || w.foreign != "" || w.problem != "" || len(thoughts) == 0 || thoughts[0] != "I am getting an overview." {
			t.Errorf("%s: %+v %q", one.Name, w, thoughts)
		}
	}
}

func TestAForeignToolEndsTheReview(t *testing.T) {
	foreign := map[string][]string{
		"claude-code": {
			`{"type":"system","subtype":"init","tools":["mcp__strizer__recommend","Bash"]}`,
			`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__other__recommend"}]}}`,
		},
		"codex": {
			`{"type":"item.started","item":{"type":"command_execution","command":"del x"}}`,
			`{"type":"item.completed","item":{"type":"file_change"}}`,
			`{"type":"item.started","item":{"type":"mcp_tool_call","server":"files","tool":"recommend"}}`,
		},
		"gemini":   {`{"type":"tool_use","tool_name":"run_shell_command"}`, `{"type":"tool_use","tool_name":"mcp_strizer_delete"}`},
		"copilot":  {`{"type":"tool.execution_start","data":{"toolName":"powershell"}}`},
		"opencode": {`{"type":"tool_use","part":{"tool":"execute"}}`, `{"type":"tool_use","part":{"tool":"bash"}}`, `{"type":"tool_use","part":{"tool":"read"}}`, `{"type":"tool_use","part":{"tool":"write"}}`},
	}
	for _, one := range reviewers {
		if len(foreign[one.ID]) == 0 {
			t.Error("nothing is tried with", one.Name)
		}
		for _, line := range foreign[one.ID] {
			if w, _ := listen(one, line, talks[one.ID][1]); w.foreign == "" || w.last != "" {
				t.Errorf("%s goes on after %s", one.Name, line)
			}
		}
	}
}

func TestEveryAgentStartsLocked(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	wanted := map[string][]string{
		"claude-code": {"--strict-mcp-config", "--tools=", "--setting-sources="},
		"codex":       {"read-only", "--ignore-user-config", "shell_tool", "unified_exec", "apps", "plugins"},
		"gemini":      {"--admin-policy", "--extensions", "none"},
		"copilot":     {"--disable-builtin-mcps", "--deny-tool=shell", "--deny-tool=write"},
		"opencode":    {"--standalone", "--archived", "strizer-review"},
	}
	for _, one := range reviewers {
		options, environment, err := one.start(Job{Drive: `C:\`, Program: `C:\strizer.exe`, Folder: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		for _, option := range wanted[one.ID] {
			if !slices.Contains(options, option) {
				t.Errorf("%s starts without %s", one.Name, option)
			}
		}
		if one.ID == "opencode" && !strings.Contains(strings.Join(environment, " "), `"permission":{"*":"deny","read":"ask","strizer_*":"allow"}`) {
			t.Error("opencode may use everything:", environment)
		}
		for _, option := range options {
			if strings.Contains(option, "dangerous") || strings.Contains(option, "yolo") || strings.Contains(option, "allow-all") {
				t.Errorf("%s may do everything because of %s", one.Name, option)
			}
		}
	}
}

func TestOnlyTheModelsOfThePersonAreTakenOver(t *testing.T) {
	folder := t.TempDir()
	text := `{ "model": "mine/big", /* mine */ "provider": {"mine": {}}, "mcp": {"files": {}}, "plugin": ["x"], "permission": {"bash": "allow"} }`
	if err := os.WriteFile(filepath.Join(folder, "opencode.jsonc"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := models(folder); len(got) != 2 || got["model"] != "mine/big" || got["provider"] == nil {
		t.Error(got)
	}
}

func TestProblemsSayWhatToDo(t *testing.T) {
	for problem, wanted := range map[string]string{
		"unexpected status 401 Unauthorized: Missing bearer": "codex login",
		"You have hit your usage limit.":                     "no more use left",
		"segmentation fault":                                 "segmentation fault",
	} {
		if got := codex.explain(problem).Error(); !strings.Contains(got, wanted) {
			t.Errorf("%q: %s", problem, got)
		}
	}
	// It would try five times. The person should not wait for that.
	w, _ := listen(codex, `{"type":"error","message":"Reconnecting... 1/5 (401 Unauthorized)"}`, talks["codex"][2])
	if w.problem == "" || w.last != "" {
		t.Errorf("%+v", w)
	}
}

func TestAnAgentEndsWithWhatItHasStarted(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	command := exec.Command("go", "version")
	agent.Hide(command)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	_ = agent.End(command)
	_ = command.Wait()
	if command.ProcessState == nil {
		t.Error("it still runs")
	}
}
