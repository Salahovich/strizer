// Package advise says of a single file or folder whether it can go, and why.
package advise

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/dupes"
	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
)

// About is what is known about it.
type About struct {
	Info scan.Info
	Path string
	Kind uint8
	// Finding is what a rule says about it or about the folder that it is in.
	Finding *model.Finding
	// Protected is true when the guard would refuse.
	Protected bool
	Downloads string
}

// Of never says that something is safe on its own. Only a rule knows that.
func Of(a About, unusedDays int, now time.Time) (model.Verdict, string) {
	if a.Finding != nil {
		return a.Finding.Verdict, a.Finding.Title + ". " + a.Finding.Effect
	}
	if a.Protected {
		return model.Keep, "Strizer never deletes this, because the system or your account needs it."
	}
	switch a.Kind {
	case kinds.Windows:
		return model.Keep, "Windows needs it."
	case kinds.Programs:
		return model.Keep, "Belongs to a program. Uninstall the program instead, if you do not need it."
	case kinds.Games:
		return model.Keep, "Belongs to a game. Uninstall the game in its launcher instead."
	case kinds.AppData:
		return model.Keep, "An app keeps its data here. Without it, the app may lose settings or files of yours."
	case kinds.Machines:
		return model.Keep, "The whole drive of a virtual machine. Deleting it deletes everything in it."
	}
	age := now.Sub(a.Info.Changed)
	old := age >= time.Duration(unusedDays)*24*time.Hour
	since := ago(age)
	switch {
	case a.Info.Flags.Has(scan.Cloud):
		return model.Keep, "Only in the cloud. It takes no space here."
	case !a.Info.IsDir() && dupes.LooksCopied(a.Info.Name):
		return model.Look, "Its name says that it is a copy. Strizer has found no file with the same content so far."
	case a.Kind == kinds.Developer && !old:
		return model.Keep, "Belongs to a project that changed " + since + "."
	case a.Kind == kinds.Developer:
		return model.Look, "Belongs to a project that last changed " + since + "."
	case a.Kind == kinds.Models:
		return model.Look, "An AI model. You can usually download it again."
	case a.Kind == kinds.Archives && old && !a.Info.IsDir():
		return model.Look, "Last changed " + since + ". If you have unpacked or installed it, you no longer need it."
	case within(a.Path, a.Downloads) && old:
		return model.Look, "In Downloads, last changed " + since + "."
	case old && a.Kind == kinds.Videos:
		return model.Look, "Last changed " + since + ". Have you seen it?"
	case old:
		return model.Look, "Last changed " + since + "."
	}
	return model.Keep, "Changed " + since + ", so it may be in use."
}

func within(path, folder string) bool {
	return folder != "" && len(path) > len(folder) && scan.SameName(path[:len(folder)], folder) && path[len(folder)] == filepath.Separator
}

func ago(age time.Duration) string {
	n := int(age.Hours() / 24)
	many := func(n int, word string) string {
		if n == 1 {
			return "a " + word + " ago"
		}
		return fmt.Sprintf("%d %ss ago", n, word)
	}
	switch {
	case n < 1:
		return "today"
	case n < 60:
		return many(n, "day")
	case n < 730:
		return many(n/30, "month")
	}
	return many(n/365, "year")
}

// Reasonable shortens the words of an agent, so that they fit and cannot pretend to be a part of Strizer.
func Reasonable(text string, most int) string {
	text = strings.Join(strings.Fields(text), " ")
	if letters := []rune(text); len(letters) > most {
		text = strings.TrimSpace(string(letters[:most-1])) + "…"
	}
	return text
}

// Brief keeps whole sentences, as many as fit into so many words. Nobody reads more than that in a
// list. The first one always stays, unless it never ends.
func Brief(text string, words int) string {
	short := ""
	for _, one := range sentences(text) {
		longer := strings.TrimSpace(short + " " + one)
		if short != "" && len(strings.Fields(longer)) > words {
			break
		}
		short = longer
	}
	return Reasonable(short, 12*words)
}

// Last is the last sentence. Agents end with what matters, after they have counted what they did.
func Last(text string) string {
	all := sentences(text)
	if len(all) == 0 {
		return ""
	}
	return Reasonable(all[len(all)-1], 240)
}

func sentences(text string) []string {
	text = Reasonable(text, 4000)
	list, from := []string{}, 0
	for i, letter := range text {
		if strings.ContainsRune(".!?", letter) && (i+1 == len(text) || text[i+1] == ' ') {
			list, from = append(list, strings.TrimSpace(text[from:i+1])), i+1
		}
	}
	if rest := strings.TrimSpace(text[from:]); rest != "" {
		list = append(list, rest)
	}
	return list
}
