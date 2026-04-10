package classes_result

import (
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
)

type LoadMoreResult struct {
	GridNumber *int                  `json:"grid_number,omitempty"`
	Groups     []classes.Group       `json:"groups,omitempty"`
	Channels   []classes.Channel     `json:"channels,omitempty"`
	LoadMore   *interfaces.ILoadMore `json:"load_more,omitempty"`
}
