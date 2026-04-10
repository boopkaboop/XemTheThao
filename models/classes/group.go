package classes

import "XemTheThao/models/interfaces"

type Group struct {
	ID         string                  `json:"id"`
	Name       interface{}             `json:"name"` // Could be string or IMultiLanguageText, define IMultiLanguageText struct if needed
	Label      *interfaces.ILabelData  `json:"label,omitempty"`
	Labels     []interfaces.ILabelData `json:"labels,omitempty"`
	Display    GroupDisplay            `json:"display,omitempty"`
	Image      *interfaces.IImage      `json:"image,omitempty"`
	GridNumber *int                    `json:"grid_number,omitempty"`
	Groups     []Group                 `json:"groups,omitempty"`
	Channels   []Channel               `json:"channels,omitempty"`
	RemoteData *interfaces.IRemoteData `json:"remote_data,omitempty"`
}

type GroupDisplay string

const (
	GroupDisplaySlider        GroupDisplay = "slider"
	GroupDisplayHorizontal    GroupDisplay = "horizontal"
	GroupDisplayVertical      GroupDisplay = "vertical"
	GroupDisplayBanner        GroupDisplay = "banner"
	GroupDisplayThumbnailOnly GroupDisplay = "thumbnail-only"
	GroupDisplayTextBelow     GroupDisplay = "text-below"
	GroupDisplayTextAbove     GroupDisplay = "text-above"
)
