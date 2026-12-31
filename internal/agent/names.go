package agent

import (
	"strings"
	"unicode"
)

// Flag starts Strizer for an agent. The name of an app that Strizer knows can follow, as in --mcp=cursor.
const Flag = "--mcp"

// Started tells from the arguments of the program whether an app wants to talk
// to Strizer for an agent, and which one.
func Started(args []string) (app string, yes bool) {
	if len(args) == 0 {
		return "", false
	}
	flag, app, _ := strings.Cut(args[0], "=")
	return app, flag == Flag
}

// Arguments start Strizer for an app.
func Arguments(app string) []string {
	if app == "" {
		return []string{Flag}
	}
	return []string{Flag + "=" + app}
}

// reviewing at the end of an app says that Strizer has started it for a review.
const reviewing = "@review"

// ArgumentsOfReview start Strizer for an agent that reviews a drive.
func ArgumentsOfReview(app string) []string { return Arguments(app + reviewing) }

// How apps call themselves in the protocol.
var names = map[string]string{
	"claude-code":              "Claude Code",
	"claude-ai":                "Claude",
	"codex-mcp-client":         "Codex",
	"cursor-vscode":            "Cursor",
	"gemini-cli-mcp-client":    "Gemini CLI",
	"github-copilot":           "GitHub Copilot",
	"visual studio code":       "VS Code",
	"opencode":                 "opencode",
	"windsurf-client":          "Windsurf",
	"github-copilot-developer": "GitHub Copilot",
}

const longestName = 40

// nameOf is what the person reads. An app can call itself anything, so this is only a label.
func nameOf(name, title, app string) string {
	if app, review := strings.CutSuffix(app, reviewing); review {
		return nameOf("", "", app)
	}
	if known := names[strings.ToLower(strings.TrimSpace(name))]; known != "" {
		return known
	}
	for _, k := range apps {
		if k.id == app {
			return k.name
		}
	}
	for _, given := range []string{title, name} {
		if clean := cleanName(given); clean != "" {
			return clean
		}
	}
	return "An AI agent"
}

func cleanName(name string) string {
	name = strings.Join(strings.FieldsFunc(name, func(r rune) bool { return unicode.IsSpace(r) || !unicode.IsPrint(r) }), " ")
	if letters := []rune(name); len(letters) > longestName {
		name = strings.TrimSpace(string(letters[:longestName-1])) + "…"
	}
	return name
}
