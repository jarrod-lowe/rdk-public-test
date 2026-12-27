package savenote

// Saved is the output of the save-note function, and what it keeps in the bucket.
type Saved struct {
	ID    string `json:"id"`
	Words int    `json:"words"`
	Text  string `json:"text"`
	Key   string `json:"key"`
}
