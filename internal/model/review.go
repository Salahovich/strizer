package model

// Review is one look of an agent at a drive.
type Review struct {
	// By is the id of the agent, and Agent its name.
	By    string `json:"by"`
	Agent string `json:"agent"`
	Drive string `json:"drive"`
	Note  string `json:"note"`
	Since int64  `json:"since"`
	Until int64  `json:"until"`
	// State is working, done, stopped or failed.
	State string `json:"state"`
	// Thought is what the agent has said last, while it works.
	Thought string `json:"thought"`
	// Covered is how much of the drive it has looked at, from 0 to 1.
	Covered float64 `json:"covered"`
	Steps   []Act   `json:"steps"`
	// Words are its last ones, and Problem is why it could not go on.
	Words   string `json:"words"`
	Problem string `json:"problem"`
	Spent   Spent  `json:"spent"`
}

// Spent is what a review has taken from the account of the person.
type Spent struct {
	// Model is the one that did the work.
	Model string `json:"model"`
	// Tokens are those that were read for the first time or written. Reused were read again, which costs far less.
	Tokens int64 `json:"tokens"`
	Reused int64 `json:"reused"`
}
