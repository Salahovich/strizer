package review

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Salahovich/strizer/internal/model"
)

// The lines of Claude Code are real. Those of the others follow what their programs describe.
func TestEveryAgentTellsWhatItCosts(t *testing.T) {
	for id, one := range map[string]struct {
		lines          []string
		model          string
		tokens, reused int64
	}{
		"claude-code": {[]string{
			`{"type":"assistant","message":{"model":"claude-haiku-5-5","id":"m1","content":[{"type":"text","text":"Hi"}],"usage":{"input_tokens":2,"cache_creation_input_tokens":3666,"cache_read_input_tokens":649,"output_tokens":5}}}`,
			`{"type":"assistant","message":{"model":"claude-haiku-5-5","id":"m1","content":[],"usage":{"input_tokens":2,"cache_creation_input_tokens":3666,"cache_read_input_tokens":649,"output_tokens":7}}}`,
			`{"type":"assistant","message":{"model":"claude-haiku-5-5","id":"m2","content":[],"usage":{"input_tokens":1,"cache_read_input_tokens":4000,"output_tokens":10}}}`,
		}, "claude-haiku-5-5", 3686, 4649},
		"codex":    {[]string{`{"type":"turn.completed","usage":{"input_tokens":900,"cached_input_tokens":600,"output_tokens":50}}`}, "", 350, 600},
		"gemini":   {[]string{`{"type":"init","model":"flash"}`, `{"type":"result","status":"success","stats":{"total_tokens":500,"cached":200}}`}, "flash", 300, 200},
		"copilot":  {[]string{`{"type":"assistant.usage","data":{"model":"small","inputTokens":100,"cacheReadTokens":60,"outputTokens":5}}`, `{"type":"assistant.usage","data":{"model":"small","inputTokens":10,"outputTokens":5}}`}, "small", 60, 60},
		"opencode": {[]string{`{"type":"step_finish","part":{"tokens":{"input":10,"output":5,"reasoning":1,"cache":{"read":70,"write":4}}}}`}, "", 20, 70},
	} {
		var got model.Spent
		at := kindOf(id)
		w := watch{kind: at, thinks: func(string) {}, bill: bill{tell: func(s model.Spent) { got = s }}}
		for _, line := range one.lines {
			w.hear(at.read([]byte(line)))
		}
		if got.Model != one.model || got.Tokens != one.tokens || got.Reused != one.reused {
			t.Errorf("%s: %+v", id, got)
		}
		if len(at.light) == 0 && id != "opencode" {
			t.Error("there is no small model for", id)
		}
	}
}

func TestAnAgentWithoutTheSmallModelTakesItsOwn(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the program of this test is for Windows")
	}
	folder := t.TempDir()
	script := "@echo off\r\nif \"%1\"==\"--small\" (echo error: The model tiny is not supported with this account. 1>&2 & exit /b 1)\r\n" +
		"echo {\"type\":\"text\",\"part\":{\"text\":\"All done.\"}}\r\n"
	if err := os.WriteFile(filepath.Join(folder, "pretender.cmd"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+";"+os.Getenv("PATH"))
	pretender := kind{Reviewer: Reviewer{"pretender", "Pretender"}, command: "pretender", light: []string{"--small"}, read: opencode.read,
		start: func(Job) ([]string, []string, error) { return nil, nil, nil }}
	before := reviewers
	defer func() { reviewers = before }()
	reviewers = append([]kind{pretender}, before...)
	words, err := Run(context.Background(), "pretender", Job{Drive: `C:\`, Folder: t.TempDir(), Thinks: func(string) {}})
	if err != nil || words != "All done." {
		t.Errorf("%q %v", words, err)
	}
	for _, said := range []string{
		"There's an issue with the selected model (haiku). It may not exist or you may not have access to it.", "error: unknown option '--effort'",
		"The 'gpt-6-luna' model is not supported when using Codex with a ChatGPT account.", "ModelNotFoundError: Requested entity was not found. model not found",
	} {
		if !refused.MatchString(said) {
			t.Error("does not take another model after:", said)
		}
	}
	for _, said := range []string{"You have hit your usage limit.", "Not logged in", "connection reset"} {
		if refused.MatchString(said) {
			t.Error("takes another model after:", said)
		}
	}
}

func kindOf(id string) kind {
	for _, one := range reviewers {
		if one.ID == id {
			return one
		}
	}
	return kind{}
}
