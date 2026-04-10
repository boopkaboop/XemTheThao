package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/classes_result"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

type KhandaiaMatch struct {
	Team1Score     *int    `json:"team_1_score"`
	IsHot          bool    `json:"is_hot"`
	Team2Score     *int    `json:"team_2_score"`
	StreamKey      string  `json:"stream_key"`
	Team1          string  `json:"team_1"`
	League         string  `json:"league"`
	SourceLive     *string `json:"source_live"`
	Title          string  `json:"title"`
	Desc           string  `json:"desc"`
	LiveIntegrated bool    `json:"live_integrated"`
	Team2          string  `json:"team_2"`
	BLV            *string `json:"blv"`
	Tags           *string `json:"tags"`
	Team1Logo      string  `json:"team_1_logo"`
	StartDate      string  `json:"start_date"`
	ID             string  `json:"id"`
	Team2Logo      string  `json:"team_2_logo"`
	IsTop          bool    `json:"is_top"`
	CreatedAt      string  `json:"created_at"`
	IsLive         bool    `json:"is_live"`
	UpdatedAt      string  `json:"updated_at"`
}

type KhandaiaResponse struct {
	Data  []KhandaiaMatch `json:"data"`
	Total int             `json:"total"`
}

type KhandaiaLiveData struct {
	HD1    *string `json:"hd_1"`
	SD1    *string `json:"sd_1"`
	HD2    *string `json:"hd_2"`
	SD2    *string `json:"sd_2"`
	HD3    *string `json:"hd_3"`
	SD3    *string `json:"sd_3"`
	Source *string `json:"source"`
}

var (
	khandaiaCacheMutex     sync.RWMutex
	khandaiaCacheTime      time.Time
	khandaiaCachedProvider *classes.Provider
)

func GetKhandaiaProvider() *classes.Provider {
	khandaiaCacheMutex.RLock()
	if time.Since(khandaiaCacheTime) < 5*time.Minute && khandaiaCachedProvider != nil {
		defer khandaiaCacheMutex.RUnlock()
		return khandaiaCachedProvider
	}
	khandaiaCacheMutex.RUnlock()

	khandaiaCacheMutex.Lock()
	defer khandaiaCacheMutex.Unlock()

	// Double-check after acquiring write lock
	if time.Since(khandaiaCacheTime) < 30*time.Minute && khandaiaCachedProvider != nil {
		return khandaiaCachedProvider
	}

	provider := generateKhandaiaProvider()
	khandaiaCachedProvider = provider
	khandaiaCacheTime = time.Now()

	return provider
}

// fetchKhandaiaHotChannels fetches channels for "Tâm điểm" group with specific criteria
func fetchKhandaiaHotChannels() ([]classes.Channel, error) {
	// Request body for "Tâm điểm" group
	requestBody := map[string]interface{}{
		"limit":     9,
		"page":      1,
		"order_asc": "start_date",
		"queries": []map[string]interface{}{
			{
				"field": "is_top",
				"type":  "equal",
				"value": true,
			},
			{
				"field": "blv",
				"type":  "not_equal",
				"value": nil,
			},
		},
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Printf("[Khandaia Hot] Error marshaling request body: %v\n", err)
		return nil, err
	}

	resp, err := http.Post(constants.KHANDAIA_API_URL, "application/json", strings.NewReader(string(jsonBody)))
	if err != nil {
		fmt.Printf("[Khandaia Hot] Error fetching matches: %v\n", err)
		return nil, err
	}
	defer resp.Body.Close()

	fmt.Printf("[Khandaia Hot] API response status: %d\n", resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("[Khandaia Hot] Error reading response body: %v\n", err)
		return nil, err
	}

	var matches []KhandaiaMatch
	var response KhandaiaResponse
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("[Khandaia Hot] Error parsing response: %v\n", err)
		return nil, err
	}
	matches = response.Data
	fmt.Printf("[Khandaia Hot] Successfully parsed %d matches\n", len(matches))

	// Sort matches: is_top first, then by is_live, then by start_date
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].IsTop != matches[j].IsTop {
			return matches[i].IsTop
		}
		if matches[i].IsLive != matches[j].IsLive {
			return matches[i].IsLive
		}
		return matches[i].StartDate < matches[j].StartDate
	})

	// Convert matches to channels
	var channels []classes.Channel
	for _, match := range matches {
		// Create labels
		var labels []interfaces.ILabelData

		// Live label
		if match.IsLive {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionTopLeft,
				Text:      "● Live",
				Color:     "#ff0000",
				TextColor: "#ffffff",
			})
		}

		// Hot label
		if match.IsHot {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionTopRight,
				Text:      "🔥 Hot",
				Color:     "#ff6600",
				TextColor: "#ffffff",
			})
		}

		// Score label
		if match.IsLive && match.Team1Score != nil && match.Team2Score != nil {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionCenter,
				Text:      fmt.Sprintf("%d - %d", *match.Team1Score, *match.Team2Score),
				Color:     "#28a745",
				TextColor: "#ffffff",
			})
		}

		// BLV label
		if match.BLV != nil && *match.BLV != "" {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionBottomLeft,
				Text:      *match.BLV,
				Color:     "#007bff",
				TextColor: "#ffffff",
			})
		}

		// Generate dynamic image using the image service
		imageURL := generateKhandaiaImageURL(match)

		// Create channel with proper hierarchy: Channel -> Source -> Content -> Stream
		remoteDataURL := fmt.Sprintf("%s/khandaia/stream/%s", services.GetServerDomain(), match.ID)

		streamName := "Live"
		if match.BLV != nil && *match.BLV != "" {
			streamName = *match.BLV
		}
		// Create stream with remote data
		stream := classes.Stream{
			ID:         match.ID + "_stream",
			Name:       streamName,
			RemoteData: &interfaces.IRemoteData{URL: remoteDataURL},
		}

		// Create content containing the stream
		content := classes.Content{
			ID:      match.ID + "_content",
			Name:    match.Title,
			Streams: []classes.Stream{stream},
		}

		// Create source containing the content
		source := classes.Source{
			ID:       match.ID + "_source",
			Name:     "Khán Đài A",
			Contents: []classes.Content{content},
		}

		channel := classes.Channel{
			ID:          match.ID,
			Name:        match.Title,
			Description: fmt.Sprintf("%s - %s", match.League, match.Desc),
			Image: &interfaces.IImage{
				URL:     imageURL,
				Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
				Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
				Width:   services.IntPtr(640),
				Height:  services.IntPtr(480),
			},
			Labels:  labels,
			Type:    classes.ChannelTypeSingle,
			Display: classes.ChannelDisplayThumbnailOnly,
			Sources: []classes.Source{source},
		}

		channels = append(channels, channel)
	}

	return channels, nil
}

func generateKhandaiaProvider() *classes.Provider {
	// Create groups
	var groups []classes.Group

	providerImageURL := services.ResolveImageURL(constants.KHANDAI_IMAGE_URL)

	// Create "Tâm điểm" group
	hotGroup := classes.Group{
		ID:         "is_hot",
		Name:       "Tâm điểm",
		Display:    classes.GroupDisplayVertical,
		GridNumber: services.IntPtr(2),
		RemoteData: &interfaces.IRemoteData{
			URL: fmt.Sprintf("%s/khandaia/group/is_hot", services.GetServerDomain()),
		},
	}

	// Fetch channels for "Tâm điểm" group
	hotChannels, err := fetchKhandaiaHotChannels()
	if err == nil {
		// Add channels to hot group (limited to 9)
		if len(hotChannels) > 9 {
			hotGroup.Channels = hotChannels[:9]
		} else {
			hotGroup.Channels = hotChannels
		}
	}

	groups = append(groups, hotGroup)

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(constants.KHANDAI_ID)
	// Add related group to the list of groups
	groups = append(groups, *relatedGroup)

	// Create provider
	return &classes.Provider{
		Id:          constants.KHANDAI_ID,
		Name:        constants.KHANDAI_NAME,
		Url:         services.GetProviderURL(constants.KHANDAI_PARAM, "/khandaia"),
		Color:       services.StringPtr(constants.KHANDAI_COLOR),
		Description: services.StringPtr(constants.KHANDAI_DESC),
		Image:       &interfaces.IImage{URL: providerImageURL},
		Groups:      &groups,
		Notice:      services.CreateStandardNotice(),
		Option: &classes.ProviderOption{
			SaveHistory:       services.BoolPtr(false),
			SaveSearchHistory: services.BoolPtr(false),
			SaveWishlist:      services.BoolPtr(false),
		},
	}
}

func generateKhandaiaImageURL(match KhandaiaMatch) string {
	// Parse start time
	matchTime, err := time.Parse("2006-01-02T15:04:05", match.StartDate)
	if err != nil {
		matchTime, err = time.Parse("2006-01-02 15:04:05", match.StartDate)
		if err != nil {
			matchTime = time.Now()
		}
	}

	gmt7Time := matchTime.Add(7 * time.Hour)

	// Generate image using the service
	// Format date as DD/MM
	dateStr := gmt7Time.Format("02/01")

	return services.GenerateChannelImage(
		"khandaia",
		match.League,
		match.Team1,
		match.Team1Logo,
		match.Team2,
		match.Team2Logo,
		gmt7Time,
		&dateStr,
	)
}

func createEmptyKhandaiaProvider() *classes.Provider {
	emptyGroups := make([]classes.Group, 0) // Explicitly create empty slice
	providerImageURL := services.ResolveImageURL(constants.KHANDAI_IMAGE_URL)
	return &classes.Provider{
		Id:          constants.KHANDAI_ID,
		Name:        constants.KHANDAI_NAME,
		Url:         services.GetProviderURL(constants.KHANDAI_PARAM, "/khandaia"),
		Color:       services.StringPtr(constants.KHANDAI_COLOR),
		Description: services.StringPtr(constants.KHANDAI_DESC),
		Image:       &interfaces.IImage{URL: providerImageURL},
		Groups:      &emptyGroups,
		Option: &classes.ProviderOption{
			SaveHistory:       services.BoolPtr(false),
			SaveSearchHistory: services.BoolPtr(false),
			SaveWishlist:      services.BoolPtr(false),
		},
	}
}

// GetKhandaiaGroupChannels returns channels for Khandaia groups with limit 18
func GetKhandaiaGroupChannels(groupID string) (*classes_result.RemoteGroupResult, error) {
	var requestBody map[string]interface{}

	// Different request bodies based on group ID
	if groupID == "is_hot" {
		// Request body for "Tâm điểm" group
		requestBody = map[string]interface{}{
			"limit":     18,
			"page":      1,
			"order_asc": "start_date",
			"queries": []map[string]interface{}{
				{
					"field": "is_top",
					"type":  "equal",
					"value": true,
				},
				{
					"field": "blv",
					"type":  "not_equal",
					"value": nil,
				},
			},
		}
	} else {
		// Only "is_hot" group is supported now
		return nil, fmt.Errorf("unsupported group ID: %s", groupID)
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request body: %v", err)
	}

	resp, err := http.Post(constants.KHANDAIA_API_URL, "application/json", strings.NewReader(string(jsonBody)))
	if err != nil {
		return nil, fmt.Errorf("error fetching matches: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	var matches []KhandaiaMatch
	var response KhandaiaResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("error parsing response: %v", err)
	}
	matches = response.Data

	// Sort matches: is_top first, then by is_live, then by start_date
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].IsTop != matches[j].IsTop {
			return matches[i].IsTop
		}
		if matches[i].IsLive != matches[j].IsLive {
			return matches[i].IsLive
		}
		return matches[i].StartDate < matches[j].StartDate
	})

	// Convert matches to channels
	var channels []classes.Channel
	for _, match := range matches {
		// Create labels
		var labels []interfaces.ILabelData

		// Live label
		if match.IsLive {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionTopLeft,
				Text:      "● Live",
				Color:     "#ff0000",
				TextColor: "#ffffff",
			})
		}

		// Hot label
		if match.IsHot {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionTopRight,
				Text:      "🔥 Hot",
				Color:     "#ff6600",
				TextColor: "#ffffff",
			})
		}

		// Score label
		if match.IsLive && match.Team1Score != nil && match.Team2Score != nil {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionCenter,
				Text:      fmt.Sprintf("%d - %d", *match.Team1Score, *match.Team2Score),
				Color:     "#28a745",
				TextColor: "#ffffff",
			})
		}

		// BLV label
		if match.BLV != nil && *match.BLV != "" {
			labels = append(labels, interfaces.ILabelData{
				Position:  interfaces.PositionBottomLeft,
				Text:      *match.BLV,
				Color:     "#007bff",
				TextColor: "#ffffff",
			})
		}

		// Generate dynamic image using the image service
		imageURL := generateKhandaiaImageURL(match)

		// Create channel with proper hierarchy: Channel -> Source -> Content -> Stream
		remoteDataURL := fmt.Sprintf("%s/khandaia/stream/%s", services.GetServerDomain(), match.ID)

		streamName := "Live"
		if match.BLV != nil && *match.BLV != "" {
			streamName = *match.BLV
		}
		// Create stream with remote data
		stream := classes.Stream{
			ID:         match.ID + "_stream",
			Name:       streamName,
			RemoteData: &interfaces.IRemoteData{URL: remoteDataURL},
		}

		// Create content containing the stream
		content := classes.Content{
			ID:      match.ID + "_content",
			Name:    match.Title,
			Streams: []classes.Stream{stream},
		}

		// Create source containing the content
		source := classes.Source{
			ID:       match.ID + "_source",
			Name:     "Khán đài A",
			Contents: []classes.Content{content},
		}

		channel := classes.Channel{
			ID:          match.ID,
			Name:        match.Title,
			Description: fmt.Sprintf("%s - %s", match.League, match.Desc),
			Image: &interfaces.IImage{
				URL:     imageURL,
				Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
				Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
				Width:   services.IntPtr(640),
				Height:  services.IntPtr(480),
			},
			Labels:  labels,
			Type:    classes.ChannelTypeSingle,
			Display: classes.ChannelDisplayThumbnailOnly,
			Sources: []classes.Source{source},
		}

		channels = append(channels, channel)
	}

	return &classes_result.RemoteGroupResult{
		Channels: channels,
	}, nil
}

func GetKhandaiaStreamLinks(matchID string) (*classes_result.RemoteStreamResult, error) {
	apiURL := fmt.Sprintf(constants.KHANDAIA_API_STREAM_DATA, matchID)
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch stream data: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	var liveData KhandaiaLiveData
	if err := json.Unmarshal(body, &liveData); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	var streamLinks []classes.StreamLink

	// Add HD streams first (preferred)
	if liveData.HD1 != nil && *liveData.HD1 != "" {
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "hd1",
			Name:    "HD 1",
			Type:    classes.StreamLinkTypeHLS,
			Default: true,
			URL:     *liveData.HD1,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf(constants.KHANDAIA_REFERER, matchID),
				},
			},
		})
	}

	if liveData.HD2 != nil && *liveData.HD2 != "" {
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "hd2",
			Name:    "HD 2",
			Type:    classes.StreamLinkTypeHLS,
			Default: len(streamLinks) == 0,
			URL:     *liveData.HD2,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf(constants.KHANDAIA_REFERER, matchID),
				},
			},
		})
	}

	if liveData.HD3 != nil && *liveData.HD3 != "" {
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "hd3",
			Name:    "HD 3",
			Type:    classes.StreamLinkTypeHLS,
			Default: len(streamLinks) == 0,
			URL:     *liveData.HD3,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf(constants.KHANDAIA_REFERER, matchID),
				},
			},
		})
	}

	// Add SD streams
	if liveData.SD1 != nil && *liveData.SD1 != "" {
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "sd1",
			Name:    "SD 1",
			Type:    classes.StreamLinkTypeHLS,
			Default: len(streamLinks) == 0,
			URL:     *liveData.SD1,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf(constants.KHANDAIA_REFERER, matchID),
				},
			},
		})
	}

	if liveData.SD2 != nil && *liveData.SD2 != "" {
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "sd2",
			Name:    "SD 2",
			Type:    classes.StreamLinkTypeHLS,
			Default: len(streamLinks) == 0,
			URL:     *liveData.SD2,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf(constants.KHANDAIA_REFERER, matchID),
				},
			},
		})
	}

	if liveData.SD3 != nil && *liveData.SD3 != "" {
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "sd3",
			Name:    "SD 3",
			Type:    classes.StreamLinkTypeHLS,
			Default: len(streamLinks) == 0,
			URL:     *liveData.SD3,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf(constants.KHANDAIA_REFERER, matchID),
				},
			},
		})
	}

	// Add source stream if available
	if liveData.Source != nil && *liveData.Source != "" {
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "source",
			Name:    "Source",
			Type:    classes.StreamLinkTypeHLS,
			Default: len(streamLinks) == 0,
			URL:     *liveData.Source,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf(constants.KHANDAIA_REFERER, matchID),
				},
			},
		})
	}

	if len(streamLinks) == 0 {
		return nil, fmt.Errorf("no streams available")
	}

	return &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}, nil
}

// Get Comment for each Streamlink
func GetKhandaiACommonComment(matchID string) *classes.Comment {
	return &classes.Comment{
		Name: "Chung",
		URL:  constants.KHANDAIA_ROOM_CHAT_URL,
	}
}

func GetKhandaiAMatchComment(matchID string) *classes.Comment {
	return &classes.Comment{
		Name: "Trận đấu",
		URL:  fmt.Sprintf(constants.KHANDAIA_MATCH_CHAT_URL, matchID),
	}
}
