package classes_result

import (
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
)

type RemoteGroupResult struct {
	Name       interface{}               `json:"name,omitempty"`
	Image      *interfaces.IImage        `json:"image,omitempty"`
	GridNumber *int                      `json:"grid_number,omitempty"`
	Groups     []classes.Group           `json:"groups,omitempty"`
	Channels   []classes.Channel         `json:"channels,omitempty"`
	Sorts      []interfaces.ISortItem    `json:"sorts,omitempty"`
	Search     *interfaces.ISearchConfig `json:"search,omitempty"`
	LoadMore   *interfaces.ILoadMore     `json:"load_more,omitempty"`
}
