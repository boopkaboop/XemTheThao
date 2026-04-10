package providers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/classes_result"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

// Ga Vang TV API structures based on gavang_api.txt
type GaVangMatchesRequest struct {
	Limit    int                  `json:"limit"`
	Page     int                  `json:"page"`
	OrderAsc string               `json:"order_asc"`
	Queries  []GaVangMatchesQuery `json:"queries"`
}

type GaVangMatchesQuery struct {
	Field string      `json:"field"`
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

type GaVangMatchesResponse struct {
	Data  []GaVangMatch `json:"data"`
	Total int           `json:"total"`
}

type GaVangMatch struct {
	Team1Score     *int   `json:"team_1_score"`
	IsHot          bool   `json:"is_hot"`
	Team2Score     *int   `json:"team_2_score"`
	StreamKey      string `json:"stream_key"`
	Team1          string `json:"team_1"`
	League         string `json:"league"`
	SourceLive     string `json:"source_live,omitempty"`
	Title          string `json:"title"`
	Desc           string `json:"desc"`
	LiveIntegrated bool   `json:"live_integrated"`
	Team2          string `json:"team_2"`
	Blv            string `json:"blv,omitempty"`
	Tags           string `json:"tags,omitempty"`
	Team1Logo      string `json:"team_1_logo"`
	StartDate      string `json:"start_date"`
	ID             string `json:"id"`
	Team2Logo      string `json:"team_2_logo"`
	IsTop          bool   `json:"is_top"`
	CreatedAt      string `json:"created_at"`
	IsLive         bool   `json:"is_live"`
	UpdatedAt      string `json:"updated_at"`
}

type GaVangStreamResponse struct {
	Type   string `json:"type,omitempty"`
	HD1    string `json:"hd_1,omitempty"`
	SD1    string `json:"sd_1,omitempty"`
	HD2    string `json:"hd_2,omitempty"`
	SD2    string `json:"sd_2,omitempty"`
	HD3    string `json:"hd_3,omitempty"`
	SD3    string `json:"sd_3,omitempty"`
	Source string `json:"source,omitempty"`
}

// GetGaVangProvider returns the Ga Vang TV provider
func GetGaVangProvider() *classes.Provider {
	providerID := constants.GAVANG_ID
	providerName := constants.GAVANG_NAME
	providerURL := services.GetProviderURL(constants.GAVANG_PARAM, "/gavang")
	providerColor := constants.GAVANG_COLOR
	providerImageURL := services.ResolveImageURL(constants.GAVANG_IMAGE_URL)
	providerDesc := constants.GAVANG_DESC

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)

	// Create hot matches group
	hotChannels, err := getGaVangHotChannels()
	if err != nil {
		// If there's an error, return a basic provider without hot channels
		return &classes.Provider{
			Id:          providerID,
			Url:         providerURL,
			Name:        providerName,
			Color:       &providerColor,
			Description: &providerDesc,
			Image: &interfaces.IImage{
				URL: providerImageURL,
			},
			Groups: &[]classes.Group{*relatedGroup},
			Notice: services.CreateStandardNotice(),
			Option: &classes.ProviderOption{
				SaveHistory:       services.BoolPtr(false),
				SaveSearchHistory: services.BoolPtr(false),
				SaveWishlist:      services.BoolPtr(false),
			},
		}
	}

	// Create Hot group
	hotGroup := classes.Group{
		ID:       "gavang-hot",
		Name:     "Trận cầu tâm điểm",
		Display:  classes.GroupDisplayVertical,
		Channels: *hotChannels,
	}

	// Create groups array with hot group and related providers group
	groups := []classes.Group{hotGroup, *relatedGroup}

	return &classes.Provider{
		Id:          providerID,
		Url:         providerURL,
		Name:        providerName,
		Color:       &providerColor,
		Description: &providerDesc,
		Image: &interfaces.IImage{
			URL: providerImageURL,
		},
		Groups: &groups,
		Notice: services.CreateStandardNotice(),
		Option: &classes.ProviderOption{
			SaveHistory:       services.BoolPtr(false),
			SaveSearchHistory: services.BoolPtr(false),
			SaveWishlist:      services.BoolPtr(false),
		},
	}
}

// getGaVangHotChannels fetches and converts Ga Vang hot matches to channels
func getGaVangHotChannels() (*[]classes.Channel, error) {
	// Fetch hot matches
	matches, err := fetchGaVangMatches()
	if err != nil {
		return nil, err
	}

	// Convert matches to channels
	var channels []classes.Channel

	// Sort matches to put is_top=true matches first
	var topMatches []GaVangMatch
	var regularMatches []GaVangMatch

	for _, match := range matches.Data {
		if match.IsTop {
			topMatches = append(topMatches, match)
		} else {
			regularMatches = append(regularMatches, match)
		}
	}

	// Process top matches first
	for _, match := range topMatches {
		channel := convertGaVangMatchToChannel(match)
		channels = append(channels, channel)
	}

	// Then process regular matches
	for _, match := range regularMatches {
		channel := convertGaVangMatchToChannel(match)
		channels = append(channels, channel)
	}

	return &channels, nil
}

// fetchGaVangMatches fetches matches from Ga Vang API
func fetchGaVangMatches() (*GaVangMatchesResponse, error) {
	// Create request body
	//currentTime := time.Now().Add(-11 * time.Hour).Format("2006-01-02T15:04:05.000")

	requestBody := GaVangMatchesRequest{
		Limit:    12,
		Page:     1,
		OrderAsc: "start_date",
		Queries: []GaVangMatchesQuery{
			{
				Field: "is_top",
				Type:  "equal",
				Value: true,
			},
			{
				Field: "blv",
				Type:  "not_equal",
				Value: nil,
			},
			{
				Field: "desc",
				Type:  "equal",
				Value: "FOOTBALL",
			},
		},
	}

	// Convert request to JSON
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %v", err)
	}

	// Create request
	req, err := http.NewRequest("POST", constants.GAVANG_API_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// Parse response
	var response GaVangMatchesResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return &response, nil
}

// convertGaVangMatchToChannel converts a Ga Vang match to a Channel
func convertGaVangMatchToChannel(match GaVangMatch) classes.Channel {
	// Create channel
	channel := classes.Channel{
		ID:      fmt.Sprintf("gavang-%s", match.ID),
		Name:    match.Title,
		Type:    classes.ChannelTypeSingle,
		Display: classes.ChannelDisplayThumbnailOnly,
	}

	// Create labels
	var labels []interfaces.ILabelData

	// Add Live label if match is live
	if match.IsLive {
		liveLabel := interfaces.ILabelData{
			Text:      "● Live",
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#FF0000"),
			Position:  interfaces.PositionTopRight,
		}
		labels = append(labels, liveLabel)
	}

	// Add Hot label if match is hot
	if match.IsHot {
		hotLabel := interfaces.ILabelData{
			Text:      "🔥 Hot",
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#FFA500"),
			Position:  interfaces.PositionTopLeft,
		}
		labels = append(labels, hotLabel)
	}

	// Add Score label if scores are available
	if match.IsLive && match.Team1Score != nil && match.Team2Score != nil {
		scoreLabel := interfaces.ILabelData{
			Text:      fmt.Sprintf("%d - %d", *match.Team1Score, *match.Team2Score),
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#9e5002"),
			Position:  interfaces.PositionCenter,
		}
		labels = append(labels, scoreLabel)
	}

	// Add BLV label if available
	if match.Blv != "" {
		blvLabel := interfaces.ILabelData{
			Text:      match.Blv,
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#7d5e3e"),
			Position:  interfaces.PositionBottomLeft,
		}
		labels = append(labels, blvLabel)
	}

	// Set labels
	channel.Labels = labels

	// Set image
	channel.Image = &interfaces.IImage{
		URL:     generateGaVangChannelImage(match),
		Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
		Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
		Width:   services.IntPtr(640),
		Height:  services.IntPtr(480),
	}

	// Create channel with proper hierarchy: Channel -> Source -> Content -> Stream
	remoteDataURL := fmt.Sprintf("%s/gavang/stream/%s", services.GetServerDomain(), match.ID)

	streamName := "Live"
	if match.Blv != "" {
		streamName = match.Blv
	}
	// Create stream with remote data
	stream := classes.Stream{
		ID:         match.ID + "_stream",
		Name:       streamName,
		RemoteData: &interfaces.IRemoteData{URL: remoteDataURL},
	}

	// Create source with content and remote data
	source := classes.Source{
		ID:   fmt.Sprintf("gavang-source-%s", match.ID),
		Name: "Gà Vàng TV",
	}

	// Create content with remote data
	content := classes.Content{
		ID:      fmt.Sprintf("gavang-content-%s", match.ID),
		Name:    match.Title,
		Streams: []classes.Stream{stream},
	}

	// Add content to source
	source.Contents = []classes.Content{content}

	// Add source to channel
	channel.Sources = []classes.Source{source}

	return channel
}

// generateGaVangChannelImage generates an image URL for the Ga Vang channel
func generateGaVangChannelImage(match GaVangMatch) string {
	// Parse match time
	matchTime, err := time.Parse("2006-01-02T15:04:05", match.StartDate)
	if err != nil {
		matchTime = time.Now() // Use current time as fallback
	}

	// Convert to GMT+7
	gmt7Time := matchTime.Add(7 * time.Hour)

	// Format date as DD/MM
	dateStr := gmt7Time.Format("02/01")

	// Use our image generation service
	return services.GenerateChannelImage(
		"gavang",
		match.League,
		match.Team1,
		match.Team1Logo,
		match.Team2,
		match.Team2Logo,
		gmt7Time,
		&dateStr,
	)
}

// GetGaVangStreamLinks returns stream links for a specific match ID
func GetGaVangStreamLinks(matchID string) (*classes_result.RemoteStreamResult, error) {
	// Fetch stream links
	streamData, err := fetchGaVangStreamData(matchID)
	if err != nil {
		return nil, err
	}

	// Create stream links
	var streamLinks []classes.StreamLink

	// Add HD links
	if streamData.HD1 != "" {
		hdLink := classes.StreamLink{
			ID:      fmt.Sprintf("gavang-hd1-%s", matchID),
			Name:    "HD 1",
			Type:    classes.StreamLinkTypeHLS,
			Default: true,
			URL:     streamData.HD1,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf("%s%s", constants.GAVANG_REFERER, matchID),
				},
			},
		}
		streamLinks = append(streamLinks, hdLink)
	}

	if streamData.HD2 != "" {
		hdLink := classes.StreamLink{
			ID:      fmt.Sprintf("gavang-hd2-%s", matchID),
			Name:    "HD 2",
			Type:    classes.StreamLinkTypeHLS,
			Default: streamData.HD1 == "",
			URL:     streamData.HD2,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf("%s%s", constants.GAVANG_REFERER, matchID),
				},
			},
		}
		streamLinks = append(streamLinks, hdLink)
	}

	if streamData.HD3 != "" {
		hdLink := classes.StreamLink{
			ID:      fmt.Sprintf("gavang-hd3-%s", matchID),
			Name:    "HD 3",
			Type:    classes.StreamLinkTypeHLS,
			Default: streamData.HD1 == "" && streamData.HD2 == "",
			URL:     streamData.HD3,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf("%s%s", constants.GAVANG_REFERER, matchID),
				},
			},
		}
		streamLinks = append(streamLinks, hdLink)
	}

	// Add SD links
	if streamData.SD1 != "" {
		sdLink := classes.StreamLink{
			ID:      fmt.Sprintf("gavang-sd1-%s", matchID),
			Name:    "SD 1",
			Type:    classes.StreamLinkTypeHLS,
			Default: streamData.HD1 == "" && streamData.HD2 == "" && streamData.HD3 == "",
			URL:     streamData.SD1,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf("%s%s", constants.GAVANG_REFERER, matchID),
				},
			},
		}
		streamLinks = append(streamLinks, sdLink)
	}

	if streamData.SD2 != "" {
		sdLink := classes.StreamLink{
			ID:      fmt.Sprintf("gavang-sd2-%s", matchID),
			Name:    "SD 2",
			Type:    classes.StreamLinkTypeHLS,
			Default: streamData.HD1 == "" && streamData.HD2 == "" && streamData.HD3 == "" && streamData.SD1 == "",
			URL:     streamData.SD2,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf("%s%s", constants.GAVANG_REFERER, matchID),
				},
			},
		}
		streamLinks = append(streamLinks, sdLink)
	}

	if streamData.SD3 != "" {
		sdLink := classes.StreamLink{
			ID:      fmt.Sprintf("gavang-sd3-%s", matchID),
			Name:    "SD 3",
			Type:    classes.StreamLinkTypeHLS,
			Default: streamData.HD1 == "" && streamData.HD2 == "" && streamData.HD3 == "" && streamData.SD1 == "" && streamData.SD2 == "",
			URL:     streamData.SD3,
			RequestHeaders: []interfaces.IRequestHeaderRow{
				{
					Key:   "Referer",
					Value: fmt.Sprintf("%s%s", constants.GAVANG_REFERER, matchID),
				},
			},
		}
		streamLinks = append(streamLinks, sdLink)
	}

	// If no stream links found, return an error
	if len(streamLinks) == 0 {
		return nil, fmt.Errorf("no stream links found for match ID: %s", matchID)
	}

	// Return RemoteStreamResult with stream links
	return &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}, nil
}

// fetchGaVangStreamData fetches stream data for a specific match ID
func fetchGaVangStreamData(matchID string) (*GaVangStreamResponse, error) {
	// Create request
	url := fmt.Sprintf(constants.GAVANG_API_STREAM_DATA, matchID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// Parse response
	var response GaVangStreamResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return &response, nil
}

func getGaVangMatchComment(matchID string) *[]classes.Comment {
	matchComment := classes.Comment{
		Name: "Trận đấu",
		URL:  fmt.Sprintf(constants.GAVANG_MATCH_CHAT_URL, matchID),
	}
	commonComment := classes.Comment{
		Name: "Chung",
		URL:  constants.GAVANG_ROOM_CHAT_URL,
	}
	comments := []classes.Comment{matchComment, commonComment}
	return &comments
}
