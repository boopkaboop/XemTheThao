package classes

import (
	"XemTheThao/models/interfaces"
)

type Subtitle struct {
	URL            string                         `json:"url"`
	Label          interface{}                    `json:"label"` // string hoặc IMultiLanguageText
	Default        bool                           `json:"default"`
	RequestHeaders []interfaces.IRequestHeaderRow `json:"request_headers,omitempty"`
}
