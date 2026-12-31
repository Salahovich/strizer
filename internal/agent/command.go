package agent

import (
	"cmp"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Some of these programs need seconds to start.
const commandTime = 40 * time.Second

// find looks for a program where the shell does, and where its installer puts it.
func find(program string, p Places) string {
	if path, err := exec.LookPath(program); err == nil {
		return path
	}
	for _, path := range []string{
		filepath.Join(p.Home, ".local", "bin", program+".exe"),
		filepath.Join(p.Roaming, "npm", program+".cmd"),
	} {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// byCommand lets an app add the server itself. The options are its own.
func byCommand(program string, options ...string) func(file, id, path string) error {
	return func(_, id, path string) error {
		// It refuses a name that is there already.
		_ = run(program, slices.Concat([]string{"mcp", "remove"}, options, []string{key})...)
		arguments := slices.Concat([]string{"mcp", "add"}, options, []string{key, "--", path}, Arguments(id))
		return run(program, arguments...)
	}
}

func leaveByCommand(program string, options ...string) func(file string) error {
	return func(string) error {
		return run(program, slices.Concat([]string{"mcp", "remove"}, options, []string{key})...)
	}
}

// run is only another one in tests.
var run = func(program string, arguments ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), commandTime)
	defer cancel()
	command := exec.CommandContext(ctx, find(program, Here()), arguments...)
	hide(command)
	command.Dir, _ = os.UserHomeDir()
	out, err := command.CombinedOutput()
	if ctx.Err() != nil {
		return errors.New(program + " did not answer in time. Try again.")
	}
	if err != nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		return errors.New(program + " could not do it: " + cmp.Or(strings.TrimSpace(lines[len(lines)-1]), err.Error()))
	}
	return nil
}

// Find looks for a program of an agent. It is empty when there is none.
func Find(program string) string { return find(program, Here()) }

// Hide keeps the black window of a command away.
func Hide(command *exec.Cmd) { hide(command) }

// End stops a command and all that it has started.
func End(command *exec.Cmd) error { return end(command) }
