package update

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func testKeys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestFeedSigningAndRejection(t *testing.T) {
	pub, priv := testKeys(t)
	otherPub, _ := testKeys(t)
	sum := strings.Repeat("a", 64)
	good := Feed{Version: "0.3.0", URL: "https://example.com/Strizer-0.3.0-setup.exe", Size: 1024, SHA256: sum, Notes: []string{"Fast updates"}}

	raw, err := SignFeed(good, priv)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifyFeed(raw, pub)
	if err != nil || got.Version != "0.3.0" || len(got.Notes) != 1 {
		t.Fatalf("valid feed failed: %+v %v", got, err)
	}
	// Wrong public key must fail.
	if _, err := VerifyFeed(raw, otherPub); err == nil {
		t.Error("accepted feed signed by different key")
	}
	// Tampered payload must fail.
	tampered := strings.Replace(string(raw), "0.3.0", "0.9.9", 1)
	if _, err := VerifyFeed([]byte(tampered), pub); err == nil {
		t.Error("accepted tampered payload")
	}
	// Non-HTTPS URL must be refused at sign and verify time.
	httpFeed := good
	httpFeed.URL = "http://example.com/Strizer-0.3.0-setup.exe"
	if _, err := SignFeed(httpFeed, priv); err == nil {
		t.Error("allowed non-HTTPS download URL")
	}
}

func TestSemverAndChangelogParsing(t *testing.T) {
	if CompareSemver("0.2.1", "0.3.0") != -1 {
		t.Error("0.2.1 < 0.3.0 failed")
	}
	if CompareSemver("0.3.0", "0.3.0") != 0 {
		t.Error("0.3.0 == 0.3.0 failed")
	}
	if CompareSemver("1.0.0", "0.9.9") != 1 {
		t.Error("1.0.0 > 0.9.9 failed")
	}

	md := "# Changelog\n\n## [0.3.0] - 2026-05-01\n\n### Added\n- **Signed auto-updates** — Verify `latest.json` with Ed25519.\n- Faster scans.\n\n## [0.2.1] - 2026-04-21\n- Older note.\n"
	notes := ParseChangelogNotes(md, "0.3.0")
	want := []string{"Signed auto-updates — Verify latest.json with Ed25519.", "Faster scans."}
	if !slices.Equal(notes, want) {
		t.Fatalf("got %q, want %q", notes, want)
	}
}

func TestEndToEndDownloadVerifyAndApply(t *testing.T) {
	pub, priv := testKeys(t)
	installerBytes := []byte("fake-signed-strizer-installer-binary-payload")
	digest := sha256.Sum256(installerBytes)
	digestHex := hex.EncodeToString(digest[:])

	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest.json":
			raw, err := SignFeed(Feed{
				Version: "0.3.0",
				URL:     srv.URL + "/Strizer-0.3.0-setup.exe",
				Size:    int64(len(installerBytes)),
				SHA256:  digestHex,
				Notes:   []string{"Signed in-app updates"},
			}, priv)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			_, _ = w.Write(raw)
		case "/Strizer-0.3.0-setup.exe":
			_, _ = w.Write(installerBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// Create a fake installed folder with uninstall.exe beside strizer.exe.
	installDir := t.TempDir()
	prog := filepath.Join(installDir, "strizer.exe")
	if err := os.WriteFile(filepath.Join(installDir, "uninstall.exe"), []byte("u"), 0o600); err != nil {
		t.Fatal(err)
	}

	var launchedPath string
	var launchedArgs []string
	var readyVer string
	u := New(Options{
		Current:   "0.2.1",
		Program:   prog,
		CacheDir:  t.TempDir(),
		FeedURL:   srv.URL + "/latest.json",
		PublicKey: pub,
		Client:    srv.Client(),
		OnReady:   func(v string) { readyVer = v },
		Launch: func(path string, args ...string) error {
			launchedPath = path
			launchedArgs = args
			return nil
		},
	})

	if !u.Status().Possible {
		t.Fatal("expected Possible=true when uninstall.exe exists")
	}

	st := u.Check(context.Background())
	if !st.Ready || st.Version != "0.3.0" || st.Problem != "" || readyVer != "0.3.0" {
		t.Fatalf("unexpected status after Check: %+v readyVer=%q", st, readyVer)
	}

	// Tampering with downloaded file before Apply must be caught and refused!
	if err := os.WriteFile(u.file, []byte("corrupted"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := u.Apply(true); err == nil {
		t.Fatal("Apply launched a tampered installer!")
	}
	// Restore good bytes and verify Apply launches /S /OPEN.
	if err := os.WriteFile(u.file, installerBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := u.Apply(true); err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if launchedPath != u.file || !slices.Equal(launchedArgs, []string{"/S", "/OPEN"}) {
		t.Fatalf("unexpected launch: %q %v", launchedPath, launchedArgs)
	}
}
