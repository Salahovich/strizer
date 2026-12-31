// Package model has the shapes that the engine, the interface and the agents
// share. The TypeScript side is frontend/src/backend/types.ts.
package model

// Verdict is what Strizer thinks about deleting something.
type Verdict string

const (
	// Safe comes back by itself, or nobody needs it.
	Safe Verdict = "safe"
	// Look is worth deleting, but only the person knows.
	Look Verdict = "look"
	// Keep is big and tempting, but something breaks without it.
	Keep Verdict = "keep"
)

// How something goes away.
type How string

const (
	// Delete is for good. It is meant for what comes back by itself.
	Delete How = "delete"
	// Recycle moves it to the recycle bin.
	Recycle How = "recycle"
	// Advice cannot be done by Strizer. It says how the person can.
	Advice How = "advice"
)

// Volume is a drive.
type Volume struct {
	// ID is where it begins, such as C:\.
	ID        string `json:"id"`
	Name      string `json:"name"`
	Total     int64  `json:"total"`
	Free      int64  `json:"free"`
	Removable bool   `json:"removable"`
	// ScannedAt is in milliseconds since 1970, and 0 before the first scan.
	ScannedAt int64 `json:"scannedAt"`
	// Revision changes with everything that is known about the drive.
	Revision int `json:"revision"`
	// Safe and Look are how much can go.
	Safe int64 `json:"safe"`
	Look int64 `json:"look"`
	// Compared is true after the search for duplicates, and Opinions counts what agents have said.
	Compared bool `json:"compared"`
	Opinions int  `json:"opinions"`
}

// Device is a disk, a stick or a card. Its partitions are in the order in which they are on it.
type Device struct {
	ID string `json:"id"`
	// Name is the one of the maker, such as Samsung SSD 990 PRO.
	Name string `json:"name"`
	// Kind is nvme, ssd, hdd, usb, card, virtual or other.
	Kind  string `json:"kind"`
	Size  int64  `json:"size"`
	Parts []Part `json:"parts"`
}

// Part is a partition. One without a drive has a name that says what it is for.
type Part struct {
	Volume string `json:"volume"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
}

// Job is something that takes a while.
type Job struct {
	// Kind is scan, twins, clean or review.
	Kind   string `json:"kind"`
	Volume string `json:"volume"`
	Files  int64  `json:"files"`
	Bytes  int64  `json:"bytes"`
	// Total is how many bytes there will be, as far as it is known.
	Total int64  `json:"total"`
	Place string `json:"place"`
}

// Alert warns the person when a drive crosses a storage or cleanup threshold.
type Alert struct {
	ID      string `json:"id"`
	Volume  string `json:"volume"`
	// Kind is "full" when free space is low, or "clean" when safe-to-delete exceeds the threshold.
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Detail  string `json:"detail"`
	UsedPct int    `json:"usedPct"`
	Free    int64  `json:"free"`
	Safe    int64  `json:"safe"`
	At      int64  `json:"at"`
}

// State is what the window always knows.
type State struct {
	Volumes  []Volume `json:"volumes"`
	Devices  []Device `json:"devices"`
	Jobs     []Job    `json:"jobs"`
	Alerts   []Alert  `json:"alerts"`
	Settings Settings `json:"settings"`
	// Version is the one of Strizer.
	Version string `json:"version"`
}

// Settings are the choices of the person.
type Settings struct {
	Theme   string `json:"theme"`
	Palette string `json:"palette"`
	// UnusedDays is when a project or a file counts as left alone.
	UnusedDays int `json:"unusedDays"`
	// TwinSize is the smallest file that is compared, in bytes.
	TwinSize int64 `json:"twinSize"`
	// Agents may ask questions about the drive.
	Agents bool `json:"agents"`
	// Agent is the id of the one that does the analysis. It is empty until the person chooses.
	Agent string `json:"agent"`
	// Monitor watches storage gently in the background while Strizer runs (never runs AI).
	Monitor bool `json:"monitor"`
	// WatchMinutes is how often the background monitor runs a gentle scan, in minutes.
	WatchMinutes int `json:"watchMinutes"`
	// AlertFullPercent triggers an alert when a drive reaches this percentage full (0 = off).
	AlertFullPercent int `json:"alertFullPercent"`
	// AlertCleanGB triggers an alert when safe-to-delete space reaches this many GB (0 = off).
	AlertCleanGB int `json:"alertCleanGB"`
	// NotifyDesktop sends a system notification when a threshold is crossed.
	NotifyDesktop bool `json:"notifyDesktop"`
}

// Usage is a kind of content, for the picture of the drive.
type Usage struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	Files int    `json:"files"`
	// Safe and Look are the parts of it that can go.
	Safe int64 `json:"safe"`
	Look int64 `json:"look"`
}

// Growth is a folder that got bigger since an earlier scan.
type Growth struct {
	ID   int32  `json:"id"`
	Path string `json:"path"`
	Size int64  `json:"size"`
	By   int64  `json:"by"`
}

// Overview is the first page.
type Overview struct {
	Usage []Usage `json:"usage"`
	// Hidden is used, but in no file that Strizer can see.
	Hidden  int64    `json:"hidden"`
	Files   int      `json:"files"`
	Seconds float64  `json:"seconds"`
	Grown   []Growth `json:"grown"`
	// Since is when the scan was that Grown compares with, in milliseconds. 0 without one.
	Since int64 `json:"since"`
}

// Place is a part of a finding that can be chosen on its own.
type Place struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	Files   int    `json:"files"`
	Changed int64  `json:"changed"`
	// Stays is the same file somewhere else, which Strizer leaves. Only duplicates have it.
	Stays *Stays `json:"stays,omitempty"`
}

// Stays is the copy that is left. The person can decide to keep the other one instead.
type Stays struct {
	ID   int32  `json:"id"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// Finding is something that takes space and has a name.
type Finding struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Group   string  `json:"group"`
	Verdict Verdict `json:"verdict"`
	How     How     `json:"how"`
	// What it is, and what happens after it is gone.
	What   string  `json:"what"`
	Effect string  `json:"effect"`
	Size   int64   `json:"size"`
	Files  int     `json:"files"`
	Places []Place `json:"places"`
	// Command does what Strizer cannot do.
	Command string `json:"command,omitempty"`
	// Admin is true when only an administrator can delete it.
	Admin bool `json:"admin,omitempty"`
	// Open are programs that use it right now.
	Open []string `json:"open,omitempty"`
}

// File is a file or folder in a list.
type File struct {
	ID      int32   `json:"id"`
	Name    string  `json:"name"`
	Path    string  `json:"path"`
	Size    int64   `json:"size"`
	Files   int     `json:"files"`
	Changed int64   `json:"changed"`
	Kind    string  `json:"kind"`
	Folder  bool    `json:"folder"`
	Verdict Verdict `json:"verdict"`
	Reason  string  `json:"reason"`
	// Go is how much of it can go, according to the findings.
	Go int64 `json:"go"`
	// Fixed cannot be deleted with Strizer.
	Fixed bool `json:"fixed,omitempty"`
	// Children are only there for the map.
	Children []File `json:"children,omitempty"`
}

// Folder is one place of the explorer, with the way to it.
type Folder struct {
	Way  []Step `json:"way"`
	Self File   `json:"self"`
	// List has the biggest things in it, and Rest what is left out.
	List  []File `json:"list"`
	Rest  int64  `json:"rest"`
	Count int    `json:"count"`
}

// Step is a folder on the way to another one.
type Step struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

// Twins are files with the same content.
type Twins struct {
	ID    string `json:"id"`
	Size  int64  `json:"size"`
	Files []Twin `json:"files"`
}

// Twin is one of the files. Keep is the one that Strizer would leave.
type Twin struct {
	File
	Keep bool `json:"keep"`
}

// Tip is what an agent says about some files or folders that belong together.
type Tip struct {
	Title   string   `json:"title"`
	Paths   []string `json:"paths"`
	Verdict Verdict  `json:"verdict"`
	// Why says what it is, Lost what is missing without it, and Back how to get it again.
	Why  string `json:"why"`
	Lost string `json:"lost"`
	Back string `json:"back"`
	// Certain is false when the agent has guessed.
	Certain bool `json:"certain"`
}

// Kept is a tip as it is saved. The paths are those that are left.
type Kept struct {
	Tip
	Agent string `json:"agent"`
	At    int64  `json:"at"`
}

// Opinion is a tip that the person has not decided about yet.
type Opinion struct {
	ID string `json:"id"`
	Kept
	Size  int64  `json:"size"`
	Files []File `json:"files"`
}

// Act is something that an agent did.
type Act struct {
	At    int64  `json:"at"`
	Agent string `json:"agent"`
	// Do is what kind of act it is: read, look, search, check, compare or recommend.
	Do   string `json:"do"`
	Text string `json:"text"`
	// Path is what it was about, if it was one thing.
	Path string `json:"path"`
}

// Choice is what the person has picked. It has numbers and never paths, so only what a scan has seen can be deleted.
type Choice struct {
	Volume string `json:"volume"`
	// Revision is what the person has seen. The numbers only mean something together with it.
	Revision int          `json:"revision"`
	Findings []PlacesFrom `json:"findings"`
	Files    []int32      `json:"files"`
	// ForGood deletes the files instead of moving them to the recycle bin.
	ForGood bool `json:"forGood"`
}

// PlacesFrom are places of one finding, by their number in it.
type PlacesFrom struct {
	Finding string `json:"finding"`
	Places  []int  `json:"places"`
}

// Plan says what a choice would do.
type Plan struct {
	ForGood  int64    `json:"forGood"`
	Recycled int64    `json:"recycled"`
	Files    int      `json:"files"`
	Items    int      `json:"items"`
	Open     []string `json:"open"`
	Refused  []string `json:"refused"`
	// Admin is how much of that needs the rights of an administrator. Windows asks the person for them.
	Admin int64 `json:"admin"`
	// Last are files that would be gone with all their copies.
	Last []string `json:"last"`
}

// Result is what has happened.
type Result struct {
	Freed    int64 `json:"freed"`
	Recycled int64 `json:"recycled"`
	Files    int   `json:"files"`
	// Left is how many could not be deleted, and Why the reasons.
	Left int      `json:"left"`
	Why  []string `json:"why"`
}

// Past is a line of the history.
type Past struct {
	At    int64  `json:"at"`
	Title string `json:"title"`
	Size  int64  `json:"size"`
	Files int    `json:"files"`
	How   How    `json:"how"`
}

// Filter chooses files for the list of large ones.
type Filter struct {
	Kind string `json:"kind"`
	// Days is how long ago it has changed at least.
	Days int    `json:"days"`
	Text string `json:"text"`
	// Least is the smallest size.
	Least int64 `json:"least"`
	// Under is the folder to search in. 0 is the whole drive.
	Under int32 `json:"under"`
	Limit int   `json:"limit"`
}
