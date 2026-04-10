package interfaces

type ILoadMore struct {
	RemoteData IRemoteData `json:"remote_data"`
	Paging     IPaging     `json:"paging"`
	PageInfo   IPageInfo   `json:"pageInfo"`
}
