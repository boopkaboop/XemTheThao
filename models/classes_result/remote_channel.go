package classes_result

import (
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
)

type RemoteChannelResult struct {
	Image       *interfaces.IImage      `json:"image,omitempty"`
	Subtitle    *string                 `json:"subtitle,omitempty"`
	Description *string                 `json:"description,omitempty"`
	Sources     []classes.Source        `json:"sources"`
	Keys        []interfaces.ISortItem  `json:"keys,omitempty"`
	Tags        []interfaces.ISortItem  `json:"tags,omitempty"`
	Comments    []classes.Comment       `json:"comments,omitempty"`
	Related     *classes.Related        `json:"related,omitempty"`
	Share       *interfaces.IRemoteData `json:"share,omitempty"`
	Tracking    *interfaces.IRemoteData `json:"tracking,omitempty"`
}
