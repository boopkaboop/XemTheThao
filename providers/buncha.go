package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

// BunChar API structures
type BunCharResponse struct {
	Data       []BunCharMatch `json:"data"`
	Links      interface{}    `json:"links"`
	Meta       interface{}    `json:"meta"`
	StatusCode int            `json:"status_code"`
}

type BunCharMatch struct {
	ID              int                     `json:"id"`
	CategoryID      int                     `json:"category_id"`
	LeagueID        int                     `json:"league_id"`
	HomeID          int                     `json:"home_id"`
	AwayID          int                     `json:"away_id"`
	Type            int                     `json:"type"`
	EventType       int                     `json:"event_type"`
	Name            *string                 `json:"name"`
	Description     *string                 `json:"description"`
	Background      *string                 `json:"background"`
	Status          int                     `json:"status"`
	Hot             int                     `json:"hot"`
	OrderNo         int                     `json:"order_no"`
	Minute          *string                 `json:"minute"`
	HomeScore       *int                    `json:"home_score"`
	AwayScore       *int                    `json:"away_score"`
	StreamLinks     []BunCharStreamLink     `json:"stream_links"`
	CommentaryLinks []BunCharCommentaryLink `json:"commentary_links"`
	MatchTime       string                  `json:"match_time"`
	EndTime         *string                 `json:"end_time"`
	Data            BunCharMatchData        `json:"data"`
	CreatedAt       string                  `json:"created_at"`
	League          BunCharLeague           `json:"league"`
	Category        BunCharCategory         `json:"category"`
	HomeTeam        BunCharTeam             `json:"home_team"`
	AwayTeam        BunCharTeam             `json:"away_team"`
	BinhluanFollows []BunCharBinhluanFollow `json:"binhluan_follows"`
}

type BunCharStreamLink struct {
	Link    string `json:"link"`
	Server  string `json:"server"`
	MatchID string `json:"match_id"`
}

type BunCharCommentaryLink struct {
	// Define if needed
}

type BunCharMatchData struct {
	Round struct {
		StageID  string `json:"stage_id"`
		GroupNum int    `json:"group_num"`
		RoundNum int    `json:"round_num"`
	} `json:"round"`
	Coverage struct {
		Mlive  int `json:"mlive"`
		Lineup int `json:"lineup"`
	} `json:"coverage"`
	SeasonID      string      `json:"season_id"`
	Environment   interface{} `json:"environment"` // Can be string or object
	CompetitionID string      `json:"competition_id"`
}

type BunCharLeague struct {
	ID         int     `json:"id"`
	CategoryID int     `json:"category_id"`
	Name       string  `json:"name"`
	Logo       string  `json:"logo"`
	Hot        int     `json:"hot"`
	Country    *string `json:"country"`
}

type BunCharCategory struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	IsHot       bool    `json:"is_hot"`
	Thumb       string  `json:"thumb"`
	SmallThumb  string  `json:"small_thumb"`
}

type BunCharTeam struct {
	ID         int    `json:"id"`
	CategoryID int    `json:"category_id"`
	Name       string `json:"name"`
	Logo       string `json:"logo"`
}

type BunCharBinhluanFollow struct {
	ID            int                 `json:"id"`
	UserID        int                 `json:"user_id"`
	MatchID       int                 `json:"match_id"`
	Type          string              `json:"type"`
	CommenterType int                 `json:"commenter_type"`
	Status        int                 `json:"status"`
	OrderNo       int                 `json:"order_no"`
	StartTime     string              `json:"start_time"`
	EndTime       *string             `json:"end_time"`
	Data          BunCharBinhluanData `json:"data"`
	User          BunCharUser         `json:"user"`
}

type BunCharBinhluanData struct {
	StreamLinks     interface{}             `json:"stream_links"` // Can be array or object
	CommentaryLinks []BunCharCommentaryLink `json:"commentary_links"`
}

type BunCharBinhluanStreamLink struct {
	FLV string `json:"flv"`
	HLS string `json:"hls"`
}

type BunCharUser struct {
	ID           int     `json:"id"`
	Fullname     string  `json:"fullname"`
	Description  *string `json:"description"`
	AvatarImg    string  `json:"avatar_img"`
	CoverImg     string  `json:"cover_img"`
	IsStreamming int     `json:"is_streamming"`
	IsHotgirl    bool    `json:"is_hotgirl"`
	Level        int     `json:"level"`
}

// Cache structures
type BunCharCacheItem struct {
	Data      interface{}
	Timestamp time.Time
}

// Global cache
var bunCharCache = make(map[string]BunCharCacheItem)
var bunCharCacheMutex = &sync.RWMutex{}

// Cache TTL (5 minutes)
const bunCharCacheTTL = 5 * time.Minute

// getBunCharFromCacheOrFetch retrieves data from cache or fetches it if not found/expired
func getBunCharFromCacheOrFetch(key string, fetchFunc func() (interface{}, error)) (interface{}, error) {
	// Check cache
	bunCharCacheMutex.RLock()
	item, found := bunCharCache[key]
	bunCharCacheMutex.RUnlock()

	// If found in cache and not expired
	if found && time.Since(item.Timestamp) < bunCharCacheTTL {
		return item.Data, nil
	}

	// If not in cache or expired, fetch new data
	data, err := fetchFunc()
	if err != nil {
		return nil, err
	}

	// Update cache
	bunCharCacheMutex.Lock()
	bunCharCache[key] = BunCharCacheItem{
		Data:      data,
		Timestamp: time.Now(),
	}
	bunCharCacheMutex.Unlock()

	return data, nil
}

// GetBunCharProvider returns the BunChar provider
func GetBunCharProvider() *classes.Provider {
	// Get configuration from environment variables
	providerID := constants.BUNCHA_ID
	providerName := constants.BUNCHA_NAME
	providerURL := services.GetProviderURL(constants.BUNCHA_PARAM, "/buncha")
	providerColor := constants.BUNCHA_COLOR
	providerImageURL := constants.BUNCHA_IMAGE_URL
	providerDesc := constants.BUNCHA_DESC

	// Create groups (only first 2: live and football)
	groups := getBunCharGroups()

	// Create sort items for remaining sports
	sorts := getBunCharSorts()

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)
	// Add related group to the list of groups
	*groups = append(*groups, *relatedGroup)

	return &classes.Provider{
		Id:          providerID,
		Url:         providerURL,
		Name:        providerName,
		Color:       &providerColor,
		Description: &providerDesc,
		Image: &interfaces.IImage{
			URL: providerImageURL,
		},
		Groups: groups,
		Sorts:  sorts,
		Notice: services.CreateStandardNotice(),
		Option: &classes.ProviderOption{
			SaveHistory:       ptrBoolBunChar(false),
			SaveSearchHistory: ptrBoolBunChar(false),
			SaveWishlist:      ptrBoolBunChar(false),
		},
	}
}

func ptrBoolBunChar(b bool) *bool       { return &b }
func ptrStringBunChar(s string) *string { return &s }
func ptrIntBunChar(i int) *int          { return &i }

// getBunCharGroups returns only first 2 groups for BunChar provider with embedded channels
// Other sports are now in sort items to reduce API calls
func getBunCharGroups() *[]classes.Group {
	groups := []classes.Group{}

	// Define group configurations (only first 2 sports)
	groupConfigs := []struct {
		ID   string
		Name string
	}{
		{"live", "🔴 Live"},
		{"football", "⚽ Bóng đá"},
	}

	// Create groups with embedded channels (limited to 10) and RemoteData for full access
	for _, config := range groupConfigs {
		group := classes.Group{
			ID:         config.ID,
			Name:       config.Name,
			Display:    classes.GroupDisplayHorizontal,
			GridNumber: ptrIntBunChar(2),
			RemoteData: &interfaces.IRemoteData{
				URL: fmt.Sprintf("%s/buncha/group/%s", getServerDomain(), config.ID),
			},
		}

		// Fetch channels for this group (with caching)
		channels, err := GetBunCharGroupChannels(config.ID)
		if err == nil {
			// Limit to first 10 channels for initial load
			maxChannels := 10
			if len(channels) > maxChannels {
				limitedChannels := channels[:maxChannels]
				group.Channels = limitedChannels
			} else {
				group.Channels = channels
			}
		}

		groups = append(groups, group)
	}

	return &groups
}

// getBunCharSorts returns sort items for remaining sports (from 3rd sport onwards)
func getBunCharSorts() *[]interfaces.ISortItem {
	serverDomain := getServerDomain()
	endpointPath := "buncha"

	// Define sort configurations for remaining sports
	sortConfigs := []struct {
		ID   string
		Name string
	}{
		{"hotgirl", "👄 Mỹ nữ"},
		{"badminton", "🏸 Cầu lông"},
		{"billiards", "🎱 Bida"},
		{"basketball", "🏀 Bóng rổ"},
		{"tennis", "🎾 Tennis"},
		{"volleyball", "🏐 Bóng chuyền"},
		{"esport", "🎮 Esport"},
		{"pingpong", "🏓 Bóng bàn"},
		{"boxing", "🥊 Võ thuật"},
	}

	var sorts []interfaces.ISortItem
	for _, config := range sortConfigs {
		sortURL := fmt.Sprintf("%s/%s?s=%s", serverDomain, endpointPath, config.ID)

		sortItem := interfaces.ISortItem{
			Type: interfaces.SortItemTypeRadio,
			Text: ptrStringBunChar(config.Name),
			URL:  ptrStringBunChar(sortURL),
		}

		sorts = append(sorts, sortItem)
	}

	return &sorts
}

// GetBunCharGroupChannels returns channels for a specific group
func GetBunCharGroupChannels(groupID string) ([]classes.Channel, error) {
	// Get matches for the group
	matches, err := fetchBunCharMatches(groupID)
	if err != nil {
		return nil, err
	}

	var channels []classes.Channel
	for _, match := range matches {
		channel := convertBunCharMatchToChannel(match)
		channels = append(channels, channel)
	}

	return channels, nil
}

// fetchBunCharMatches fetches matches for a specific group
func fetchBunCharMatches(groupID string) ([]BunCharMatch, error) {
	cacheKey := fmt.Sprintf("bunchar_%s", groupID)

	cachedData, err := getBunCharFromCacheOrFetch(cacheKey, func() (interface{}, error) {
		// Build API URL based on group ID
		apiURL := buildBunCharAPIURL(groupID)

		resp, err := http.Get(apiURL)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch BunChar matches for %s: %v", groupID, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("BunChar API returned status code: %d", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read BunChar response: %v", err)
		}

		var response BunCharResponse
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to parse BunChar response: %v", err)
		}

		return response.Data, nil
	})

	if err != nil {
		return nil, err
	}

	matches, ok := cachedData.([]BunCharMatch)
	if !ok {
		return nil, fmt.Errorf("invalid cached data type for BunChar matches")
	}

	return matches, nil
}

// buildBunCharAPIURL builds the API URL for different groups
func buildBunCharAPIURL(groupID string) string {
	baseURL := constants.BUNCHAR_API_URL

	// Get current time and 7 days later
	now := time.Now()
	startTime := now.Format("2006-01-02 15:04:05")
	endTime := now.AddDate(0, 0, 7).Format("2006-01-02 15:04:05")

	// Build query parameters
	params := url.Values{}
	params.Set("page", "1")
	params.Set("page_size", "20")
	params.Set("status", "100")
	params.Set("sort", "hot")
	params.Set("start_time", startTime)
	params.Set("end_time", endTime)
	params.Set("withfollow", "binhluan")

	switch groupID {
	case "live":
		params.Set("tab", "live")
	case "football":
		params.Set("category_id", "1")
	case "hotgirl":
		params.Set("tab", "live_girl")
	case "badminton":
		params.Set("category_id", "13")
	case "billiards":
		params.Set("category_id", "4")
	case "basketball":
		params.Set("category_id", "20")
	case "tennis":
		params.Set("category_id", "27")
	case "volleyball":
		params.Set("category_id", "50")
	case "esport":
		params.Set("category_id", "36")
	case "pingpong":
		params.Set("category_id", "43")
	case "boxing":
		params.Set("category_id", "2")
	}

	return baseURL + "?" + params.Encode()
}

// convertBunCharMatchToChannel converts a BunChar match to a Channel
func convertBunCharMatchToChannel(match BunCharMatch) classes.Channel {
	// Generate channel ID
	channelID := fmt.Sprintf("bunchar-%d", match.ID)

	// Create match title
	matchTitle := fmt.Sprintf("%s vs %s", match.HomeTeam.Name, match.AwayTeam.Name)

	// Create description with league and time
	matchTime, _ := time.Parse("2006-01-02 15:04:05", match.MatchTime)
	description := fmt.Sprintf("%s • %s", match.League.Name, matchTime.Format("15:04"))

	// Create labels - only labels, not in image
	var labels []interfaces.ILabelData

	// --- BLV (Commentator) label logic ---
	// Count unique, non-empty commentator fullnames
	blvNames := make([]string, 0)
	blvNameSet := make(map[string]struct{})
	for _, follow := range match.BinhluanFollows {
		name := follow.User.Fullname
		if name != "" {
			if _, exists := blvNameSet[name]; !exists {
				blvNames = append(blvNames, name)
				blvNameSet[name] = struct{}{}
			}
		}
	}
	blvCount := len(blvNames)
	if blvCount == 1 {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionBottomLeft,
			Text:      blvNames[0],
			Color:     "#0066CC",
			TextColor: "#FFFFFF",
		})
	} else if blvCount >= 2 {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionBottomLeft,
			Text:      fmt.Sprintf("%d BLV", blvCount),
			Color:     "#0066CC",
			TextColor: "#FFFFFF",
		})
	}

	// Add Live label if status == 1
	if match.Status == 1 {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionTopLeft,
			Text:      "● Live",
			Color:     "#FF0000", // Red
			TextColor: "#FFFFFF", // White
		})
	}

	// Add Hot label if hot == 1
	if match.Hot == 1 {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionTopRight,
			Text:      "🔥 Hot",
			Color:     "#FF8C00", // Orange
			TextColor: "#FFFFFF", // White
		})
	}

	// Add Minute label if minute is not null and != 0
	if match.Minute != nil && *match.Minute != "" && *match.Minute != "0" {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionCenter,
			Text:      *match.Minute,
			Color:     "#0066CC", // Blue
			TextColor: "#FFFFFF", // White
		})
	}

	// Add Score label if both scores are not null
	if match.HomeScore != nil && match.AwayScore != nil {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionCenter,
			Text:      fmt.Sprintf("%d - %d", *match.HomeScore, *match.AwayScore),
			Color:     "#4CAF50", // Green
			TextColor: "#FFFFFF", // White
		})
	}

	// Generate image for the channel
	imageURL := generateBunCharChannelImage(match)

	// Create sources and streams
	var sources []classes.Source
	source := classes.Source{
		ID:   fmt.Sprintf("bunchar-source-%d", match.ID),
		Name: "Bún chả TV",
	}

	// Create content
	content := classes.Content{
		ID:   fmt.Sprintf("bunchar-content-%d", match.ID),
		Name: matchTitle,
	}

	// Create streams from binhluan_follows
	var streams []classes.Stream
	for _, follow := range match.BinhluanFollows {
		// Create stream for each commentator
		stream := classes.Stream{
			ID:   fmt.Sprintf("bunchar-stream-%d", follow.ID),
			Name: follow.User.Fullname,
		}

		// Create stream links directly (no remote data needed)
		var streamLinks []classes.StreamLink

		requestHeader := addRequestHeaders()

		// Handle different stream_links formats
		if follow.Data.StreamLinks != nil {
			// Try to parse as array first
			if streamLinksArray, ok := follow.Data.StreamLinks.([]interface{}); ok {
				for i, item := range streamLinksArray {
					if streamLinkMap, ok := item.(map[string]interface{}); ok {
						// Add HLS link if available
						if hls, exists := streamLinkMap["hls"]; exists && hls != nil {
							if hlsStr, ok := hls.(string); ok && hlsStr != "" {
								hlsLink := classes.StreamLink{
									ID:             fmt.Sprintf("bunchar-hls-%d-%d", follow.ID, i),
									Name:           "HLS",
									Type:           classes.StreamLinkTypeHLS,
									Default:        true,
									URL:            hlsStr,
									RequestHeaders: requestHeader,
								}
								streamLinks = append(streamLinks, hlsLink)
							}
						}

						// Add FLV link if available
						if flv, exists := streamLinkMap["flv"]; exists && flv != nil {
							if flvStr, ok := flv.(string); ok && flvStr != "" {
								flvLink := classes.StreamLink{
									ID:             fmt.Sprintf("bunchar-flv-%d-%d", follow.ID, i),
									Name:           "FLV",
									Type:           classes.StreamLinkTypeHLS,
									Default:        len(streamLinks) == 0, // Default if no HLS
									URL:            flvStr,
									RequestHeaders: requestHeader,
								}
								streamLinks = append(streamLinks, flvLink)
							}
						}
					}
				}
			} else if streamLinkMap, ok := follow.Data.StreamLinks.(map[string]interface{}); ok {
				// Handle as single object
				// Add HLS link if available
				if hls, exists := streamLinkMap["hls"]; exists && hls != nil {
					if hlsStr, ok := hls.(string); ok && hlsStr != "" {
						hlsLink := classes.StreamLink{
							ID:             fmt.Sprintf("bunchar-hls-%d", follow.ID),
							Name:           "HLS",
							Type:           classes.StreamLinkTypeHLS,
							Default:        true,
							URL:            hlsStr,
							RequestHeaders: requestHeader,
						}
						streamLinks = append(streamLinks, hlsLink)
					}
				}

				// Add FLV link if available
				if flv, exists := streamLinkMap["flv"]; exists && flv != nil {
					if flvStr, ok := flv.(string); ok && flvStr != "" {
						flvLink := classes.StreamLink{
							ID:             fmt.Sprintf("bunchar-flv-%d", follow.ID),
							Name:           "FLV",
							Type:           classes.StreamLinkTypeHLS,
							Default:        len(streamLinks) == 0, // Default if no HLS
							URL:            flvStr,
							RequestHeaders: requestHeader,
						}
						streamLinks = append(streamLinks, flvLink)
					}
				}
			}
		}

		stream.StreamLinks = streamLinks
		streams = append(streams, stream)
	}

	// If no streams from binhluan_follows, check direct stream_links
	if len(streams) == 0 && len(match.StreamLinks) > 0 {
		stream := classes.Stream{
			ID:   fmt.Sprintf("bunchar-stream-direct-%d", match.ID),
			Name: "Direct Stream",
		}

		var streamLinks []classes.StreamLink
		for i, streamLink := range match.StreamLinks {
			link := classes.StreamLink{
				ID:      fmt.Sprintf("bunchar-direct-%d-%d", match.ID, i),
				Name:    streamLink.Server,
				Type:    classes.StreamLinkTypeHLS,
				Default: i == 0,
				URL:     streamLink.Link,
			}
			streamLinks = append(streamLinks, link)
		}

		stream.StreamLinks = streamLinks
		streams = append(streams, stream)
	}

	content.Streams = streams
	source.Contents = []classes.Content{content}
	sources = append(sources, source)

	return classes.Channel{
		ID:          channelID,
		Name:        matchTitle,
		Description: &description,
		Labels:      labels,
		Image: &interfaces.IImage{
			URL:     imageURL,
			Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
			Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
			Width:   services.IntPtr(640),
			Height:  services.IntPtr(480),
		},
		Type:    classes.ChannelTypeSingle,
		Display: classes.ChannelDisplayThumbnailOnly,
		Sources: sources,
	}
}

func addRequestHeaders() []interfaces.IRequestHeaderRow {
	return []interfaces.IRequestHeaderRow{
		{
			Key:   "Referer",
			Value: constants.BUNCHAR_REFERER,
		},
	}
}

// generateBunCharChannelImage generates an image URL for the BunChar channel
func generateBunCharChannelImage(match BunCharMatch) string {
	// Parse match time - handle format with microseconds and Z timezone
	matchTime, err := time.Parse("2006-01-02T15:04:05.000000Z", match.MatchTime)
	if err != nil {
		// Fallback to simpler format without microseconds
		matchTime, _ = time.Parse("2006-01-02T15:04:05Z", match.MatchTime)
	}

	// Convert to GMT+7
	gmt7Time := matchTime.Add(7 * time.Hour)

	// Format date as DD/MM
	dateStr := gmt7Time.Format("02/01")

	// Generate image using the image service
	return services.GenerateChannelImage(
		"buncha",
		match.League.Name,
		match.HomeTeam.Name,
		match.HomeTeam.Logo,
		match.AwayTeam.Name,
		match.AwayTeam.Logo,
		gmt7Time,
		&dateStr,
	)
}

// Helper function to get server domain
func getServerDomain() string {
	return services.GetServerDomain()
}
