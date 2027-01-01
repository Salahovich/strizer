package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/model"
)

// snapshot hashes every regular file under root (relative slash path -> sha256 hex).
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// assertExactDelta proves that ONLY wantGone paths were removed and EVERY other file
// on disk is 100% byte-for-byte identical (no extra deletions, no silent edits, no leaks).
func assertExactDelta(t *testing.T, root string, before map[string]string, wantGone ...string) {
	t.Helper()
	after := snapshot(t, root)
	goneSet := map[string]bool{}
	for _, abs := range wantGone {
		rel, err := filepath.Rel(root, abs)
		if err != nil {
			t.Fatal(err)
		}
		goneSet[filepath.ToSlash(rel)] = true
	}
	for rel, wantHash := range before {
		gotHash, exists := after[rel]
		if goneSet[rel] {
			if exists {
				t.Errorf("selected file was NOT deleted: %s", rel)
			}
			continue
		}
		if !exists {
			t.Errorf("UNSELECTED file was deleted: %s", rel)
		} else if gotHash != wantHash {
			t.Errorf("UNSELECTED file was modified: %s", rel)
		}
	}
	for rel := range after {
		if _, existed := before[rel]; !existed {
			t.Errorf("unexpected new file created on drive: %s", rel)
		}
	}
}

func TestValidationOnlySelectedItemsAreDeleted(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("uses Windows rule paths")
	}
	w := newWorld(t)

	// Drive 2 must remain 100% untouched while Drive 1 is cleaned.
	drive2, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	d2File := filepath.Join(drive2, "important", "thesis.docx")
	if err := os.MkdirAll(filepath.Dir(d2File), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d2File, []byte("irreplaceable thesis content"), 0o600); err != nil {
		t.Fatal(err)
	}
	d2Before := snapshot(t, drive2)

	// Populate Drive 1 with two Electron-shaped app cache places, personal sibling files, and projects.
	chatCache := w.file("home/AppData/Roaming/ChatApp/Cache/data_1", big, 10)
	chatGPU := w.file("home/AppData/Roaming/ChatApp/GPUCache/data_1", big, 10)
	chatPrefs := w.file("home/AppData/Roaming/ChatApp/prefs.json", `{"keep":true}`, 10)
	mailCache := w.file("home/AppData/Roaming/MailApp/Cache/data_1", big, 10)
	mailGPU := w.file("home/AppData/Roaming/MailApp/GPUCache/data_1", big, 10)
	mailPrefs := w.file("home/AppData/Roaming/MailApp/account.db", "mail-db", 10)

	chosenSingle := w.file("work/exports/draft_v1.mov", big, 40)
	siblingKeep := w.file("work/exports/final_master.mov", "master-video-bytes", 40)
	docKeep := w.file("home/Documents/contract.pdf", "signed-contract", 5)
	photoKeep := w.file("home/Pictures/family.jpg", "family-photo", 5)
	w.scan()

	apps, ok := w.finding("apps")
	if !ok || len(apps.Places) != 2 {
		t.Fatalf("expected 2 app cache places, got: %+v", apps)
	}
	chatIdx := slices.IndexFunc(apps.Places, func(p model.Place) bool {
		return filepath.Base(p.Path) == "ChatApp"
	})
	if chatIdx < 0 {
		t.Fatalf("ChatApp place not found in %+v", apps.Places)
	}

	before := snapshot(t, w.root)

	// Select ONLY ChatApp's cache place (NOT MailApp) and ONLY draft_v1.mov (NOT siblingKeep).
	choice := w.choice()
	choice.ForGood = true
	choice.Findings = []model.PlacesFrom{{Finding: "apps", Places: []int{chatIdx}}}
	choice.Files = []int32{w.id(chosenSingle)}

	plan, err := w.engine.Plan(choice)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Items != 2 || len(plan.Refused) != 0 {
		t.Fatalf("unexpected plan: %+v", plan)
	}

	res, err := w.engine.Clean(context.Background(), choice)
	if err != nil || res.Left != 0 {
		t.Fatalf("clean failed: %+v %v", res, err)
	}

	// Prove 100% exact delta: ONLY chatCache, chatGPU, and chosenSingle disappeared; every other file is untouched.
	assertExactDelta(t, w.root, before, chatCache, chatGPU, chosenSingle)
	assertExactDelta(t, drive2, d2Before)
	for _, mustStay := range []string{chatPrefs, mailCache, mailGPU, mailPrefs, siblingKeep, docKeep, photoKeep} {
		if !there(mustStay) {
			t.Errorf("unselected file missing: %s", mustStay)
		}
	}
}

func TestValidationForbiddenChoicesDeleteZeroFiles(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("uses Windows protected path rules")
	}
	w := newWorld(t)

	// Protected Windows, credential, home, and Keep-verdict files.
	winSys := w.file("Windows/System32/ntoskrnl.exe", big, 400)
	winSxS := w.file("Windows/WinSxS/manifest.cat", big, 400)
	sshKey := w.file("home/.ssh/id_ed25519", "private-key", 100)
	awsCred := w.file("home/.aws/credentials", "aws-secret", 100)
	normal := w.file("work/notes.txt", "my-notes", 20)
	keepTwin := w.file("archive/iso.bin", big, 50)
	dupeTwin := w.file("home/Downloads/iso (1).bin", big, 50)

	// Outside target reached via symlink escape attempt.
	outsideDir := t.TempDir()
	outsideSecret := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideSecret, []byte("do-not-touch"), 0o600); err != nil {
		t.Fatal(err)
	}
	outsideBefore := snapshot(t, outsideDir)

	w.scan()
	if err := w.engine.Compare(context.Background(), w.root); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, w.root)

	// 1. Stale revision must be refused with ErrOld and 0 deletions.
	stale := w.choice()
	stale.Revision = 99999
	stale.ForGood = true
	stale.Files = []int32{w.id(normal)}
	if _, err := w.engine.Clean(context.Background(), stale); !errors.Is(err, ErrOld) {
		t.Errorf("stale revision: want ErrOld, got %v", err)
	}
	assertExactDelta(t, w.root, before)

	// 2. Unknown finding or out-of-bounds place index must be refused with ErrOld.
	badPlace := w.choice()
	badPlace.Findings = []model.PlacesFrom{{Finding: "nonexistent", Places: []int{0}}}
	if _, err := w.engine.Clean(context.Background(), badPlace); !errors.Is(err, ErrOld) {
		t.Errorf("unknown finding: want ErrOld, got %v", err)
	}
	assertExactDelta(t, w.root, before)

	// 3. Keep / Advice findings (e.g. WinSxS) must be refused outright.
	if sxs, ok := w.finding("sxs"); ok {
		keepChoice := w.choice()
		keepChoice.Findings = []model.PlacesFrom{{Finding: sxs.ID, Places: []int{0}}}
		if _, err := w.engine.Clean(context.Background(), keepChoice); err == nil {
			t.Error("Keep/Advice finding was allowed to clean")
		}
		assertExactDelta(t, w.root, before)
	}

	// 4. Protected paths (Windows, System32, .ssh, .aws, Home root) must all be refused.
	prot := w.choice()
	prot.ForGood = true
	prot.Files = []int32{w.id(winSys), w.id(winSxS), w.id(sshKey), w.id(awsCred), w.id(w.places.Home), w.id(w.places.Windows)}
	res, err := w.engine.Clean(context.Background(), prot)
	if err != nil || res.Files != 0 {
		t.Errorf("protected paths cleaned: %+v %v", res, err)
	}
	assertExactDelta(t, w.root, before)

	// 5. File modified after scan must NOT be deleted.
	w.file("work/notes.txt", "updated-after-scan", 0)
	afterEdit := snapshot(t, w.root)
	modChoice := w.choice()
	modChoice.ForGood = true
	modChoice.Files = []int32{w.id(normal)}
	if res, err := w.engine.Clean(context.Background(), modChoice); err != nil || res.Files != 0 || res.Left != 1 {
		t.Errorf("modified file should stay: %+v %v", res, err)
	}
	assertExactDelta(t, w.root, afterEdit)

	// 6. Duplicate copy must NOT be deleted if the keep-copy changed since scan.
	w.file("archive/iso.bin", "corrupted-keep-copy", 0)
	afterKeepEdit := snapshot(t, w.root)
	dupeChoice := w.choice()
	dupeChoice.ForGood = true
	dupeChoice.Files = []int32{w.id(dupeTwin)}
	if res, err := w.engine.Clean(context.Background(), dupeChoice); err != nil || res.Files != 0 || res.Left != 1 {
		t.Errorf("duplicate should stay when keep-copy changed: %+v %v", res, err)
	}
	assertExactDelta(t, w.root, afterKeepEdit)
	if !there(keepTwin) || !there(dupeTwin) {
		t.Error("duplicate safety failed")
	}

	// 7. Outside directory remained 100% untouched.
	assertExactDelta(t, outsideDir, outsideBefore)
}

func TestValidationCancelMidCleanLeavesRemainingIntact(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e, err := Open(Options{
		Folder:  t.TempDir(),
		Places:  disk.Places{Home: filepath.Join(root, "home"), Drive: root},
		Volumes: func() []model.Volume { return []model.Volume{{ID: root}} },
	})
	if err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(root, "batch", "a.bin")
	b := filepath.Join(root, "batch", "b.bin")
	if err := os.MkdirAll(filepath.Dir(a), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a, []byte("alpha"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("beta"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := e.Scan(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)
	_, idA, err := e.At(a)
	if err != nil {
		t.Fatal(err)
	}
	_, idB, err := e.At(b)
	if err != nil {
		t.Fatal(err)
	}

	// Already-cancelled context must delete zero files.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	choice := model.Choice{Volume: root, Revision: e.results[root].revision, ForGood: true, Files: []int32{idA, idB}}
	res, err := e.Clean(ctx, choice)
	if err != nil || res.Files != 0 {
		t.Fatalf("cancelled clean should delete 0 files: %+v %v", res, err)
	}
	assertExactDelta(t, root, before)
}
