package classes

import "XemTheThao/models/interfaces"

type Provider struct {
	Id             string                          `json:"id"`
	Url            string                          `json:"url,omitempty"`
	Name           string                          `json:"name"`
	RequestHeaders *[]interfaces.IRequestHeaderRow `json:"request_headers,omitempty"`
	Color          *string                         `json:"color,omitempty"`
	Description    *string                         `json:"description,omitempty"`
	Image          *interfaces.IImage              `json:"image,omitempty"`
	GridNumber     *int                            `json:"grid_number,omitempty"`
	Groups         *[]Group                        `json:"groups,omitempty"`
	Channels       *[]Channel                      `json:"channels,omitempty"`
	LoadMore       *interfaces.ILoadMore           `json:"load_more,omitempty"`
	Sorts          *[]interfaces.ISortItem         `json:"sorts,omitempty"`
	Search         *interfaces.ISearchConfig       `json:"search,omitempty"`
	Banner         *interfaces.IRemoteData         `json:"banner,omitempty"`
	Share          *interfaces.IRemoteData         `json:"share,omitempty"`
	Notice         *interfaces.INotice             `json:"notice,omitempty"`
	Option         *ProviderOption                 `json:"option,omitempty"`
}

type ProviderOption struct {
	SaveHistory       *bool `json:"save_history"`
	SaveSearchHistory *bool `json:"save_search_history"`
	SaveWishlist      *bool `json:"save_wishlist"`
}
