package rules

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
)

// Spot is something in a folder that only an administrator can change.
type Spot struct {
	// Base is a folder of the system, and Path is in it.
	Base, Path string
}

// OfAdmin finds what some rules take that need an administrator. It looks at the drive itself and not
// at a scan, because it runs with more rights: nobody can tell it a path, only the names of rules.
func OfAdmin(places disk.Places, ids []string, now time.Time) []Spot {
	spots := []Spot{}
	for _, rule := range all() {
		if !rule.admin || !slices.Contains(ids, rule.id) {
			continue
		}
		for _, path := range rule.paths {
			name, rest, _ := strings.Cut(strings.TrimPrefix(path, "{"), "}")
			base := map[string]string{"windows": places.Windows, "data": places.ProgramData}[name]
			if base == "" {
				continue
			}
			parts := strings.Split(strings.Trim(rest, "/"), "/")
			if rule.inside {
				parts = append(parts, "*")
			}
			for _, found := range onDrive(base, parts) {
				if rule.days == 0 || now.Sub(newest(filepath.Join(base, found))) >= time.Duration(rule.days)*day {
					spots = append(spots, Spot{Base: base, Path: found})
				}
			}
		}
	}
	return spots
}

// onDrive is like glob, without a scan. What it returns begins at the base.
func onDrive(base string, parts []string) []string {
	at := []string{""}
	for _, part := range parts {
		var next []string
		for _, folder := range at {
			list, _ := os.ReadDir(filepath.Join(base, folder))
			for _, entry := range list {
				if strings.EqualFold(entry.Name(), part) || strings.Contains(part, "*") && matches(part, entry.Name()) {
					next = append(next, filepath.Join(folder, entry.Name()))
				}
			}
		}
		at = next
	}
	return at
}

// newest is when something in it has last changed. What cannot be read counts as new, so it stays.
func newest(path string) time.Time {
	var last time.Time
	err := filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err == nil && !entry.IsDir() && info.ModTime().After(last) {
			last = info.ModTime()
		}
		return err
	})
	if err != nil {
		return time.Now()
	}
	return last
}
