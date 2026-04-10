package classes

import (
	"XemTheThao/models/interfaces"
)

type Comment struct {
	Name           interface{}                    `json:"name"` // string hoặc IMultiLanguageText
	URL            string                         `json:"url"`
	RequestHeaders []interfaces.IRequestHeaderRow `json:"request_headers,omitempty"`
}
