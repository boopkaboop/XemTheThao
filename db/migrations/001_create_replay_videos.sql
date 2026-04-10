-- Migration: create table replay_videos to store replay videos and highlights from various providers
-- Database: MySQL (InnoDB, utf8mb4)

CREATE TABLE IF NOT EXISTS replay_videos (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,

    -- Provider & unique identifier by provider
    provider      VARCHAR(50)    NOT NULL,
    video_id      VARCHAR(255)   NOT NULL,

    -- Display information
    sport         VARCHAR(100)   NOT NULL,
    name          VARCHAR(500)   NOT NULL,
    thumbnail_url TEXT           NOT NULL,

    -- Original URL & actual source URL (m3u8/mp4)
    web_url       TEXT           NOT NULL,
    source_url    TEXT           NOT NULL,

    -- Special header if needed when request source_url (can be NULL)
    request_headers JSON         NULL,

    -- Statistics & metadata
    views         BIGINT UNSIGNED DEFAULT 0,
    match_datetime DATETIME      NULL,
    is_highlight  TINYINT(1)     NOT NULL DEFAULT 0,
    note          TEXT           NULL,

    -- Extended metadata for CMS
    duration_sec  INT UNSIGNED   NULL,
    lang          VARCHAR(20)    NULL,
    tags          JSON           NULL,
    is_active     TINYINT(1)     NOT NULL DEFAULT 1,
    is_featured   TINYINT(1)     NOT NULL DEFAULT 0,

    created_at    TIMESTAMP      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),

    -- Ensure 1 video is unique for each provider
    UNIQUE KEY ux_replay_provider_videoid (provider, video_id),

    -- Serve filter by sport / highlight / date
    KEY idx_replay_sport_is_highlight_date (sport, is_highlight, match_datetime),

    -- Serve query \"newest\" & active by provider
    KEY idx_replay_provider_active (provider, is_active, match_datetime),

    -- Serve filter all highlights by time
    KEY idx_replay_is_highlight_date (is_highlight, match_datetime)
)
ENGINE=InnoDB
DEFAULT CHARSET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

