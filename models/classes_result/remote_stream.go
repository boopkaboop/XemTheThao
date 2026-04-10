package classes_result

import (
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
)

type RemoteStreamResult struct {
	StreamLinks []classes.StreamLink    `json:"stream_links,omitempty"`
	Files       []classes.File          `json:"files,omitempty"`
	Text        *string                 `json:"text,omitempty"`
	Tracking    *interfaces.IRemoteData `json:"tracking,omitempty"`
}
