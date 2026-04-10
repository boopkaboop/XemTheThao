package interfaces

type INotice struct {
	ID        string  `json:"id"`
	Link      *string `json:"link,omitempty"`
	Text      *string `json:"text,omitempty"`
	Icon      *string `json:"icon,omitempty"`
	Closeable *bool   `json:"closeable,omitempty"`
}
