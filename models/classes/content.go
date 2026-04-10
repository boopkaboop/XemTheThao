package classes

import (
	"XemTheThao/models/interfaces"
)

type Content struct {
	ID               string                  `json:"id"`
	Name             interface{}             `json:"name"` // string hoặc IMultiLanguageText
	ThumbnailStreams *bool                   `json:"thumbnail_streams,omitempty"`
	GridNumber       *int                    `json:"grid_number,omitempty"`
	Image            *interfaces.IImage      `json:"image,omitempty"`
	Streams          []Stream                `json:"streams,omitempty"`
	RemoteData       *interfaces.IRemoteData `json:"remote_data,omitempty"`
}
