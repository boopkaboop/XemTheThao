package classes

import (
	"XemTheThao/models/interfaces"
)

type StreamLink struct {
	ID             string                         `json:"id"`
	ServerID       *string                        `json:"server_id,omitempty"`
	Name           interface{}                    `json:"name"` // string or IMultiLanguageText
	Type           StreamLinkType                 `json:"type"`
	Default        bool                           `json:"default"`
	URL            string                         `json:"url"`
	StartTime      *int                           `json:"start_time,omitempty"`
	EndTime        *int                           `json:"end_time,omitempty"`
	ShowSubtitle   *bool                          `json:"show_subtitle,omitempty"`
	RequestHeaders []interfaces.IRequestHeaderRow `json:"request_headers,omitempty"`
	Subtitles      []Subtitle                     `json:"subtitles,omitempty"`
	ShowComments   *bool                          `json:"show_comments,omitempty"`
	Comments       []Comment                      `json:"comments,omitempty"`
}

type StreamLinkType string

const (
	StreamLinkTypeHLS     StreamLinkType = "hls"
	StreamLinkTypeWebview StreamLinkType = "webview"
)
