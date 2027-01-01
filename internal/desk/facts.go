package desk

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/engine"
	"github.com/Salahovich/strizer/internal/model"
)

// The answers are short lines of text, because an agent reads every letter of them.

type page struct{ strings.Builder }

func (p *page) line(text string, values ...any) { fmt.Fprintf(p, text+"\n", values...) }

func size(bytes int64) string {
	switch {
	case bytes >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(bytes)/(1<<30))
	case bytes >= 1<<20:
		return fmt.Sprintf("%.0f MB", float64(bytes)/(1<<20))
	}
	return fmt.Sprintf("%d KB", bytes>>10)
}

func date(at int64) string {
	if at == 0 {
		return "no date"
	}
	return time.UnixMilli(at).Format("2006-01-02")
}

func limited(limit int) int {
	if limit <= 0 {
		return usual
	}
	return min(limit, most)
}

func (d *Desk) overview() string {
	p := &page{}
	p.line("Today is %s.", time.Now().Format("2006-01-02"))
	for _, v := range d.drives.State().Volumes {
		p.line("\nDrive %s %s: %s, %s free", v.ID, v.Name, size(v.Total), size(v.Free))
		about, err := d.drives.Overview(v.ID)
		if err != nil {
			p.line("Not scanned yet. Call scan_drive before you ask about it.")
			continue
		}
		p.line("Scanned %s. Strizer has found %s that is safe to delete, and %s for the user to decide.", time.UnixMilli(v.ScannedAt).Format("2006-01-02 15:04"), size(v.Safe), size(v.Look))
		if about.Hidden > 1<<30 {
			p.line("%s cannot be seen, such as restore points and folders of the system.", size(about.Hidden))
		}
		contents := []string{}
		for _, usage := range about.Usage {
			contents = append(contents, usage.Kind+" "+size(usage.Size))
		}
		p.line("Contents: %s", strings.Join(contents, ", "))
		for _, more := range about.Grown {
			p.line("Grown by %s since %s: %s", size(more.By), date(about.Since), more.Path)
		}
	}
	return p.String()
}

func (d *Desk) findings(in agent.OfDrive) (string, error) {
	found, err := d.drives.Findings(in.Drive)
	if err != nil {
		return "", notScanned(err)
	}
	const mostPlaces = 3
	p := &page{}
	p.line("Already covered by Strizer rules — NEVER recommend these or their parent folders:")
	limit := min(len(found), min(limited(in.Limit), 20))
	for _, f := range found[:limit] {
		p.line("%s | %s | %s", size(f.Size), f.Verdict, f.Title)
		for _, place := range f.Places[:min(len(f.Places), mostPlaces)] {
			p.line("  %s | %s", size(place.Size), place.Path)
		}
		if more := len(f.Places) - mostPlaces; more > 0 {
			p.line("  +%d more", more)
		}
	}
	return p.String(), nil
}

func (d *Desk) leads(in agent.OfDrive) (string, error) {
	found, err := d.drives.Leads(in.Drive)
	if err != nil {
		return "", notScanned(err)
	}
	p, kind := &page{}, ""
	p.line("Hints from names and dates only. Many are harmless, so check each one before you recommend it.")
	for _, lead := range found[:min(len(found), 20)] {
		if lead.Kind != kind {
			kind = lead.Kind
			p.line("\n%s: %s", strings.ToUpper(kind), lead.Why)
		}
		files, err := d.drives.Describe(in.Drive, lead.IDs)
		if err != nil {
			return "", err
		}
		if len(files) > 1 {
			p.line("- %s together", size(lead.Size))
		}
		for _, file := range files {
			p.line("  %s", described(file, file.Path))
		}
	}
	if len(found) == 0 {
		p.line("There are none.")
	}
	return p.String(), nil
}

func (d *Desk) programs(in agent.OfPrograms) string {
	text := strings.ToLower(strings.TrimSpace(in.Text))
	names := []string{}
	seen := map[string]bool{}
	for _, one := range d.drives.Programs() {
		if text != "" && !strings.Contains(strings.ToLower(one.Name+" "+one.Publisher), text) {
			continue
		}
		label := strings.TrimSpace(one.Name)
		if text != "" && one.Version != "" {
			label = strings.TrimSpace(one.Name + " " + one.Version)
		}
		if label == "" || seen[strings.ToLower(label)] {
			continue
		}
		seen[strings.ToLower(label)] = true
		names = append(names, label)
	}
	if len(names) == 0 {
		return "No installed program fits."
	}
	if text == "" {
		return strings.Join(names, ", ")
	}
	return strings.Join(names, "\n")
}

// described is one line about a file or folder.
func described(f model.File, name string) string {
	what := "file"
	if f.Folder {
		what = fmt.Sprintf("folder, %d files", f.Files)
	}
	line := fmt.Sprintf("%s | %s | %s, %s | %s", size(f.Size), name, what, f.Kind, date(f.Changed))
	switch {
	case f.Go == f.Size && f.Go > 0:
		line += " | already in the findings"
	case f.Go > 0:
		line += " | " + size(f.Go) + " of it already in the findings"
	case f.Fixed:
		line += " | cannot be recommended"
	}
	return line
}

func (d *Desk) folder(request agent.Request, in agent.OfFolder) (string, error) {
	volume, id, err := d.drives.At(in.Path)
	if err != nil {
		return "", errors.New("No scan has this folder. Check the path, or call scan_drive for its drive.")
	}
	p, opened := &page{}, []int32{}
	var show func(id int32, indent string, depth, limit int) error
	show = func(id int32, indent string, depth, limit int) error {
		folder, err := d.drives.Folder(volume, id)
		if err != nil {
			return err
		}
		if indent == "" {
			p.line("%s", described(folder.Self, folder.Self.Path))
			indent = "  "
		}
		opened = append(opened, id)
		var rest int64
		for i, file := range folder.List {
			if i >= limit || len(indent) > 2 && file.Size < 50<<20 {
				rest += file.Size
				continue
			}
			p.line("%s%s", indent, described(file, file.Name))
			if file.Folder && depth > 1 && file.Size >= 100<<20 && file.Go < file.Size && i < 10 {
				if err := show(file.ID, indent+"  ", depth-1, 6); err != nil {
					return err
				}
			}
		}
		if rest += folder.Rest; rest > 0 {
			p.line("%s%s in smaller things", indent, size(rest))
		}
		return nil
	}
	limit := min(limited(in.Limit), 20)
	if err := show(id, "", min(max(in.Depth, 1), 3), limit); err != nil {
		return "", err
	}
	covered, left := d.open(request, volume, opened)
	p.line("\nCovered %.0f%% of %s.", covered*100, volume)
	if len(left) > 0 && covered < 0.78 {
		p.line("Biggest unopened:")
		for _, file := range left[:min(len(left), 4)] {
			p.line("  %s", described(file, file.Path))
		}
	}
	return p.String(), nil
}

func (d *Desk) files(in agent.OfFiles) (string, error) {
	filter := model.Filter{Kind: in.Kind, Days: in.Days, Text: in.Text, Least: cmp.Or(max(in.MinMB, 0), 50) << 20, Limit: limited(in.Limit)}
	if in.Folder != "" {
		volume, id, err := d.drives.At(in.Folder)
		if err != nil || volume != in.Drive {
			return "", errors.New("This drive has no such folder: " + in.Folder)
		}
		filter.Under = id
	}
	list, err := d.drives.Large(in.Drive, filter)
	if err != nil {
		return "", notScanned(err)
	}
	p := &page{}
	for _, file := range list {
		p.line("%s", described(file, file.Path))
	}
	return cmp.Or(p.String(), "No file fits."), nil
}

func (d *Desk) closer(in agent.OfPaths) (string, error) {
	p := &page{}
	for _, path := range in.Paths {
		c, err := d.drives.LookClosely(path)
		if err != nil {
			p.line("%s: the scan has no such file or folder\n", path)
			continue
		}
		p.line("%s", described(c.File, c.Path))
		if c.Finding != "" {
			p.line("  In the findings as: %s", c.Finding)
		}
		if c.Is != "" {
			p.line("  It is %s.", c.Is)
		}
		if c.In != "" {
			p.line("  It is in %s.", c.In)
		}
		if c.Program {
			p.line("  A program with a name like this is installed.")
		}
		if c.Folder {
			endings := []string{}
			for _, one := range c.Endings {
				endings = append(endings, fmt.Sprintf("%s %s (%d)", one.Name, size(one.Size), one.Files))
			}
			p.line("  Contents: %s", strings.Join(endings, ", "))
			p.line("  Last changed within a month: %s, half a year: %s, two years: %s, before: %s", size(c.Ages[0]), size(c.Ages[1]), size(c.Ages[2]), size(c.Ages[3]))
			for _, file := range c.Biggest {
				p.line("  Biggest: %s", described(file, file.Path))
			}
		}
		for _, file := range c.Beside {
			p.line("  Next to it: %s", described(file, file.Path))
		}
		p.line("")
	}
	return p.String(), nil
}

// duplicates compares the files first. That goes on when the agent does not wait for it.
func (d *Desk) duplicates(ctx context.Context, in agent.OfDrive) (string, error) {
	list, err := d.drives.Twins(in.Drive)
	if err != nil {
		return "", notScanned(err)
	}
	if !list.Compared {
		if err := d.compare(ctx, in.Drive); err != nil {
			return "", err
		}
		if list, err = d.drives.Twins(in.Drive); err != nil {
			return "", err
		}
	}
	p := &page{}
	p.line("Files with exactly the same content take %s more than they need. Strizer already lists the extra copies among its findings, so only recommend what needs an explanation.", size(list.Extra))
	for _, twins := range list.Groups[:min(len(list.Groups), limited(in.Limit))] {
		p.line("\n%s each", size(twins.Size))
		for _, file := range twins.Files {
			word := "copy"
			if file.Keep {
				word = "best one to keep"
			}
			p.line("  %s: %s | %s", word, file.Path, date(file.Changed))
		}
	}
	return p.String(), nil
}

func (d *Desk) compare(ctx context.Context, volume string) error {
	d.mu.Lock()
	end := d.comparing[volume]
	if end == nil {
		end = make(chan error, 1)
		d.comparing[volume] = end
		go func() {
			err := d.drives.Compare(context.Background(), volume)
			d.mu.Lock()
			delete(d.comparing, volume)
			d.mu.Unlock()
			end <- err
			close(end)
		}()
	}
	d.mu.Unlock()
	select {
	case err := <-end:
		return err
	case <-ctx.Done():
		return errors.New("Strizer is still comparing the files. Call list_duplicates again in a minute, and do something else until then.")
	}
}

func notScanned(err error) error {
	if errors.Is(err, engine.ErrNotScanned) {
		return errors.New("This drive was not scanned yet. Call scan_drive first.")
	}
	return err
}
