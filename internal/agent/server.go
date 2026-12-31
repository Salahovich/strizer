// Package agent lets AI agents ask about the drives, over the Model Context
// Protocol. They can look and advise. There is no way to delete in here.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/door"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// answerTime is how long Strizer has for anything. It may have to start and scan first.
const answerTime = 100 * time.Second

// Request is what the program that an app has started passes on to the Strizer that is running.
type Request struct {
	Do    string          `json:"do"`
	Agent string          `json:"agent"`
	App   string          `json:"app"`
	With  json.RawMessage `json:"with,omitempty"`
	// Review is true for an agent that Strizer has started itself.
	Review bool `json:"review,omitempty"`
}

// Reply is the answer, or what went wrong in words for the agent.
type Reply struct {
	Problem string          `json:"problem,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}

// Hello only says that an app has started its agent.
const Hello = "hello"

// Server speaks the protocol with one app.
type Server struct {
	folder string
	app    string
	review bool
	ask    func(ctx context.Context, request Request, start bool) (Reply, error)
}

// New keeps the door to Strizer in the folder. The app is one of those that Strizer knows, or empty.
func New(folder, app string) *Server {
	app, review := strings.CutSuffix(app, reviewing)
	s := &Server{folder: folder, app: app, review: review}
	s.ask = func(ctx context.Context, request Request, start bool) (Reply, error) {
		way := door.Door{Path: socket(folder)}
		if start {
			way.Start = door.StartHidden
		}
		return door.Ask[Request, Reply](ctx, way, request)
	}
	return s
}

func socket(folder string) string { return filepath.Join(folder, "strizer.sock") }

// Listen answers what agents ask, until the result is closed.
func Listen(folder string, answer func(context.Context, Request) Reply) (io.Closer, error) {
	return door.Listen(socket(folder), func(ctx context.Context, request Request) Reply {
		if request.Do == Hello {
			// The other side has done so too, but Windows can give the programs of an app another folder.
			saw(folder, request.App)
			return Reply{}
		}
		return answer(ctx, request)
	})
}

// Run talks to the app that has started this program, until the app is done.
func (s *Server) Run(ctx context.Context, version string) error {
	err := s.server(version).Run(ctx, &mcp.StdioTransport{})
	if errors.Is(err, io.EOF) || errors.Is(err, os.ErrClosed) {
		return nil
	}
	return err
}

func (s *Server) server(version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "strizer", Title: "Strizer", Version: version}, &mcp.ServerOptions{
		Instructions: instructions,
		Capabilities: &mcp.ServerCapabilities{},
		InitializedHandler: func(ctx context.Context, request *mcp.InitializedRequest) {
			if s.review {
				return
			}
			saw(s.folder, s.app)
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			_, _ = s.ask(ctx, Request{Do: Hello, Agent: s.nameOf(request.ClientInfo()), App: s.app}, false)
		},
	})
	s.addTools(server)
	return server
}

func (s *Server) nameOf(client *mcp.Implementation) string {
	if client == nil {
		return nameOf("", "", s.app)
	}
	return nameOf(client.Name, client.Title, s.app)
}

// pass gives a question to Strizer. Its problem becomes an error, which the agent reads.
func (s *Server) pass(ctx context.Context, call *mcp.CallToolRequest, do string, with any) (*mcp.CallToolResult, error) {
	text, err := json.Marshal(with)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, answerTime)
	defer cancel()
	reply, err := s.ask(ctx, Request{Do: do, Agent: s.nameOf(call.ClientInfo()), App: s.app, With: text, Review: s.review}, true)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return nil, errors.New("Strizer is still busy with this. Wait a moment, then call the same tool again.")
	case err != nil:
		return nil, errors.New("Strizer does not answer. Ask the user to open it, then try again.")
	case reply.Problem != "":
		return nil, errors.New(reply.Problem)
	}
	// Most answers are plain text, because JSON would write every \ of a path twice.
	answer := string(reply.Result)
	var plain string
	if json.Unmarshal(reply.Result, &plain) == nil {
		answer = plain
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: answer}}}, nil
}
