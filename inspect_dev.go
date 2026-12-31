//go:build !production

package main

import "os"

// browserArguments lets a build for development be looked into: STRIZER_INSPECT is a port for the tools of a browser.
func browserArguments() []string {
	if port := os.Getenv("STRIZER_INSPECT"); port != "" {
		return []string{"--remote-debugging-port=" + port}
	}
	return nil
}
