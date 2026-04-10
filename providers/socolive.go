package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/classes_result"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

// SocoLive API structures based on socolive_api.txt

type SocoLiveMatchesResponse struct {
	Data map[string][]SocoLiveMatch `json:"data"`
}

type SocoLiveMatch struct {
	ScheduleID   int              `json:"scheduleId"`
	CategoryID   int              `json:"categoryId"`
	CategoryName string           `json:"categoryName"`
	CategoryIcon string           `json:"categoryIcon"`
	SubCateName  string           `json:"subCateName"`
	Hot          string           `json:"hot"`
	HostName     string           `json:"hostName"`
	HostIcon     string           `json:"hostIcon"`
	GuestName    string           `json:"guestName"`
	GuestIcon    string           `json:"guestIcon"`
	MatchTime    int64            `json:"matchTime"`
	Status       int              `json:"status"`
	Anchors      []SocoLiveAnchor `json:"anchors"`
}

type SocoLiveAnchor struct {
	UID        int                `json:"uid"`
	NickName   string             `json:"nickName"`
	Icon       string             `json:"icon"`
	Gender     int                `json:"gender"`
	Birthday   int64              `json:"birthday"`
	UserType   int                `json:"userType"`
	Grow       int                `json:"grow"`
	Score      int                `json:"score"`
	GrowDto    SocoLiveGrowDto    `json:"growDto"`
	CreateTime int64              `json:"createTime"`
	Anchor     SocoLiveAnchorRoom `json:"anchor"`
	CutOutIcon string             `json:"cutOutIcon"`
}

type SocoLiveGrowDto struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	MinGrom     int    `json:"minGrom"`
	NextMinGrom int    `json:"nextMinGrom"`
}

type SocoLiveAnchorRoom struct {
	RoomNum string `json:"roomNum"`
}

type SocoLiveRoomDetailResponse struct {
	Data SocoLiveRoomDetail `json:"data"`
}

type SocoLiveRoomDetail struct {
	Stream SocoLiveStream `json:"stream"`
}

type SocoLiveStream struct {
	FLV    *string `json:"flv"`
	HDFLV  *string `json:"hdFlv"`
	M3U8   *string `json:"m3u8"`
	HDM3U8 *string `json:"hdM3u8"`
}

// GetSocoLiveProvider returns the SocoLive provider
func GetSocoLiveProvider() *classes.Provider {
	providerID := constants.SOCOLIVE_ID
	providerName := constants.SOCOLIVE_NAME
	providerURL := services.GetProviderURL(constants.SOCOLIVE_PARAM, "/socolive")
	providerColor := constants.SOCOLIVE_COLOR
	providerImageURL := services.ResolveImageURL(constants.SOCOLIVE_IMAGE_URL)
	providerDesc := constants.SOCOLIVE_DESC

	// Fetch matches for the Match group
	matchChannels, err := GetSocoLiveMatchChannels()
	if err != nil {
		fmt.Printf("Error fetching SocoLive matches: %v\n", err)
		matchChannels = &[]classes.Channel{}
	}

	// Create Match group
	matchGroup := &classes.Group{
		ID:       "matches",
		Name:     "⚽ Trận đấu",
		Display:  classes.GroupDisplayVertical,
		Channels: *matchChannels,
		RemoteData: &interfaces.IRemoteData{
			URL: fmt.Sprintf("%s/socolive/matches", services.GetServerDomain()),
		},
	}

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)

	return &classes.Provider{
		Id:    providerID,
		Name:  providerName,
		Url:   providerURL,
		Color: &providerColor,
		Image: &interfaces.IImage{
			URL: providerImageURL,
		},
		Description: &providerDesc,
		Groups:      &[]classes.Group{*matchGroup, *relatedGroup},
		Notice:      services.CreateStandardNotice(),
		Option: &classes.ProviderOption{
			SaveHistory:       services.BoolPtr(false),
			SaveSearchHistory: services.BoolPtr(false),
			SaveWishlist:      services.BoolPtr(false),
		},
	}
}

// GetSocoLiveMatchChannels fetches and converts SocoLive matches to channels
func GetSocoLiveMatchChannels() (*[]classes.Channel, error) {
	matches, err := fetchSocoLiveMatches()
	if err != nil {
		return nil, err
	}

	channels := make([]classes.Channel, 0)

	// Limit to 20 matches as specified in the API documentation
	limit := 20
	count := 0

	if matchData, exists := matches.Data["0"]; exists {
		for _, match := range matchData {
			if count >= limit {
				break
			}
			channel := convertSocoLiveMatchToChannel(match)
			channels = append(channels, channel)
			count++
		}
	}

	return &channels, nil
}

// fetchSocoLiveMatches fetches matches from SocoLive API
func fetchSocoLiveMatches() (*SocoLiveMatchesResponse, error) {
	timestamp := time.Now().Unix()
	url := fmt.Sprintf(constants.SOCOLIVE_API_URL, timestamp)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set User-Agent as specified in the API documentation
	req.Header.Set("User-Agent", constants.USER_AGENT)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Extract JSON from response as specified in the Python code
	re := regexp.MustCompile(`(\{.*\})`)
	matches := re.FindStringSubmatch(string(body))
	if len(matches) < 2 {
		return nil, fmt.Errorf("failed to extract JSON from response")
	}

	var matchesResponse SocoLiveMatchesResponse
	if err := json.Unmarshal([]byte(matches[1]), &matchesResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &matchesResponse, nil
}

// convertSocoLiveMatchToChannel converts a SocoLive match to a Channel
func convertSocoLiveMatchToChannel(match SocoLiveMatch) classes.Channel {
	// Convert Unix timestamp to time (milliseconds to seconds, GMT+7)
	gmt7 := time.FixedZone("GMT+7", 7*60*60)
	matchTime := time.Unix(match.MatchTime/1000, 0).In(gmt7)

	// Create channel name
	channelName := fmt.Sprintf("%s vs %s", match.HostName, match.GuestName)

	// Create labels
	labels := make([]interfaces.ILabelData, 0)

	// Add Hot label if match is hot
	if match.Hot == "1" {
		hotLabel := interfaces.ILabelData{
			Text:      "🔥 Hot",
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#FFA500"),
			Position:  interfaces.PositionTopLeft,
		}
		labels = append(labels, hotLabel)
	}

	// Add commentator count label if there are multiple anchors
	anchorCount := len(match.Anchors)
	if anchorCount >= 2 {
		commentatorLabel := interfaces.ILabelData{
			Text:      fmt.Sprintf("%d BLV", anchorCount),
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#007BFF"),
			Position:  interfaces.PositionBottomLeft,
		}
		labels = append(labels, commentatorLabel)
	} else if anchorCount == 1 {
		commentatorLabel := interfaces.ILabelData{
			Text:      match.Anchors[0].NickName,
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#007BFF"),
			Position:  interfaces.PositionBottomLeft,
		}
		labels = append(labels, commentatorLabel)
	}

	// Generate image URL
	imageURL := generateSocoLiveChannelImage(match)

	// Create channel
	channel := classes.Channel{
		ID:          strconv.Itoa(match.ScheduleID),
		Name:        channelName,
		Type:        classes.ChannelTypeSingle,
		Display:     classes.ChannelDisplayThumbnailOnly,
		Description: fmt.Sprintf("%s - %s", match.CategoryName, matchTime.Format("02/01/2006 15:04")),
		Image: &interfaces.IImage{
			URL:     imageURL,
			Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
			Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
			Width:   services.IntPtr(640),
			Height:  services.IntPtr(480),
		},
		Labels: labels,
	}

	// Create single source with multiple streams (one for each anchor)
	source := classes.Source{
		ID:   fmt.Sprintf("socolive-source-%d", match.ScheduleID),
		Name: "Socolive",
	}

	// Create content that contains all streams
	content := classes.Content{
		ID:   fmt.Sprintf("socolive-content-%d", match.ScheduleID),
		Name: channelName,
	}

	// Create streams from anchors (each anchor is a stream/commentator)
	var streams []classes.Stream
	for _, anchor := range match.Anchors {
		remoteDataURL := fmt.Sprintf("%s/socolive/stream/%s", services.GetServerDomain(), anchor.Anchor.RoomNum)

		stream := classes.Stream{
			ID:         anchor.Anchor.RoomNum,
			Name:       anchor.NickName,
			RemoteData: &interfaces.IRemoteData{URL: remoteDataURL},
		}
		streams = append(streams, stream)
	}

	content.Streams = streams
	source.Contents = []classes.Content{content}

	// Add single source to channel
	channel.Sources = []classes.Source{source}

	return channel
}

// generateSocoLiveChannelImage generates an image URL for the SocoLive channel
func generateSocoLiveChannelImage(match SocoLiveMatch) string {
	// Parse match time (GMT+7)
	gmt7 := time.FixedZone("GMT+7", 7*60*60)
	matchTime := time.Unix(match.MatchTime/1000, 0).In(gmt7)

	return services.GenerateChannelImage(
		"socolive",
		match.CategoryName,
		match.HostName,
		match.HostIcon,
		match.GuestName,
		match.GuestIcon,
		matchTime,
		nil,
	)
}

// GetSocoLiveStreamLinks returns stream links for a specific room number
func GetSocoLiveStreamLinks(roomNum string) (*classes_result.RemoteStreamResult, error) {
	roomDetail, err := fetchSocoLiveRoomDetail(roomNum)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch room detail: %w", err)
	}

	streamLinks := make([]classes.StreamLink, 0)

	// Add HD M3U8 stream (highest priority)
	if roomDetail.Data.Stream.HDM3U8 != nil && *roomDetail.Data.Stream.HDM3U8 != "" {
		url := handleSpaceEncoding(*roomDetail.Data.Stream.HDM3U8)
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "hd_m3u8",
			Name:    "HD M3U8",
			Type:    classes.StreamLinkTypeHLS,
			URL:     url,
			Default: true,
		})
	}

	// Add M3U8 stream
	if roomDetail.Data.Stream.M3U8 != nil && *roomDetail.Data.Stream.M3U8 != "" {
		url := handleSpaceEncoding(*roomDetail.Data.Stream.M3U8)
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "m3u8",
			Name:    "M3U8",
			Type:    classes.StreamLinkTypeHLS,
			URL:     url,
			Default: len(streamLinks) == 0, // Default if no HD M3U8
		})
	}

	// Add HD FLV stream
	if roomDetail.Data.Stream.HDFLV != nil && *roomDetail.Data.Stream.HDFLV != "" {
		url := handleSpaceEncoding(*roomDetail.Data.Stream.HDFLV)
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "hd_flv",
			Name:    "HD FLV",
			Type:    classes.StreamLinkTypeHLS,
			URL:     url,
			Default: len(streamLinks) == 0, // Default if no M3U8 streams
		})
	}

	// Add FLV stream
	if roomDetail.Data.Stream.FLV != nil && *roomDetail.Data.Stream.FLV != "" {
		url := handleSpaceEncoding(*roomDetail.Data.Stream.FLV)
		streamLinks = append(streamLinks, classes.StreamLink{
			ID:      "flv",
			Name:    "FLV",
			Type:    classes.StreamLinkTypeHLS,
			URL:     url,
			Default: len(streamLinks) == 0, // Default if no other streams
		})
	}

	if len(streamLinks) == 0 {
		return nil, fmt.Errorf("no stream links found for room %s", roomNum)
	}

	return &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}, nil
}

// fetchSocoLiveRoomDetail fetches room detail for a specific room number
func fetchSocoLiveRoomDetail(roomNum string) (*SocoLiveRoomDetailResponse, error) {
	timestamp := time.Now().Unix()
	url := fmt.Sprintf(constants.SOCOLIVE_MATCH_URL, roomNum, timestamp)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set User-Agent as specified in the API documentation
	req.Header.Set("User-Agent", constants.USER_AGENT)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Extract JSON from response
	re := regexp.MustCompile(`(\{.*\})`)
	matches := re.FindStringSubmatch(string(body))
	if len(matches) < 2 {
		return nil, fmt.Errorf("failed to extract JSON from response")
	}

	var roomDetailResponse SocoLiveRoomDetailResponse
	if err := json.Unmarshal([]byte(matches[1]), &roomDetailResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &roomDetailResponse, nil
}

// handleSpaceEncoding handles Unicode escape spaces and %20 encoding
func handleSpaceEncoding(url string) string {
	// Replace spaces with %20
	url = strings.ReplaceAll(url, " ", "%20")
	// Handle any other whitespace characters
	re := regexp.MustCompile(`\s+`)
	url = re.ReplaceAllString(url, "%20")
	return strings.TrimSpace(url)
}
