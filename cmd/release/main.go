// Command release generates Ed25519 keys, signed latest.json feeds, and release notes from CHANGELOG.md.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Salahovich/strizer/internal/update"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: release <keygen|feed|notes> [flags]")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "keygen":
		runKeygen(os.Args[2:])
	case "feed":
		runFeed(os.Args[2:])
	case "notes":
		runNotes(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", os.Args[1])
		os.Exit(1)
	}
}

func runKeygen(args []string) {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	out := fs.String("out", "", "path to write base64 private key (0600)")
	_ = fs.Parse(args)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	must(err)
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	privB64 := base64.StdEncoding.EncodeToString(priv)
	if *out != "" {
		must(os.WriteFile(*out, []byte(privB64+"\n"), 0o600))
		fmt.Println("PUBLIC:", pubB64)
		fmt.Println("PRIVATE_WRITTEN:", *out)
		return
	}
	fmt.Println("PUBLIC:", pubB64)
	fmt.Println("PRIVATE:", privB64)
}

func runFeed(args []string) {
	fs := flag.NewFlagSet("feed", flag.ExitOnError)
	version := fs.String("version", "", "semver version (e.g. 0.3.0)")
	baseURL := fs.String("url", "", "HTTPS base download URL")
	file := fs.String("file", "", "path to Windows setup installer")
	changelog := fs.String("changelog", "CHANGELOG.md", "path to CHANGELOG.md")
	out := fs.String("out", "latest.json", "output path for signed latest.json")
	_ = fs.Parse(args)

	keyB64 := strings.TrimSpace(os.Getenv("STRIZER_UPDATE_KEY"))
	if keyB64 == "" {
		fmt.Fprintln(os.Stderr, "STRIZER_UPDATE_KEY is not set")
		os.Exit(1)
	}
	privBytes, err := base64.StdEncoding.DecodeString(keyB64)
	must(err)
	info, err := os.Stat(*file)
	must(err)
	sum, err := hashFile(*file)
	must(err)
	md, err := os.ReadFile(*changelog)
	must(err)

	feed := update.Feed{
		Version: *version,
		URL:     strings.TrimRight(*baseURL, "/") + "/" + filepath.Base(*file),
		Size:    info.Size(),
		SHA256:  sum,
		Notes:   update.ParseChangelogNotes(string(md), *version),
	}
	signed, err := update.SignFeed(feed, ed25519.PrivateKey(privBytes))
	must(err)
	must(os.WriteFile(*out, signed, 0o644))
	fmt.Printf("signed %s (%s, %d bytes, %d notes)\n", *out, feed.Version, feed.Size, len(feed.Notes))
}

func runNotes(args []string) {
	fs := flag.NewFlagSet("notes", flag.ExitOnError)
	version := fs.String("version", "", "semver version")
	changelog := fs.String("changelog", "CHANGELOG.md", "path to CHANGELOG.md")
	_ = fs.Parse(args)

	md, err := os.ReadFile(*changelog)
	must(err)
	for _, note := range update.ParseChangelogNotes(string(md), *version) {
		fmt.Println("- " + note)
	}
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
