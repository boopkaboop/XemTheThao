package replay

import "time"

// ReplayVideo is the structure of one replay/highlight video, mapped to table replay_videos.
type ReplayVideo struct {
	ID uint64

	Provider string
	VideoID  string

	Sport        string
	Name         string
	ThumbnailURL string

	WebURL    string
	SourceURL string

	RequestHeaders *string

	Views         uint64
	MatchDatetime *time.Time
	IsHighlight   bool
	Note          *string

	DurationSec *uint32
	Lang        *string
	Tags        *string

	IsActive   bool
	IsFeatured bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ReplayVideoRepository is the interface for replay_videos persistence.
type ReplayVideoRepository interface {
	BulkUpsert(videos []ReplayVideo) (inserted int, updated int, err error)
	ListByProvider(opts ListReplayVideosOptions) ([]ReplayVideo, error)

	// CMS methods
	GetByID(id uint64) (*ReplayVideo, error)
	Update(id uint64, updates UpdateReplayVideoRequest) error
	Delete(id uint64) error // soft delete: set is_active = false
}

// UpdateReplayVideoRequest contains fields that can be updated via CMS.
type UpdateReplayVideoRequest struct {
	Sport        *string
	Name         *string
	ThumbnailURL *string
	Note         *string
	IsHighlight  *bool
	IsActive     *bool
	IsFeatured   *bool
	Tags         *string
}

// ListReplayVideosOptions are filter options for listing replays.
type ListReplayVideosOptions struct {
	Provider    string
	Sport       string
	IsHighlight *bool
	IsActive    *bool
	Limit       int
	Offset      int
}
