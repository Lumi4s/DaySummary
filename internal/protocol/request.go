package protocol

type BatchRequest struct {
	Device string  `json:"device,omitempty"`
	Events []Event `json:"events"`
}
