package rules

import "github.com/Salahovich/strizer/internal/model"

func linux() []Rule {
	return []Rule{
		{
			id: "temp", title: "Temporary files", group: "System", verdict: model.Safe, how: model.Delete, days: 2, inside: true,
			paths: []string{"{root}/tmp", "{root}/var/tmp"},
			what:  "Files that programs wanted for a moment. Only those that are older than two days.", effect: "Nothing changes.",
		},
		{
			id: "packages", title: "Downloaded packages", group: "System", verdict: model.Safe, how: model.Delete, inside: true, admin: true,
			paths: []string{"{root}/var/cache/apt/archives", "{root}/var/cache/pacman/pkg", "{root}/var/cache/dnf"},
			what:  "Installers of programs that are installed already.", effect: "The system downloads one again when it needs it.",
		},
		{
			id: "thumbnails", title: "Small pictures of files", group: "System", verdict: model.Safe, how: model.Delete, inside: true,
			paths: []string{"{local}/thumbnails"},
			what:  "The previews that the file manager shows.", effect: "They are drawn again when you open a folder.",
		},
		{
			id: "dumps", title: "Reports of crashes", group: "System", verdict: model.Safe, how: model.Delete, inside: true, admin: true,
			paths: []string{"{root}/var/lib/systemd/coredump", "{root}/var/crash"},
			what:  "What programs had in memory when they crashed.", effect: "Nothing changes, unless somebody wanted to study a crash.",
		},
		{
			id: "browsers", title: "Browser caches", group: "Browsers", verdict: model.Safe, how: model.Delete,
			find:  browsers("{local}/google-chrome", "{local}/chromium", "{local}/BraveSoftware/Brave-Browser", "{local}/microsoft-edge", "{local}/vivaldi"),
			paths: []string{"{local}/mozilla/firefox/*/cache2"},
			what:  "Copies of pages and pictures.", effect: "Pages load a little slower the first time. You stay signed in.",
		},
		{
			id: "journal", title: "Logs of the system", group: "System", verdict: model.Keep, how: model.Advice,
			paths: []string{"{root}/var/log/journal"}, command: "sudo journalctl --vacuum-size=200M",
			what: "What the system has written down since it was installed.", effect: "The command keeps the newest 200 MB.",
		},
		{
			id: "docker", title: "Docker", group: "Virtual machines", verdict: model.Keep, how: model.Advice,
			paths: []string{"{root}/var/lib/docker"}, command: "docker system prune",
			what: "Images, containers and volumes, which can have databases in them.", effect: "The command removes what no container uses.",
		},
	}
}
