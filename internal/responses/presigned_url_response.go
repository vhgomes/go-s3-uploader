package responses

import "time"

type PresignedURLResponse struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	ExpiresAt time.Time         `json:"expires_at"`
	FileKey   string            `json:"file_key"`
	Filename  string            `json:"filename,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
}
