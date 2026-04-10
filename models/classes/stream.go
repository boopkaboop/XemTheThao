package classes

import (
	"XemTheThao/models/interfaces"
)

type Stream struct {
	ID          string                  `json:"id"`
	Index       *int                    `json:"index,omitempty"`
	Name        interface{}             `json:"name"` // string hoặc IMultiLanguageText
	Image       *interfaces.IImage      `json:"image,omitempty"`
	StreamLinks []StreamLink            `json:"stream_links,omitempty"`
	Files       []File                  `json:"files,omitempty"`
	Text        *string                 `json:"text,omitempty"`
	RemoteData  *interfaces.IRemoteData `json:"remote_data,omitempty"`
	Comments    []Comment               `json:"comments,omitempty"`
	Tracking    *interfaces.IRemoteData `json:"tracking,omitempty"`
}
