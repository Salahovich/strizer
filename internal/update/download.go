package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func (u *Updater) download(ctx context.Context, feed Feed) (string, error) {
	dir := filepath.Join(u.opts.CacheDir, "update")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, fmt.Sprintf("Strizer-%s-setup.exe", feed.Version))
	if verifyFileSHA256(dest, feed.SHA256) == nil {
		return dest, nil
	}
	tmp := dest + ".part"
	defer os.Remove(tmp)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feed.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Strizer/"+u.opts.Current)
	resp, err := u.opts.Client.Do(req)
	if err != nil {
		return "", errors.New("Could not download the update.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Update download returned status %d.", resp.StatusCode)
	}
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	buf := make([]byte, 32<<10)
	var got int64
	lastEmit := time.Now()
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if got+int64(n) > maxSetupBytes {
				f.Close()
				return "", errors.New("Update file is larger than allowed.")
			}
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return "", err
			}
			hasher.Write(buf[:n])
			got += int64(n)
			if time.Since(lastEmit) >= progressStep {
				lastEmit = time.Now()
				u.mu.Lock()
				u.status.Received = got
				u.emitLocked()
				u.mu.Unlock()
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			f.Close()
			return "", errors.New("Download was interrupted.")
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if !strings.EqualFold(hex.EncodeToString(hasher.Sum(nil)), feed.SHA256) {
		return "", errors.New("Downloaded update failed SHA-256 verification.")
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	return dest, nil
}

func verifyFileSHA256(path, expected string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expected) {
		return errors.New("sha256 mismatch")
	}
	return nil
}

func launchInstaller(path string, args ...string) error {
	return exec.Command(path, args...).Start()
}
