package classes

import (
	"XemTheThao/models/interfaces"
)

type Related struct {
	URL            *string                        `json:"url,omitempty"`
	Channels       []Channel                      `json:"channels,omitempty"`
	RequestHeaders []interfaces.IRequestHeaderRow `json:"request_headers,omitempty"`
}
