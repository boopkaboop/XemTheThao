package classes

import (
	"XemTheThao/models/interfaces"
)

type File struct {
	ID             string                         `json:"id"`
	URL            string                         `json:"url"`
	Name           interface{}                    `json:"name,omitempty"` // string or IMultiLanguageText
	RequestHeaders []interfaces.IRequestHeaderRow `json:"request_headers,omitempty"`
}
