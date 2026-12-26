package protocol

import "time"

type Event struct {
	App   string    `json:"app"`
	Title string    `json:"title,omitempty"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func (e Event) Duration() time.Duration {
	return e.End.Sub(e.Start)
}
