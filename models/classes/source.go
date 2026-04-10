package classes

import (
	"XemTheThao/models/interfaces"
)

type Source struct {
	ID         string                  `json:"id"`
	Name       interface{}             `json:"name"` // string hoặc IMultiLanguageText
	Image      *interfaces.IImage      `json:"image,omitempty"`
	Contents   []Content               `json:"contents,omitempty"`
	RemoteData *interfaces.IRemoteData `json:"remote_data,omitempty"`
}
