package repositories

import (
	"XemTheThao/replay"
	"database/sql"
	"strings"
	"time"
)

// ReplayMySQL implements replay.ReplayVideoRepository for MySQL.
type ReplayMySQL struct {
	DB *sql.DB
}

// NewReplayMySQL returns a new ReplayMySQL repository.
func NewReplayMySQL(db *sql.DB) *ReplayMySQL {
	return &ReplayMySQL{DB: db}
}

// BulkUpsert inserts or updates videos by (provider, video_id).
// Returns (inserted count, updated count, error).
func (r *ReplayMySQL) BulkUpsert(videos []replay.ReplayVideo) (inserted int, updated int, err error) {
	if len(videos) == 0 {
		return 0, 0, nil
	}

	// MySQL: INSERT ... ON DUPLICATE KEY UPDATE
	query := `INSERT INTO replay_videos (
		provider, video_id, sport, name, thumbnail_url, web_url, source_url,
		request_headers, views, match_datetime, is_highlight, note,
		duration_sec, lang, tags, is_active, is_featured
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON DUPLICATE KEY UPDATE
		sport = VALUES(sport),
		name = VALUES(name),
		thumbnail_url = VALUES(thumbnail_url),
		web_url = VALUES(web_url),
		source_url = VALUES(source_url),
		request_headers = VALUES(request_headers),
		views = VALUES(views),
		match_datetime = VALUES(match_datetime),
		is_highlight = VALUES(is_highlight),
		note = VALUES(note),
		duration_sec = VALUES(duration_sec),
		lang = VALUES(lang),
		tags = VALUES(tags),
		is_active = VALUES(is_active),
		is_featured = VALUES(is_featured),
		updated_at = CURRENT_TIMESTAMP`

	for _, v := range videos {
		res, err := r.DB.Exec(query,
			v.Provider, v.VideoID, v.Sport, v.Name, v.ThumbnailURL, v.WebURL, v.SourceURL,
			nullableString(v.RequestHeaders), v.Views, nullableTime(v.MatchDatetime),
			boolToTinyInt(v.IsHighlight), nullableString(v.Note),
			nullableUint32(v.DurationSec), nullableString(v.Lang), nullableString(v.Tags),
			boolToTinyInt(v.IsActive), boolToTinyInt(v.IsFeatured),
		)
		if err != nil {
			return inserted, updated, err
		}
		aff, _ := res.RowsAffected()
		if aff == 1 {
			inserted++
		} else if aff == 2 {
			updated++
		}
	}
	return inserted, updated, nil
}

// ListByProvider returns videos matching opts, ordered by match_datetime DESC.
func (r *ReplayMySQL) ListByProvider(opts replay.ListReplayVideosOptions) ([]replay.ReplayVideo, error) {
	if opts.Limit <= 0 {
		opts.Limit = 50
	}
	if opts.Limit > 200 {
		opts.Limit = 200
	}

	query := `SELECT id, provider, video_id, sport, name, thumbnail_url, web_url, source_url,
		request_headers, views, match_datetime, is_highlight, note, duration_sec, lang, tags,
		is_active, is_featured, created_at, updated_at
	FROM replay_videos
	WHERE 1=1`
	var args []interface{}

	if opts.Provider != "" {
		query += ` AND provider = ?`
		args = append(args, opts.Provider)
	}
	if opts.IsActive != nil {
		query += ` AND is_active = ?`
		args = append(args, boolToTinyInt(*opts.IsActive))
	}
	if opts.IsHighlight != nil {
		query += ` AND is_highlight = ?`
		args = append(args, boolToTinyInt(*opts.IsHighlight))
	}
	if opts.Sport != "" {
		query += ` AND sport = ?`
		args = append(args, opts.Sport)
	}

	query += ` ORDER BY match_datetime DESC LIMIT ? OFFSET ?`
	args = append(args, opts.Limit, opts.Offset)

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []replay.ReplayVideo
	for rows.Next() {
		var v replay.ReplayVideo
		var reqHeaders, note, lang, tags sql.NullString
		var matchDt sql.NullTime
		var durSec sql.NullInt64
		var views uint64
		var ih, ia, iff int8
		if err := rows.Scan(
			&v.ID, &v.Provider, &v.VideoID, &v.Sport, &v.Name, &v.ThumbnailURL, &v.WebURL, &v.SourceURL,
			&reqHeaders, &views, &matchDt, &ih, &note, &durSec, &lang, &tags, &ia, &iff,
			&v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		v.RequestHeaders = nullStringPtr(reqHeaders)
		v.Views = views
		v.MatchDatetime = nullTimePtr(matchDt)
		v.IsHighlight = ih != 0
		v.Note = nullStringPtr(note)
		if durSec.Valid {
			u := uint32(durSec.Int64)
			v.DurationSec = &u
		}
		v.Lang = nullStringPtr(lang)
		v.Tags = nullStringPtr(tags)
		v.IsActive = ia != 0
		v.IsFeatured = iff != 0
		list = append(list, v)
	}
	return list, rows.Err()
}

func boolToTinyInt(b bool) int8 {
	if b {
		return 1
	}
	return 0
}

func nullableString(s *string) interface{} {
	if s == nil {
		return nil
	}
	return *s
}

func nullableTime(t *time.Time) interface{} {
	if t == nil {
		return nil
	}
	return *t
}

func nullableUint32(u *uint32) interface{} {
	if u == nil {
		return nil
	}
	return int64(*u)
}

func nullStringPtr(n sql.NullString) *string {
	if n.Valid {
		return &n.String
	}
	return nil
}

func nullTimePtr(n sql.NullTime) *time.Time {
	if n.Valid {
		return &n.Time
	}
	return nil
}

// GetByID returns a replay video by ID.
func (r *ReplayMySQL) GetByID(id uint64) (*replay.ReplayVideo, error) {
	query := `SELECT id, provider, video_id, sport, name, thumbnail_url, web_url, source_url,
		request_headers, views, match_datetime, is_highlight, note, duration_sec, lang, tags,
		is_active, is_featured, created_at, updated_at
	FROM replay_videos
	WHERE id = ?`

	var v replay.ReplayVideo
	var reqHeaders, note, lang, tags sql.NullString
	var matchDt sql.NullTime
	var durSec sql.NullInt64
	var views uint64
	var ih, ia, iff int8

	err := r.DB.QueryRow(query, id).Scan(
		&v.ID, &v.Provider, &v.VideoID, &v.Sport, &v.Name, &v.ThumbnailURL, &v.WebURL, &v.SourceURL,
		&reqHeaders, &views, &matchDt, &ih, &note, &durSec, &lang, &tags, &ia, &iff,
		&v.CreatedAt, &v.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	v.RequestHeaders = nullStringPtr(reqHeaders)
	v.Views = views
	v.MatchDatetime = nullTimePtr(matchDt)
	v.IsHighlight = ih != 0
	v.Note = nullStringPtr(note)
	if durSec.Valid {
		u := uint32(durSec.Int64)
		v.DurationSec = &u
	}
	v.Lang = nullStringPtr(lang)
	v.Tags = nullStringPtr(tags)
	v.IsActive = ia != 0
	v.IsFeatured = iff != 0

	return &v, nil
}

// Update updates a replay video by ID (only fields provided in updates).
func (r *ReplayMySQL) Update(id uint64, updates replay.UpdateReplayVideoRequest) error {
	var setParts []string
	var args []interface{}

	if updates.Sport != nil {
		setParts = append(setParts, "sport = ?")
		args = append(args, *updates.Sport)
	}
	if updates.Name != nil {
		setParts = append(setParts, "name = ?")
		args = append(args, *updates.Name)
	}
	if updates.ThumbnailURL != nil {
		setParts = append(setParts, "thumbnail_url = ?")
		args = append(args, *updates.ThumbnailURL)
	}
	if updates.Note != nil {
		setParts = append(setParts, "note = ?")
		args = append(args, nullableString(updates.Note))
	}
	if updates.IsHighlight != nil {
		setParts = append(setParts, "is_highlight = ?")
		args = append(args, boolToTinyInt(*updates.IsHighlight))
	}
	if updates.IsActive != nil {
		setParts = append(setParts, "is_active = ?")
		args = append(args, boolToTinyInt(*updates.IsActive))
	}
	if updates.IsFeatured != nil {
		setParts = append(setParts, "is_featured = ?")
		args = append(args, boolToTinyInt(*updates.IsFeatured))
	}
	if updates.Tags != nil {
		setParts = append(setParts, "tags = ?")
		args = append(args, nullableString(updates.Tags))
	}

	if len(setParts) == 0 {
		return nil // nothing to update
	}

	setParts = append(setParts, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)

	query := "UPDATE replay_videos SET " + strings.Join(setParts, ", ") + " WHERE id = ?"
	_, err := r.DB.Exec(query, args...)
	return err
}

// Delete soft-deletes a replay video by setting is_active = false.
func (r *ReplayMySQL) Delete(id uint64) error {
	_, err := r.DB.Exec("UPDATE replay_videos SET is_active = 0, updated_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	return err
}
