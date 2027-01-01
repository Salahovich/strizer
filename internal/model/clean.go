package model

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
	At     int64  `json:"at"`
	Title  string `json:"title"`
	Size   int64  `json:"size"`
	Files  int    `json:"files"`
	How    How    `json:"how"`
	Volume string `json:"volume,omitempty"`
	Group  string `json:"group,omitempty"`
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
