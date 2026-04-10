package interfaces

type IPaging struct {
	PageKey string `json:"page_key"`
	SizeKey string `json:"size_key"`
}
