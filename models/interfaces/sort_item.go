package interfaces

type ISortItem struct {
	Type           SortItemType        `json:"type"`
	Text           *string             `json:"text,omitempty"`
	URL            *string             `json:"url,omitempty"`
	Icon           *string             `json:"icon,omitempty"`
	Value          []ISortItem         `json:"value,omitempty"`
	RequestHeaders []IRequestHeaderRow `json:"request_headers,omitempty"`
}

type SortItemType string

const (
	SortItemTypeRadio    SortItemType = "radio"
	SortItemTypeDropdown SortItemType = "dropdown"
)
