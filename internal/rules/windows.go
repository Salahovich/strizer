package rules

import (
	"time"

	"github.com/Salahovich/strizer/internal/model"
)

func windows() []Rule {
	const months = 30 * 24 * time.Hour
	return []Rule{
		{
			id: "scratch", title: "Scratch files of Claude Code", group: "Developer tools", verdict: model.Look, how: model.Delete, days: 3,
			paths:  []string{"{local}/Temp/claude/*/*"},
			what:   "What earlier sessions have put aside: test builds, pictures, copies. Only sessions that are older than three days.",
			effect: "The sessions stay, and you can still continue them. Files that a session has only saved there are gone.",
		},
		{
			id: "temp", title: "Temporary files", group: "Windows", verdict: model.Safe, how: model.Delete, inside: true, days: 2,
			paths: []string{"{local}/Temp", "{windows}/Temp"},
			what:  "Files that programs wanted for a moment and forgot. Only those that are older than two days.", effect: "Nothing changes.",
		},
		{
			id: "update", title: "Windows Update downloads", group: "Windows", verdict: model.Safe, how: model.Delete, inside: true, admin: true, days: 7,
			paths: []string{"{windows}/SoftwareDistribution/Download"},
			what:  "Updates that Windows has downloaded and mostly installed.", effect: "Windows downloads an update again if it still needs it.",
		},
		{
			id: "delivery", title: "Updates for other computers", group: "Windows", verdict: model.Safe, how: model.Delete, inside: true, admin: true,
			paths: []string{"{windows}/ServiceProfiles/NetworkService/AppData/Local/Microsoft/Windows/DeliveryOptimization/Cache"},
			what:  "Copies of updates that Windows keeps to share with other computers.", effect: "Nothing changes for this computer.",
		},
		{
			id: "dumps", title: "Reports of crashes", group: "Windows", verdict: model.Safe, how: model.Delete, inside: true,
			paths: []string{"{local}/CrashDumps", "{local}/Microsoft/Windows/WER/ReportQueue", "{local}/Microsoft/Windows/WER/ReportArchive"},
			what:  "What programs had in memory when they crashed.", effect: "Nothing changes, unless somebody wanted to study a crash.",
		},
		{
			id: "windumps", title: "Reports of Windows crashes", group: "Windows", verdict: model.Safe, how: model.Delete, admin: true,
			paths: []string{"{windows}/MEMORY.DMP", "{windows}/Minidump/*", "{windows}/LiveKernelReports/*", "{data}/Microsoft/Windows/WER/ReportQueue/*", "{data}/Microsoft/Windows/WER/ReportArchive/*"},
			what:  "The memory of Windows at the moment of a crash.", effect: "Nothing changes, unless somebody wanted to study a crash.",
		},
		{
			id: "thumbnails", title: "Small pictures of files", group: "Windows", verdict: model.Safe, how: model.Delete,
			paths: []string{"{local}/Microsoft/Windows/Explorer/thumbcache_*"},
			what:  "The previews that folders show.", effect: "Windows draws them again when you open a folder.",
		},
		{
			id: "shaders", title: "Shaders of the graphics card", group: "Windows", verdict: model.Safe, how: model.Delete, inside: true,
			paths: []string{"{local}/D3DSCache", "{local}/NVIDIA/DXCache", "{local}/NVIDIA/GLCache", "{local}/AMD/DxCache", "{local}/AMD/DxcCache", "{home}/AppData/LocalLow/NVIDIA/PerDriverVersion/DXCache", "{home}/AppData/LocalLow/Intel/ShaderCache"},
			what:  "Small programs that games and apps have prepared for your graphics card.", effect: "A game may load slower or stutter the first time.",
		},
		{
			id: "webcache", title: "Internet files of Windows", group: "Windows", verdict: model.Safe, how: model.Delete, inside: true,
			paths: []string{"{local}/Microsoft/Windows/INetCache"},
			what:  "Pictures and pages that older programs have loaded.", effect: "They are loaded again when a program needs them.",
		},
		{
			id: "browsers", title: "Browser caches", group: "Browsers", verdict: model.Safe, how: model.Delete,
			apps:  []string{"chrome.exe", "msedge.exe", "brave.exe", "vivaldi.exe", "opera.exe", "firefox.exe", "zen.exe"},
			find:  browsers("{local}/Google/Chrome*/User Data", "{local}/Microsoft/Edge*/User Data", "{local}/BraveSoftware/*/User Data", "{local}/Vivaldi/User Data", "{local}/Chromium/User Data", "{local}/Opera Software/*", "{roaming}/Opera Software/*"),
			paths: []string{"{local}/Mozilla/Firefox/Profiles/*/cache2", "{local}/zen/Profiles/*/cache2", "{local}/LibreWolf/Profiles/*/cache2"},
			what:  "Copies of pages and pictures.", effect: "Pages load a little slower the first time. You stay signed in, and history and passwords stay.",
		},
		{
			id: "apps", title: "Caches of apps", group: "Apps", verdict: model.Safe, how: model.Delete, find: apps,
			paths: []string{"{local}/Spotify/Data", "{local}/Spotify/Storage", "{roaming}/Code*/CachedData", "{roaming}/Code*/CachedExtensionVSIXs", "{roaming}/Cursor/CachedData", "{roaming}/Cursor/CachedExtensionVSIXs"},
			what:  "What apps such as Discord, Slack or VS Code have loaded from the internet or prepared.", effect: "The apps load it again. Your chats, files and settings stay.",
		},
		{
			id: "offline", title: "Websites and apps for offline use", group: "Browsers", verdict: model.Look, how: model.Delete, find: offline,
			apps: []string{"chrome.exe", "msedge.exe", "brave.exe", "vivaldi.exe", "opera.exe"},
			what: "What websites, and apps such as Notion or Teams, have stored so that they start fast and work without internet.", effect: "They load it again with internet. Something that you wrote offline and that was never sent could be lost.",
		},
		{
			id: "updaters", title: "Leftovers of app updates", group: "Apps", verdict: model.Safe, how: model.Delete, find: updaters,
			paths: []string{"{local}/SquirrelTemp"},
			what:  "Installers that apps have used to update themselves.", effect: "The next update of such an app is downloaded as a whole.",
		},
		{
			id: "bin", title: "Recycle bin", group: "Windows", verdict: model.Look, how: model.Delete,
			paths: []string{"{root}/$Recycle.Bin"},
			what:  "Files that you have deleted already. They still take their space.", effect: "You cannot bring them back after this.",
		},
		{
			id: "oldwindows", title: "The Windows from before an update", group: "Windows", verdict: model.Look, how: model.Advice,
			paths: []string{"{drive}/Windows.old", "{drive}/$WINDOWS.~BT", "{drive}/$Windows.~WS"}, command: "cleanmgr",
			what: "Windows keeps it to go back to the version before.", effect: "Choose “Previous Windows installations” there. After that, you cannot go back.",
		},
		{
			id: "installers", title: "Installers in Downloads", group: "Downloads", verdict: model.Look, how: model.Recycle,
			find: downloads(months, ".exe", ".msi", ".msix", ".msixbundle", ".iso", ".appx"),
			what: "Installers that have been there for a month or longer.", effect: "Installed programs stay. You would have to download an installer again.",
		},
		{
			id: "partial", title: "Unfinished downloads", group: "Downloads", verdict: model.Look, how: model.Recycle,
			find: downloads(7*24*time.Hour, ".crdownload", ".part", ".partial", ".opdownload", ".cosmic", ".!ut", ".aria2"),
			what: "Files that a browser or a download manager did not finish, a week ago or longer.", effect: "Such a download cannot go on. It would begin again.",
		},
		{
			id: "steamdownload", title: "Unfinished Steam updates", group: "Games", verdict: model.Look, how: model.Delete, find: games("downloading"),
			apps: []string{"steam.exe"},
			what: "Parts of games that Steam is downloading, or stopped downloading.", effect: "Steam starts these downloads from the beginning.",
		},
		{
			id: "steamshaders", title: "Shaders of Steam games", group: "Games", verdict: model.Safe, how: model.Delete, find: games("shadercache"),
			apps: []string{"steam.exe"},
			what: "Small programs that Steam has prepared for your graphics card.", effect: "Steam makes or downloads them again when you play.",
		},
		{
			id: "hibernate", title: "Hibernation file", group: "Windows", verdict: model.Keep, how: model.Advice,
			paths: []string{"{root}/hiberfil.sys"}, command: "powercfg /hibernate off",
			what:   "Windows saves the memory in it for hibernation and for a fast start.",
			effect: "If you never hibernate, this command removes it. Run it as administrator. “powercfg /hibernate on” brings it back.",
		},
		{
			id: "pagefile", title: "Memory on the drive", group: "Windows", verdict: model.Keep, how: model.Advice,
			paths: []string{"{root}/pagefile.sys", "{root}/swapfile.sys"},
			what:  "Windows puts parts of the memory here when it gets full.", effect: "Without it, programs can crash. You can move it to a drive with more room in the advanced system settings.",
		},
		{
			id: "installercache", title: "Installers that Windows needs", group: "Windows", verdict: model.Keep, how: model.Advice,
			paths: []string{"{windows}/Installer", "{data}/Package Cache"}, least: 200 << 20,
			what: "Some cleaners delete these. Windows uses them to repair, update and uninstall programs.", effect: "Without them, such a program can no longer be updated or removed.",
		},
		{
			id: "winsxs", title: "Parts of Windows", group: "Windows", verdict: model.Keep, how: model.Advice, least: 1 << 30,
			paths: []string{"{windows}/WinSxS"}, command: "DISM /Online /Cleanup-Image /StartComponentCleanup",
			what: "All parts that Windows is made of. Never delete this folder.", effect: "The command lets Windows remove old versions itself. Run it as administrator.",
		},
		{
			id: "machines", title: "Drives of virtual machines", group: "Virtual machines", verdict: model.Keep, how: model.Advice, find: disks,
			command: "wsl --shutdown; wsl --manage <name> --set-sparse true",
			what:    "Each file is the whole drive of a Linux in WSL, of Docker or of another machine.",
			effect:  "Deleting one deletes everything in it. They do not shrink by themselves: clean up inside first, then this command gives the free space of a WSL drive back.",
		},
	}
}
