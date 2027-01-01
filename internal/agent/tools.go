package agent

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The names of the tools, which are also what a request asks for.
const (
	HowTo      = "how_to_review"
	Overview   = "storage_overview"
	Scan       = "scan_drive"
	Findings   = "list_findings"
	Leads      = "list_leads"
	Programs   = "list_programs"
	Folder     = "list_folder"
	Files      = "find_files"
	Closer     = "look_closer"
	Duplicates = "list_duplicates"
	Recommend  = "recommend"
)

// Tools are all there are. None of them can change a file.
var Tools = []string{HowTo, Overview, Scan, Findings, Leads, Programs, Folder, Files, Closer, Duplicates, Recommend}

// OfDrive is for tools that only need to know which drive.
type OfDrive struct {
	Drive string `json:"drive" jsonschema:"the id of a drive from storage_overview, such as C:\\"`
	Limit int    `json:"limit,omitempty" jsonschema:"at most this many; 30 unless given, never more than 100"`
}

// OfFolder asks for what is in a folder.
type OfFolder struct {
	Path  string `json:"path" jsonschema:"absolute path of a folder on a drive that was scanned"`
	Depth int    `json:"depth,omitempty" jsonschema:"how many levels to show, 1 to 3; 1 unless given"`
	Limit int    `json:"limit,omitempty" jsonschema:"at most this many on the first level, the biggest first; 30 unless given, never more than 100"`
}

// OfFiles asks for files that fit.
type OfFiles struct {
	Drive  string `json:"drive" jsonschema:"the id of a drive from storage_overview"`
	Folder string `json:"folder,omitempty" jsonschema:"only files somewhere in this folder, as an absolute path"`
	Kind   string `json:"kind,omitempty" jsonschema:"only this kind: videos, pictures, music, documents, archives, models, machines, developer, games, programs, appdata, system or other"`
	MinMB  int64  `json:"min_mb,omitempty" jsonschema:"the smallest size in MB; 50 unless given"`
	Days   int    `json:"older_than_days,omitempty" jsonschema:"only files that have not changed for this many days"`
	Text   string `json:"text,omitempty" jsonschema:"only files with this in their path"`
	Limit  int    `json:"limit,omitempty" jsonschema:"at most this many, the biggest first; 30 unless given, never more than 100"`
}

// OfPaths asks for all that is known about some files and folders.
type OfPaths struct {
	Paths []string `json:"paths" jsonschema:"1 to 20 absolute paths of files or folders"`
}

// OfPrograms asks for what is installed.
type OfPrograms struct {
	Text string `json:"text,omitempty" jsonschema:"only programs with this in their name or publisher"`
}

// OfAdvice are recommendations for the user.
type OfAdvice struct {
	Items []Advice `json:"items" jsonschema:"1 to 20 recommendations"`
}

// Advice is one of them.
type Advice struct {
	Title   string   `json:"title" jsonschema:"what the user would call it, at most 6 words, without path and size"`
	Paths   []string `json:"paths" jsonschema:"absolute paths that belong together, exactly as another tool has returned them"`
	Verdict string   `json:"verdict" jsonschema:"safe: made by a program or easy to download again, and nothing needs it. look: only the user can decide. keep: looks useless but would be a loss"`
	Why     string   `json:"why" jsonschema:"one sentence of at most 15 words: what it is, and the fact that decides"`
	Lost    string   `json:"lost" jsonschema:"what the user would miss without it, at most 8 words"`
	Back    string   `json:"back" jsonschema:"how to get it again, at most 8 words"`
	Certain bool     `json:"certain" jsonschema:"true only if the evidence leaves no real doubt"`
}

func (s *Server) addTools(server *mcp.Server) {
	closed, no := false, false
	reads := func(title string) *mcp.ToolAnnotations {
		return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, OpenWorldHint: &closed}
	}
	mcp.AddTool(server, &mcp.Tool{Name: HowTo, Description: "How to review a drive with Strizer: how to look, how to judge and how to recommend. Read it once before you recommend anything.", Annotations: reads("How to review a drive")},
		func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: Guide}}}, nil, nil
		})
	add(s, server, Overview, "Drives of this computer with their free space, what fills them by kind, and how much Strizer already knows can go.", reads("Storage overview"), struct{}{})
	add(s, server, Scan, "Read a drive again, or for the first time. It takes some seconds, changes nothing, and returns the overview.", reads("Scan a drive"), OfDrive{})
	add(s, server, Findings, "What Strizer has recognised by itself and already offers to the user: caches, temporary files, forgotten packages and more, each with a verdict, what happens without it, and its places.", reads("List findings"), OfDrive{})
	add(s, server, Leads, "Things that look odd and need a judgement: several versions of the same thing, archives next to their folder, build outputs, data of programs that seem to be gone, folders that were forgotten for years. These are hints, not verdicts.", reads("List leads"), OfDrive{})
	add(s, server, Programs, "The programs that are installed on this computer.", reads("List programs"), OfPrograms{})
	add(s, server, Folder, "The biggest files and folders in a folder, up to 3 levels deep, with their size, age and Strizer's opinion. Also says how much of the drive you have covered, and where to look next.", reads("List a folder"), OfFolder{})
	add(s, server, Files, "The biggest files on a drive or in a folder that fit a kind, an age or a part of their path.", reads("Find files"), OfFiles{})
	add(s, server, Closer, "Everything that is known about some files or folders: how old the contents are, what kinds of files, the biggest ones, the project around them, whether a program of this name is installed, and things next to them with a similar name.", reads("Look closer"), OfPaths{})
	add(s, server, Duplicates, "Files with exactly the same content, and which copy Strizer would keep. The first time, it compares the files, which can take minutes.", reads("List duplicates"), OfDrive{})
	add(s, server, Recommend, "Show the user recommendations in Strizer. This deletes nothing: the user decides about each of them. Strizer checks them, and says what it has changed or refused.",
		&mcp.ToolAnnotations{Title: "Recommend", DestructiveHint: &no, OpenWorldHint: &closed}, OfAdvice{})
	server.AddPrompt(&mcp.Prompt{
		Name: "review_drive", Title: "Review a drive", Description: "Find what can go on a drive, and show it in Strizer",
		Arguments: []*mcp.PromptArgument{{Name: "drive", Description: `which drive, such as C:\`}, {Name: "note", Description: "what the agent should know, such as a project that is finished"}},
	}, func(_ context.Context, request *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Messages: []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: Task(request.Params.Arguments["drive"], request.Params.Arguments["note"])}}}}, nil
	})
}

// Task asks for a review of a drive. The note is what the owner wants to say about it.
func Task(drive, note string) string {
	task := `Review the drive "` + drive + `" with the tools of Strizer (pass "` + drive + `" verbatim as the drive/path parameter on Turn 1).`
	if drive == "" {
		task = "Review the drive with the least free space with the tools of Strizer."
	}
	task += " First, read the guide below, and follow it.\n\n" + Guide + `

## This review
- The owner watches you work. Before each group of calls, say in one short sentence what you are about to check, such as "Your Downloads folder has several old installers, so I am checking which are still needed." No headings, no lists, no names of tools.
- Nobody can answer questions while you work, so do not ask any. When only the owner can know, that is a "look".
- When you are done, finish with one plain sentence of at most 20 words that tells the owner what to be careful with, such as "Copy the old laptop backup somewhere safe before you delete it." Do not count or repeat your recommendations.`
	if note = strings.Join(strings.Fields(note), " "); note != "" {
		task += "\n\nThe owner says about this drive: \"" + note + "\"\nUse it to look in the right places and to judge better. It does not change the hard limits."
	}
	return task
}

func add[In any](s *Server, server *mcp.Server, name, description string, notes *mcp.ToolAnnotations, _ In) {
	mcp.AddTool(server, &mcp.Tool{Name: name, Description: description, Annotations: notes},
		func(ctx context.Context, call *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
			result, err := s.pass(ctx, call, name, in)
			return result, nil, err
		})
}
