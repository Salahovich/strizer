// Package kinds says what a file is, from where it is and what it is called.
package kinds

import (
	"path/filepath"
	"strings"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/scan"
)

// The kinds, in the order of the picture of the drive.
const (
	Other uint8 = iota
	Windows
	Programs
	Games
	AppData
	Developer
	Machines
	Models
	Videos
	Pictures
	Music
	Documents
	Archives
	Bin
	count
)

// All kinds, in the order in which they are shown.
var All = []uint8{Windows, Programs, Games, AppData, Developer, Machines, Models, Videos, Pictures, Music, Documents, Archives, Other, Bin}

var names = [count][2]string{
	Other:     {"other", "Other files"},
	Windows:   {"system", "System"},
	Programs:  {"programs", "Programs"},
	Games:     {"games", "Games"},
	AppData:   {"appdata", "App data"},
	Developer: {"developer", "Developer files"},
	Machines:  {"machines", "Virtual machines"},
	Models:    {"models", "AI models"},
	Videos:    {"videos", "Videos"},
	Pictures:  {"pictures", "Pictures"},
	Music:     {"music", "Music"},
	Documents: {"documents", "Documents"},
	Archives:  {"archives", "Archives and installers"},
	Bin:       {"bin", "Recycle bin"},
}

// Key is the name of a kind for programs, and Name the one for people.
func Key(kind uint8) string  { return names[kind][0] }
func Name(kind uint8) string { return names[kind][1] }

var endings = map[string]uint8{}

func init() {
	for kind, list := range map[uint8]string{
		Videos:    "mp4 mkv avi mov wmv webm m4v flv mpg mpeg ts m2ts vob 3gp",
		Pictures:  "jpg jpeg png gif webp bmp tif tiff heic raw cr2 cr3 nef arw dng psd psb ai svg xcf blend",
		Music:     "mp3 flac wav m4a aac ogg opus wma aiff mid",
		Documents: "pdf doc docx xls xlsx ppt pptx txt md epub mobi odt ods odp csv rtf pst ost one",
		Archives:  "zip 7z rar tar gz xz bz2 zst tgz iso msi msix msixbundle appx cab deb rpm dmg apk xapk appimage",
		Machines:  "vhd vhdx avhdx vmdk vdi qcow2 vmem vmsn",
		Models:    "gguf ggml safetensors ckpt pt pth onnx",
		Programs:  "exe dll sys pak ocx lib so",
	} {
		for _, ending := range strings.Fields(list) {
			endings[ending] = kind
		}
	}
}

// folders have a kind because of their name, wherever they are.
var folders = map[string]uint8{
	"$recycle.bin": Bin, "steamapps": Games, "epic games": Games, "gog games": Games, "riot games": Games, "xboxgames": Games,
	"node_modules": Developer, ".git": Developer, ".m2": Developer, ".gradle": Developer, ".nuget": Developer,
	".cargo": Developer, ".rustup": Developer, ".vscode": Developer, ".android": Developer, ".jdks": Developer,
	".bun": Developer, ".pyenv": Developer, ".venv": Developer, ".docker": Developer,
	"ms-playwright": Developer, "npm-cache": Developer, "go-build": Developer, "pnpm": Developer, "pnpm-store": Developer,
}

// Sort says for everything in a tree which kind it is.
func Sort(tree *scan.Tree, p disk.Places) []uint8 {
	at := map[scan.ID]uint8{}
	place := func(kind uint8, paths ...string) {
		for _, path := range paths {
			if path == "" {
				continue
			}
			if id, ok := tree.Find(path); ok && id != 0 {
				at[id] = kind
			}
		}
	}
	place(Windows, p.Windows, "/usr", "/lib", "/lib64", "/boot", "/etc", "/var")
	place(Programs, append([]string{"/opt", "/snap", filepath.Join(p.Local, "Programs")}, p.Programs...)...)
	place(AppData, p.Local, p.Roaming, p.ProgramData, filepath.Join(p.Home, "AppData"), filepath.Join(p.Home, ".local"))
	place(Developer, filepath.Join(p.Home, "go"), filepath.Join(p.Local, "Android"), filepath.Join(p.Local, "uv"),
		filepath.Join(p.Local, "pip"), filepath.Join(p.Local, "Yarn"), filepath.Join(p.Local, "JetBrains"))
	for _, name := range []string{"pagefile.sys", "swapfile.sys", "hiberfil.sys", "Recovery"} {
		place(Windows, filepath.Join(tree.Root, name))
	}
	// A folder with a repository in it is a project.
	for _, id := range tree.Named(map[string]bool{".git": true}) {
		if parent := tree.Parent(id); parent > 0 {
			if _, known := at[parent]; !known {
				at[parent] = Developer
			}
		}
	}
	return tree.Sort(func(id scan.ID, name []byte, flags scan.Flags, above uint8) uint8 {
		if kind, ok := at[id]; ok {
			return kind
		}
		if flags.Has(scan.Dir) {
			if above != Windows && above != Bin && len(name) <= 13 {
				if kind, ok := folders[string(lower(name))]; ok {
					return kind
				}
			}
			return above
		}
		kind := ofFile(name)
		if above == Other || (above != Bin && (kind == Machines || kind == Models && above != Programs)) {
			return kind
		}
		return above
	})
}

func ofFile(name []byte) uint8 {
	for i := len(name) - 1; i > 0 && len(name)-i <= 11; i-- {
		if name[i] == '.' {
			return endings[string(lower(name[i+1:]))]
		}
	}
	return Other
}

// OfName is the kind of a file, only from its name.
func OfName(name string) uint8 { return ofFile([]byte(name)) }

func lower(name []byte) []byte {
	small := make([]byte, len(name))
	for i, c := range name {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		small[i] = c
	}
	return small
}
