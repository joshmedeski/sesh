package model

type Script struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Command     string `json:"command"`
	Description string `json:"description,omitempty"`
}
