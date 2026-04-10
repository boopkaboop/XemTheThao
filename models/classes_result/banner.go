package classes_result

import (
	"XemTheThao/models/interfaces"
)

type BannerResult struct {
	MaxBannerShow *int                     `json:"max_banner_show,omitempty"`
	Open          []interfaces.IBannerItem `json:"open,omitempty"`
	Fullscreen    []interfaces.IBannerItem `json:"fullscreen,omitempty"`
	Footer        []interfaces.IBannerItem `json:"footer,omitempty"`
	Player        []interfaces.IBannerItem `json:"player,omitempty"`
	List          []interfaces.IBannerItem `json:"list,omitempty"`
}
