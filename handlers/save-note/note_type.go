package savenote

// Note is the input of the save-note function.
type Note struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
