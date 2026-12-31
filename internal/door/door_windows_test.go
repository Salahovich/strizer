package door

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// The test starts itself once more, to find out who its parent is then.
const noteFlag = "-note-parent="

func TestMain(m *testing.M) {
	if file, yes := strings.CutPrefix(os.Args[len(os.Args)-1], noteFlag); yes {
		note := strconv.Itoa(os.Getppid())
		if os.WriteFile(file+".new", []byte(note), 0o600) == nil {
			_ = os.Rename(file+".new", file)
		}
		return
	}
	os.Exit(m.Run())
}

// at is short, because the path of a socket can only have about 100 letters.
func at(t *testing.T) string {
	folder, err := os.MkdirTemp("", "door")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	return filepath.Join(folder, "s")
}

func TestAnswers(t *testing.T) {
	path := at(t)
	listener, err := Listen(path, func(_ context.Context, question string) string { return question + "!" })
	if err != nil {
		t.Fatal(err)
	}
	if answer, err := Ask[string, string](t.Context(), Door{Path: path}, "hello"); err != nil || answer != "hello!" {
		t.Fatalf("got %q, %v", answer, err)
	}
	_ = listener.Close()
	if _, err := Ask[string, string](t.Context(), Door{Path: path}, "hello"); !errors.Is(err, ErrShut) {
		t.Fatalf("a closed door says %v", err)
	}
}

func TestStartsWhenNobodyIsThere(t *testing.T) {
	path, starts := at(t), 0
	door := Door{Path: path, Start: func() error {
		starts++
		time.AfterFunc(200*time.Millisecond, func() {
			listener, err := Listen(path, func(_ context.Context, n int) int { return n + 1 })
			if err == nil {
				t.Cleanup(func() { _ = listener.Close() })
			}
		})
		return nil
	}}
	for range 2 {
		if answer, err := Ask[int, int](t.Context(), door, 1); err != nil || answer != 2 {
			t.Fatalf("got %d, %v", answer, err)
		}
	}
	if starts != 1 {
		t.Fatalf("started %d times", starts)
	}
}

func TestAnswerEndsWithTheOneWhoAsks(t *testing.T) {
	path, ended := at(t), make(chan struct{})
	listener, err := Listen(path, func(ctx context.Context, _ int) int {
		<-ctx.Done()
		close(ended)
		return 0
	})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := Ask[int, int](ctx, Door{Path: path}, 1); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("still works on an answer that nobody waits for")
	}
}

func TestStartedByTheShell(t *testing.T) {
	if packaged() {
		t.Error("a test is not in a package")
	}
	var shell uint32
	if _, err := windows.GetWindowThreadProcessId(windows.GetShellWindow(), &shell); err != nil {
		t.Skip("nobody is signed in here")
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for byShell, want := range map[bool]int{true: int(shell), false: os.Getpid()} {
		file := filepath.Join(t.TempDir(), "parent")
		if err := startAlone(program, byShell, noteFlag+file); err != nil {
			t.Fatal(err)
		}
		var parent []byte
		for limit := time.Now().Add(10 * time.Second); parent == nil && time.Now().Before(limit); time.Sleep(20 * time.Millisecond) {
			parent, _ = os.ReadFile(file)
		}
		if string(parent) != strconv.Itoa(want) {
			t.Errorf("by the shell %v: the parent is %q, not %d", byShell, parent, want)
		}
	}
}
