package update

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Salahovich/strizer/internal/model"
)

const (
	initialDelay  = 30 * time.Second
	checkInterval = 12 * time.Hour
	progressStep  = 250 * time.Millisecond
	maxFeedBytes  = 1 << 20
	maxSetupBytes = 256 << 20
)

// Options configures an Updater instance.
type Options struct {
	Current    string
	Program    string
	CacheDir   string
	FeedURL    string
	PublicKey  ed25519.PublicKey
	Client     *http.Client
	AutoUpdate func() bool
	OnChange   func(model.UpdateStatus)
	OnReady    func(version string)
	Launch     func(path string, args ...string) error
}

// Updater checks a signed release feed, downloads and verifies updates, and launches the installer.
type Updater struct {
	opts Options

	mu      sync.Mutex
	status  model.UpdateStatus
	file    string
	sha256  string
	applied bool
}

// New creates an Updater. Possible is true only when uninstall.exe sits beside Program.
func New(opts Options) *Updater {
	if opts.FeedURL == "" {
		opts.FeedURL = FeedURL
	}
	if opts.PublicKey == nil {
		opts.PublicKey = PublicKey()
	}
	if opts.Client == nil {
		opts.Client = &http.Client{Timeout: 5 * time.Minute}
	}
	if opts.Launch == nil {
		opts.Launch = launchInstaller
	}
	possible := false
	if opts.Program != "" {
		if _, err := os.Stat(filepath.Join(filepath.Dir(opts.Program), "uninstall.exe")); err == nil {
			possible = true
		}
	}
	return &Updater{
		opts: opts,
		status: model.UpdateStatus{
			Current:  opts.Current,
			Possible: possible,
			Notes:    []string{},
		},
	}
}

// Status returns a snapshot of the current update state.
func (u *Updater) Status() model.UpdateStatus {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := u.status
	out.Notes = append([]string{}, u.status.Notes...)
	return out
}

// Watch runs automatic background checks 30s after launch and every 12 hours while AutoUpdate is on.
func (u *Updater) Watch(ctx context.Context) {
	if !u.Status().Possible {
		return
	}
	timer := time.NewTimer(initialDelay)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if u.opts.AutoUpdate == nil || u.opts.AutoUpdate() {
				u.check(ctx, true)
			}
			timer.Reset(checkInterval)
		}
	}
}

// Check runs a manual check (reporting errors to the user) and downloads any newer version.
func (u *Updater) Check(ctx context.Context) model.UpdateStatus {
	return u.check(ctx, false)
}

func (u *Updater) check(ctx context.Context, silent bool) model.UpdateStatus {
	u.mu.Lock()
	if !u.status.Possible || u.status.Looking || u.status.Ready {
		out := u.copyLocked()
		u.mu.Unlock()
		return out
	}
	u.status.Looking = true
	if !silent {
		u.status.Problem = ""
	}
	u.emitLocked()
	u.mu.Unlock()

	feed, err := u.fetchFeed(ctx)
	if err != nil {
		return u.finishError(err, silent)
	}
	now := time.Now().UnixMilli()
	if CompareSemver(feed.Version, u.opts.Current) <= 0 {
		u.mu.Lock()
		u.status.Looking = false
		u.status.Checked = now
		u.status.Problem = ""
		out := u.copyLocked()
		u.emitLocked()
		u.mu.Unlock()
		return out
	}

	u.mu.Lock()
	u.status.Checked = now
	u.status.Version = feed.Version
	u.status.Notes = append([]string{}, feed.Notes...)
	u.status.Size = feed.Size
	u.status.Received = 0
	u.status.Problem = ""
	u.emitLocked()
	u.mu.Unlock()

	path, err := u.download(ctx, feed)
	if err != nil {
		return u.finishError(err, silent)
	}

	u.mu.Lock()
	u.status.Looking = false
	u.status.Received = feed.Size
	u.status.Ready = true
	u.status.Problem = ""
	u.file = path
	u.sha256 = strings.ToLower(feed.SHA256)
	out := u.copyLocked()
	u.emitLocked()
	u.mu.Unlock()

	if u.opts.OnReady != nil {
		u.opts.OnReady(feed.Version)
	}
	return out
}

func (u *Updater) finishError(err error, silent bool) model.UpdateStatus {
	u.mu.Lock()
	u.status.Looking = false
	u.status.Received = 0
	if !silent {
		u.status.Problem = err.Error()
	}
	out := u.copyLocked()
	u.emitLocked()
	u.mu.Unlock()
	return out
}

func (u *Updater) fetchFeed(ctx context.Context) (Feed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.opts.FeedURL, nil)
	if err != nil {
		return Feed{}, err
	}
	req.Header.Set("User-Agent", "Strizer/"+u.opts.Current)
	resp, err := u.opts.Client.Do(req)
	if err != nil {
		return Feed{}, errors.New("Could not reach the update server. Check your internet connection.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Feed{}, fmt.Errorf("Update server returned status %d.", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxFeedBytes))
	if err != nil {
		return Feed{}, errors.New("Could not read the update feed.")
	}
	return VerifyFeed(raw, u.opts.PublicKey)
}

// Apply re-verifies the downloaded installer's SHA-256 and spawns it silently.
// Pass reopen=true for "Restart now" (/S /OPEN), or reopen=false on clean app quit (/S).
func (u *Updater) Apply(reopen bool) error {
	u.mu.Lock()
	if !u.status.Ready || u.file == "" || u.sha256 == "" || u.applied {
		u.mu.Unlock()
		return errors.New("No verified update is ready to install.")
	}
	file, sum := u.file, u.sha256
	u.mu.Unlock()

	if err := verifyFileSHA256(file, sum); err != nil {
		return errors.New("Update file verification failed before install.")
	}
	args := []string{"/S"}
	if reopen {
		args = append(args, "/OPEN")
	}
	if err := u.opts.Launch(file, args...); err != nil {
		return err
	}
	u.mu.Lock()
	u.applied = true
	u.mu.Unlock()
	return nil
}

// ApplyOnQuit installs a ready update silently (/S) when AutoUpdate is enabled and Apply was not already run.
func (u *Updater) ApplyOnQuit() {
	if u.opts.AutoUpdate != nil && !u.opts.AutoUpdate() {
		return
	}
	_ = u.Apply(false)
}

func (u *Updater) copyLocked() model.UpdateStatus {
	out := u.status
	out.Notes = append([]string{}, u.status.Notes...)
	return out
}

func (u *Updater) emitLocked() {
	if u.opts.OnChange == nil {
		return
	}
	snap := u.copyLocked()
	go u.opts.OnChange(snap)
}
