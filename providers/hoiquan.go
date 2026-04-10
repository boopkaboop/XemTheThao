package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/classes_result"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

// Hoiquan API structures based on hoiquan_api.txt
type HoiquanAPIResponse struct {
	Success bool           `json:"success"`
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    []HoiquanMatch `json:"data"`
}

type HoiquanMatch struct {
	ID                  int                         `json:"id"`
	ReferenceID         *string                     `json:"referenceId"`
	Slug                string                      `json:"slug"`
	Title               string                      `json:"title"`
	StartTime           string                      `json:"startTime"`
	IsLive              bool                        `json:"isLive"`
	IsPinned            bool                        `json:"isPinned"`
	IsHot               bool                        `json:"isHot"`
	IsTop               bool                        `json:"isTop"`
	CreatedAt           string                      `json:"createdAt"`
	UpdatedAt           string                      `json:"updatedAt"`
	Sport               HoiquanSport                `json:"sport"`
	League              HoiquanLeague               `json:"league"`
	HomeTeam            HoiquanTeam                 `json:"homeTeam"`
	AwayTeam            HoiquanTeam                 `json:"awayTeam"`
	Score               HoiquanScore                `json:"score"`
	Status              HoiquanStatus               `json:"status"`
	FixtureCommentators []HoiquanFixtureCommentator `json:"fixtureCommentators"`
}

type HoiquanSport struct {
	ID                int     `json:"id"`
	ReferenceID       *string `json:"referenceId"`
	Slug              string  `json:"slug"`
	Priority          int     `json:"priority"`
	Name              string  `json:"name"`
	IconURL           string  `json:"iconUrl"`
	BackgroundCardURL string  `json:"backgroundCardUrl"`
	BackgroundMainURL string  `json:"backgroundMainUrl"`
	PosterURL         *string `json:"posterUrl"`
	CreatedAt         string  `json:"createdAt"`
	UpdatedAt         string  `json:"updatedAt"`
}

type HoiquanLeague struct {
	ID          int     `json:"id"`
	ReferenceID *string `json:"referenceId"`
	Slug        string  `json:"slug"`
	ShortName   *string `json:"shortName"`
	Name        string  `json:"name"`
	LogoURL     string  `json:"logoUrl"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type HoiquanTeam struct {
	ID          int     `json:"id"`
	ReferenceID *string `json:"referenceId"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	LogoURL     *string `json:"logoUrl"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type HoiquanScore struct {
	ID        int    `json:"id"`
	Home      *int   `json:"home"`
	Away      *int   `json:"away"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type HoiquanStatus struct {
	ID          int    `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type HoiquanFixtureCommentator struct {
	ID          int                `json:"id"`
	Priority    int                `json:"priority"`
	Commentator HoiquanCommentator `json:"commentator"`
}

type HoiquanCommentator struct {
	ID             int             `json:"id"`
	Username       string          `json:"username"`
	HashedPassword string          `json:"hashedPassword"`
	Email          *string         `json:"email"`
	PhoneNumber    *string         `json:"phoneNumber"`
	Name           string          `json:"name"`
	Nickname       string          `json:"nickname"`
	Bio            *string         `json:"bio"`
	AvatarURL      string          `json:"avatarUrl"`
	CoverURL       *string         `json:"coverUrl"`
	Role           string          `json:"role"`
	Status         string          `json:"status"`
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
	Streams        []HoiquanStream `json:"streams"`
}

type HoiquanStream struct {
	ID        int    `json:"id"`
	Priority  int    `json:"priority"`
	Name      string `json:"name"`
	SourceURL string `json:"sourceUrl"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// GetHoiquanProvider returns the Hoiquan provider
func GetHoiquanProvider() *classes.Provider {
	// Get environment variables
	providerID := constants.HOIQUAN_ID
	providerName := constants.HOIQUAN_NAME
	providerURL := services.GetProviderURL(constants.HOIQUAN_PARAM, "/hoiquan")
	providerColor := constants.HOIQUAN_COLOR
	providerImageURL := services.ResolveImageURL(constants.HOIQUAN_IMAGE_URL)
	providerDesc := constants.HOIQUAN_DESC

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)

	// Create all matches group
	allMatchesChannels, err := getHoiquanAllMatchesChannels()
	if err != nil {
		// If there's an error, return a basic provider without channels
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

	// Create All Match group
	allMatchGroup := classes.Group{
		ID:       "all-matches",
		Name:     "Các trận đấu",
		Display:  classes.GroupDisplayVertical,
		Channels: *allMatchesChannels,
	}

	// Create groups array with all match group and related providers group
	groups := []classes.Group{allMatchGroup, *relatedGroup}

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

// getHoiquanAllMatchesChannels fetches and converts all Hoiquan matches to channels
// Sorted by: Live matches first, Hot matches second, limited to 20 items
func getHoiquanAllMatchesChannels() (*[]classes.Channel, error) {
	// Fetch all matches
	matches, err := fetchHoiquanMatches()
	if err != nil {
		return nil, err
	}

	// Get current time for filtering
	currentTime := time.Now()

	// Filter and sort matches: Live first, Hot second, others last
	// Only include matches from current time onwards (or live matches)
	var liveMatches []HoiquanMatch
	var hotMatches []HoiquanMatch
	var regularMatches []HoiquanMatch

	for _, match := range matches {
		// Parse match start time
		startTime, err := time.Parse(time.RFC3339, match.StartTime)
		if err != nil {
			// If we can't parse time, skip this match
			continue
		}

		// Convert to GMT+7 for comparison
		startTimeGMT7 := startTime.Add(7 * time.Hour)

		// Filter: Only show live matches OR matches starting from now onwards
		// Allow a 3-hour buffer for matches that recently ended but might still be interesting
		if !match.IsLive && startTimeGMT7.Before(currentTime.Add(-3*time.Hour)) {
			continue
		}

		// Sort into priority groups
		if match.IsLive {
			liveMatches = append(liveMatches, match)
		} else if match.IsHot {
			hotMatches = append(hotMatches, match)
		} else {
			regularMatches = append(regularMatches, match)
		}
	}

	// Convert matches to channels in priority order
	var channels []classes.Channel
	count := 0
	maxItems := 20

	// Process live matches first
	for _, match := range liveMatches {
		if count >= maxItems {
			break
		}
		channel := convertHoiquanMatchToChannel(match)
		channels = append(channels, channel)
		count++
	}

	// Then process hot matches
	for _, match := range hotMatches {
		if count >= maxItems {
			break
		}
		channel := convertHoiquanMatchToChannel(match)
		channels = append(channels, channel)
		count++
	}

	// Finally process regular matches
	for _, match := range regularMatches {
		if count >= maxItems {
			break
		}
		channel := convertHoiquanMatchToChannel(match)
		channels = append(channels, channel)
		count++
	}

	return &channels, nil
}

// fetchHoiquanMatches fetches matches from Hoiquan API
func fetchHoiquanMatches() ([]HoiquanMatch, error) {
	apiURL := constants.HOIQUAN_API_URL

	// Make HTTP request
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch matches: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	// Parse JSON response
	var apiResponse HoiquanAPIResponse
	err = json.Unmarshal(body, &apiResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %v", err)
	}

	// Check if response is successful
	if !apiResponse.Success {
		return nil, fmt.Errorf("API returned error: %s", apiResponse.Message)
	}

	return apiResponse.Data, nil
}

// convertHoiquanMatchToChannel converts a Hoiquan match to a Channel
func convertHoiquanMatchToChannel(match HoiquanMatch) classes.Channel {
	serverDomain := services.GetServerDomain()

	// Convert start time from GMT+0 to GMT+7
	startTime, _ := time.Parse(time.RFC3339, match.StartTime)
	gmt7Time := startTime.Add(7 * time.Hour)

	// Format date as DD/MM
	dateStr := gmt7Time.Format("02/01")

	// Get logo URLs, handle nil pointers
	homeLogo := ""
	if match.HomeTeam.LogoURL != nil {
		homeLogo = *match.HomeTeam.LogoURL
	}
	awayLogo := ""
	if match.AwayTeam.LogoURL != nil {
		awayLogo = *match.AwayTeam.LogoURL
	}

	// Generate image URL using services
	imageURL := services.GenerateChannelImage(
		"hoiquan",
		match.League.Name,
		match.HomeTeam.Name,
		homeLogo,
		match.AwayTeam.Name,
		awayLogo,
		gmt7Time,
		&dateStr,
	)

	// Build labels
	var labels []interfaces.ILabelData

	// Add Hot label if isHot is true
	if match.IsHot {
		labels = append(labels, interfaces.ILabelData{
			Text:      "🔥 Hot",
			TextColor: "#FFFFFF",
			Color:     "#FF6600",
			Position:  interfaces.PositionTopLeft,
		})
	}

	// Add Live label if isLive is true
	if match.IsLive {
		labels = append(labels, interfaces.ILabelData{
			Text:      "● Live",
			TextColor: "#FFFFFF",
			Color:     "#FF0000",
			Position:  interfaces.PositionBottomRight,
		})

		// Add Score label if scores are available
		if match.Score.Home != nil && match.Score.Away != nil {
			scoreText := fmt.Sprintf("%d - %d", *match.Score.Home, *match.Score.Away)
			labels = append(labels, interfaces.ILabelData{
				Text:      scoreText,
				TextColor: "#FFFFFF",
				Color:     "#28a745",
				Position:  interfaces.PositionCenter,
			})
		}
	}

	// Add BLV label based on fixture commentators
	if len(match.FixtureCommentators) > 0 {
		commentators := make(map[string]bool)
		for _, fc := range match.FixtureCommentators {
			if fc.Commentator.Name != "" {
				commentators[fc.Commentator.Name] = true
			}
		}

		if len(commentators) == 1 {
			// If there's only one commentator, show the name
			for name := range commentators {
				labels = append(labels, interfaces.ILabelData{
					Text:      fmt.Sprintf("%s", name),
					TextColor: "#FFFFFF",
					Color:     "#0066CC",
					Position:  interfaces.PositionBottomLeft,
				})
				break
			}
		} else if len(commentators) > 1 {
			// If multiple commentators, show the count
			labels = append(labels, interfaces.ILabelData{
				Text:      fmt.Sprintf("%d BLV", len(commentators)),
				TextColor: "#FFFFFF",
				Color:     "#0066CC",
				Position:  interfaces.PositionBottomLeft,
			})
		}
	}

	// Build proper hierarchy: Channel -> Source -> Content -> Stream -> StreamLink
	var sources []classes.Source

	// Create source
	source := classes.Source{
		ID:   fmt.Sprintf("hoiquan-source-%d", match.ID),
		Name: "Hội Quán TV",
	}

	// Create content
	content := classes.Content{
		ID:   fmt.Sprintf("hoiquan-content-%d", match.ID),
		Name: match.Title,
	}

	// Create stream with remote data (will fetch StreamLinks dynamically)
	streamName := "Live"
	if len(match.FixtureCommentators) > 0 && match.FixtureCommentators[0].Commentator.Name != "" {
		streamName = match.FixtureCommentators[0].Commentator.Name
	}

	stream := classes.Stream{
		ID:   fmt.Sprintf("hoiquan-stream-%d", match.ID),
		Name: streamName,
		RemoteData: &interfaces.IRemoteData{
			URL: fmt.Sprintf("%s/hoiquan/stream/%d", serverDomain, match.ID),
		},
	}

	// Add stream to content
	content.Streams = []classes.Stream{stream}

	// Add content to source
	source.Contents = []classes.Content{content}

	// Add source to sources array
	sources = []classes.Source{source}

	channelName := match.Title
	if channelName == "" {
		channelName = fmt.Sprintf("%s vs %s", match.HomeTeam.Name, match.AwayTeam.Name)
	}

	return classes.Channel{
		ID:       fmt.Sprintf("hoiquan-%d", match.ID),
		Name:     channelName,
		Subtitle: &match.League.Name,
		Labels:   labels,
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

// GetHoiquanGroupResult returns all channels for the remote data endpoint
func GetHoiquanGroupResult() *classes_result.RemoteGroupResult {
	channels, err := getHoiquanAllMatchesChannels()
	if err != nil {
		return &classes_result.RemoteGroupResult{
			GridNumber: services.IntPtr(2),
			Channels:   []classes.Channel{},
		}
	}

	return &classes_result.RemoteGroupResult{
		GridNumber: services.IntPtr(2),
		Channels:   *channels,
	}
}

// GetHoiquanStreamResult returns stream links for a specific match
func GetHoiquanStreamResult(matchID string) *classes_result.RemoteStreamResult {
	// Convert string matchID to int
	matchIDInt, err := strconv.Atoi(matchID)
	if err != nil {
		return nil
	}

	// Fetch matches to find the specific one
	matches, err := fetchHoiquanMatches()
	if err != nil {
		return nil
	}

	// Find the match
	var targetMatch *HoiquanMatch
	for _, match := range matches {
		if match.ID == matchIDInt {
			targetMatch = &match
			break
		}
	}

	if targetMatch == nil {
		return nil
	}

	// Build stream links from fixture commentators and their streams
	var streamLinks []classes.StreamLink
	streamIndex := 0

	for _, fc := range targetMatch.FixtureCommentators {
		commentator := fc.Commentator

		for _, stream := range commentator.Streams {
			streamName := stream.Name
			if streamName == "" {
				streamName = commentator.Name
			}

			// Get comment for this stream link
			comment := GetHoiquanComment(matchID)
			showComments := true

			// Get request header
			requestHeaderPtrs := GetHoiquanRequestHeaders()
			requestHeaders := make([]interfaces.IRequestHeaderRow, len(requestHeaderPtrs))
			for j, hdr := range requestHeaderPtrs {
				requestHeaders[j] = *hdr
			}

			// Sanitize URL by trimming whitespace and special characters
			sanitizedURL := strings.TrimSpace(stream.SourceURL)

			streamLink := classes.StreamLink{
				ID:             fmt.Sprintf("stream-%d-%d", commentator.ID, stream.ID),
				Name:           fmt.Sprintf("%s - %s", commentator.Name, streamName),
				Type:           classes.StreamLinkTypeHLS,
				Default:        streamIndex == 0, // First link is default
				URL:            sanitizedURL,
				ShowComments:   &showComments,
				Comments:       []classes.Comment{*comment},
				RequestHeaders: requestHeaders,
			}
			streamLinks = append(streamLinks, streamLink)
			streamIndex++
		}
	}

	// If no stream links found, return empty result
	if len(streamLinks) == 0 {
		return &classes_result.RemoteStreamResult{
			StreamLinks: []classes.StreamLink{},
		}
	}

	return &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}
}

func GetHoiquanRequestHeaders() []*interfaces.IRequestHeaderRow {
	return []*interfaces.IRequestHeaderRow{
		{
			Key:   "Referer",
			Value: constants.HOIQUAN_REFERER,
		},
	}
}

// Get Comment for each Streamlink
// Name: "Chung"
// URL: constants.HOIQUAN_ROOM_CHAT_URL
func GetHoiquanComment(matchID string) *classes.Comment {
	return &classes.Comment{
		Name: "Chung",
		URL:  constants.HOIQUAN_ROOM_CHAT_URL,
	}
}
