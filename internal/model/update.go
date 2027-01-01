package model

// UpdateStatus describes the state of Strizer's self-updater.
// The TypeScript side is frontend/src/backend/update.ts.
type UpdateStatus struct {
	Current  string   `json:"current"`
	Possible bool     `json:"possible"`
	Looking  bool     `json:"looking"`
	Checked  int64    `json:"checked,omitempty"`
	Version  string   `json:"version,omitempty"`
	Notes    []string `json:"notes"`
	Size     int64    `json:"size"`
	Received int64    `json:"received"`
	Ready    bool     `json:"ready"`
	Problem  string   `json:"problem,omitempty"`
}
