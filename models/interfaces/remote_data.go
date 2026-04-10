package interfaces

type IRemoteData struct {
	URL            string              `json:"url"`
	RequestHeaders []IRequestHeaderRow `json:"request_headers,omitempty"`
	External       *bool               `json:"external,omitempty"`
	Security       *bool               `json:"security,omitempty"`
	Encrypted      *bool               `json:"encrypted,omitempty"`
}
