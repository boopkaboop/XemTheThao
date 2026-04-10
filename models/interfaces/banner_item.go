package interfaces

type IBannerItem struct {
	ID         string       `json:"id"`
	Source     BannerSource `json:"source"`
	AdsID      *string      `json:"ads_id,omitempty"`
	Image      *IImage      `json:"image,omitempty"`
	RemoteData *IRemoteData `json:"remote_data,omitempty"`
}

type BannerSource string

const (
	BannerSourceAdmob  BannerSource = "admob"
	BannerSourceCustom BannerSource = "custom"
)
