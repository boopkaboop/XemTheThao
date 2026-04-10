package classes

import "XemTheThao/models/interfaces"

type Channel struct {
	ID           string                  `json:"id"`
	Name         interface{}             `json:"name"` // string hoặc IMultiLanguageText
	Subtitle     *string                 `json:"subtitle,omitempty"`
	Label        *interfaces.ILabelData  `json:"label,omitempty"`
	Labels       []interfaces.ILabelData `json:"labels,omitempty"`
	Description  interface{}             `json:"description,omitempty"` // string hoặc IMultiLanguageText
	Image        *interfaces.IImage      `json:"image,omitempty"`
	Type         ChannelType             `json:"type"`
	Display      ChannelDisplay          `json:"display"`
	EnableDetail *bool                   `json:"enable_detail,omitempty"`
	Sources      []Source                `json:"sources,omitempty"`
	RemoteData   *interfaces.IRemoteData `json:"remote_data,omitempty"`
	Related      *Related                `json:"related,omitempty"`
	Share        *interfaces.IRemoteData `json:"share,omitempty"`
	Keys         []interfaces.ISortItem  `json:"keys,omitempty"`
	Tags         []interfaces.ISortItem  `json:"tags,omitempty"`
	Comments     []Comment               `json:"comments,omitempty"`
	Tracking     *interfaces.IRemoteData `json:"tracking,omitempty"`
	Report       *interfaces.IRemoteData `json:"report,omitempty"`
}

type ChannelType string

const (
	ChannelTypePlaylist  ChannelType = "playlist"
	ChannelTypeSingle    ChannelType = "single"
	ChannelTypeBanner    ChannelType = "banner"
	ChannelTypeDirectory ChannelType = "directory"
	ChannelTypeText      ChannelType = "text"
	ChannelTypeShort     ChannelType = "short"
)

type ChannelDisplay string

const (
	ChannelDisplayTextBelow     ChannelDisplay = "text-below"
	ChannelDisplayTextAbove     ChannelDisplay = "text-above"
	ChannelDisplayThumbnailOnly ChannelDisplay = "thumbnail-only"
	ChannelDisplayTextOnly      ChannelDisplay = "text-only"
)
