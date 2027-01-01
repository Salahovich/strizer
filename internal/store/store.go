// Package store keeps the settings, the history and the sizes of earlier scans as small files.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Salahovich/strizer/internal/model"
)

const (
	mostPast  = 500
	mostSizes = 30
)

// Store is a folder.
type Store struct {
	folder string
	mu     sync.Mutex
}

// Open makes the folder when it is not there.
func Open(folder string) (*Store, error) {
	return &Store{folder: folder}, os.MkdirAll(filepath.Join(folder, "sizes"), 0o700)
}

// Standard are the settings of the first start.
func Standard() model.Settings {
	return model.Settings{
		Theme: "system", Palette: "strizer", Language: "system", UnusedDays: 60, TwinSize: 1 << 20, Agents: true,
		Monitor: true, WatchMinutes: 60, AlertFullPercent: 90, AlertCleanGB: 10, NotifyDesktop: true, AutoUpdate: true,
	}
}

// Settings that are missing in the file have their usual value.
func (s *Store) Settings() model.Settings {
	settings := Standard()
	_ = s.read("settings.json", &settings)
	return settings
}

// SaveSettings replaces them all.
func (s *Store) SaveSettings(settings model.Settings) error {
	return s.write("settings.json", settings)
}

// Past returns what was deleted, the newest first.
func (s *Store) Past() []model.Past {
	past := []model.Past{}
	_ = s.read("history.json", &past)
	return past
}

// AddPast puts something at the top of the history.
func (s *Store) AddPast(more []model.Past) error {
	past := append(slices.Clone(more), s.Past()...)
	return s.write("history.json", past[:min(len(past), mostPast)])
}

// ForgetPast empties the history.
func (s *Store) ForgetPast() error { return s.write("history.json", []model.Past{}) }

// Opinions are what agents have said about a drive, and the person has not decided about.
func (s *Store) Opinions(volume string) []model.Kept {
	all := map[string][]model.Kept{}
	_ = s.read("opinions.json", &all)
	return all[volume]
}

// SaveOpinions replaces those of a drive.
func (s *Store) SaveOpinions(volume string, list []model.Kept) error {
	all := map[string][]model.Kept{}
	_ = s.read("opinions.json", &all)
	all[volume] = list
	return s.write("opinions.json", all)
}

// Reviews are the last ones, one for each drive.
func (s *Store) Reviews() map[string]model.Review {
	all := map[string]model.Review{}
	_ = s.read("reviews.json", &all)
	return all
}

// SaveReview replaces the last one of a drive.
func (s *Store) SaveReview(review model.Review) error {
	all := s.Reviews()
	all[review.Drive] = review
	return s.write("reviews.json", all)
}

// Sizes are the big folders and drive totals at one time.
type Sizes struct {
	At      int64            `json:"at"`
	Total   int64            `json:"total,omitempty"`
	Used    int64            `json:"used,omitempty"`
	Free    int64            `json:"free,omitempty"`
	Folders map[string]int64 `json:"folders"`
}

func (s *Store) sizes(volume string) (prefix string, names []string) {
	prefix = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`:\/. `, r) {
			return '_'
		}
		return r
	}, volume) + "-"
	list, _ := os.ReadDir(filepath.Join(s.folder, "sizes"))
	for _, item := range list {
		if strings.HasPrefix(item.Name(), prefix) {
			names = append(names, item.Name())
		}
	}
	slices.Sort(names)
	return prefix, names
}

// AddSizes keeps one a day.
func (s *Store) AddSizes(volume string, sizes Sizes) error {
	prefix, names := s.sizes(volume)
	name := prefix + time.UnixMilli(sizes.At).Format("2006-01-02") + ".json"
	if !slices.Contains(names, name) {
		names = append(names, name)
	}
	for len(names) > mostSizes {
		_ = os.Remove(filepath.Join(s.folder, "sizes", names[0]))
		names = names[1:]
	}
	return s.write(filepath.Join("sizes", name), sizes)
}

// SizesBefore returns those from about a week before, or the oldest ones after that.
func (s *Store) SizesBefore(volume string, now time.Time) (sizes Sizes, ok bool) {
	prefix, names := s.sizes(volume)
	today, week := prefix+now.Format("2006-01-02")+".json", prefix+now.AddDate(0, 0, -7).Format("2006-01-02")+".json"
	best := ""
	for _, name := range names {
		if name < today && (best == "" || name <= week) {
			best = name
		}
	}
	return sizes, best != "" && s.read(filepath.Join("sizes", best), &sizes) == nil
}

// AllSizes returns every kept daily snapshot for a drive in chronological order.
func (s *Store) AllSizes(volume string) []Sizes {
	_, names := s.sizes(volume)
	list := make([]Sizes, 0, len(names))
	for _, name := range names {
		var one Sizes
		if s.read(filepath.Join("sizes", name), &one) == nil && one.At > 0 {
			list = append(list, one)
		}
	}
	return list
}

func (s *Store) read(name string, into any) error {
	text, err := os.ReadFile(filepath.Join(s.folder, name))
	if err != nil {
		return err
	}
	return json.Unmarshal(text, into)
}

// write never leaves half a file behind.
func (s *Store) write(name string, what any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	text, err := json.MarshalIndent(what, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(s.folder, name)
	draft := path + ".new"
	if err := os.WriteFile(draft, text, 0o600); err != nil {
		return err
	}
	return os.Rename(draft, path)
}
