package interfaces

type ISearchConfig struct {
	URL            string              `json:"url"`
	SuggestURL     *string             `json:"suggest_url,omitempty"`
	SearchKey      string              `json:"search_key"`
	Paging         IPaging             `json:"paging"`
	RequestHeaders []IRequestHeaderRow `json:"request_headers,omitempty"`
}
