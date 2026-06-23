package dto

type Payload struct {
	Token        string            `json:"token"`
	Data         map[string]string `json:"data"`
	Notification map[string]string `json:"notification,omitempty"`
}
