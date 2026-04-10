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

// Xaycon API structures (same as Hoiquan API)
type XayconAPIResponse struct {
	Success bool          `json:"success"`
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    []XayconMatch `json:"data"`
}

type XayconMatch struct {
	ID                  int                        `json:"id"`
	ReferenceID         *string                    `json:"referenceId"`
	ChatChannelKeyID    string                     `json:"chatChannelKeyId"`
	Slug                string                     `json:"slug"`
	Title               string                     `json:"title"`
	StartTime           string                     `json:"startTime"`
	ElapsedTime         *string                    `json:"elapsedTime"`
	IsLive              bool                       `json:"isLive"`
	IsPinned            bool                       `json:"isPinned"`
	IsHot               bool                       `json:"isHot"`
	CreatedAt           string                     `json:"createdAt"`
	UpdatedAt           string                     `json:"updatedAt"`
	Sport               XayconSport                `json:"sport"`
	League              XayconLeague               `json:"league"`
	HomeTeam            XayconTeam                 `json:"homeTeam"`
	AwayTeam            XayconTeam                 `json:"awayTeam"`
	Score               XayconScore                `json:"score"`
	Status              *XayconStatus              `json:"status"`
	FixtureCommentators []XayconFixtureCommentator `json:"fixtureCommentators"`
}

type XayconSport struct {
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

type XayconLeague struct {
	ID          int     `json:"id"`
	ReferenceID *string `json:"referenceId"`
	Slug        string  `json:"slug"`
	ShortName   *string `json:"shortName"`
	Name        string  `json:"name"`
	LogoURL     string  `json:"logoUrl"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type XayconTeam struct {
	ID          int     `json:"id"`
	ReferenceID *string `json:"referenceId"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	LogoURL     *string `json:"logoUrl"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type XayconScore struct {
	ID        int    `json:"id"`
	Home      *int   `json:"home"`
	Away      *int   `json:"away"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type XayconStatus struct {
	ID          int    `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type XayconFixtureCommentator struct {
	ID          int               `json:"id"`
	Priority    int               `json:"priority"`
	Commentator XayconCommentator `json:"commentator"`
}

type XayconCommentator struct {
	ID             int            `json:"id"`
	Username       string         `json:"username"`
	HashedPassword string         `json:"hashedPassword"`
	Email          *string        `json:"email"`
	PhoneNumber    *string        `json:"phoneNumber"`
	Name           *string        `json:"name"`
	Nickname       string         `json:"nickname"`
	Bio            *string        `json:"bio"`
	AvatarURL      string         `json:"avatarUrl"`
	CoverURL       *string        `json:"coverUrl"`
	Role           string         `json:"role"`
	Status         string         `json:"status"`
	CreatedAt      string         `json:"createdAt"`
	UpdatedAt      string         `json:"updatedAt"`
	Streams        []XayconStream `json:"streams"`
}

type XayconStream struct {
	ID        int    `json:"id"`
	Priority  int    `json:"priority"`
	Name      string `json:"name"`
	SourceURL string `json:"sourceUrl"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// GetXayconProvider returns the Xaycon provider
func GetXayconProvider() *classes.Provider {
	// Get environment variables
	providerID := constants.XAYCON_ID
	providerName := constants.XAYCON_NAME
	providerURL := services.GetProviderURL(constants.XAYCON_PARAM, "/xaycon")
	providerColor := constants.XAYCON_COLOR
	providerImageURL := services.ResolveImageURL(constants.XAYCON_IMAGE_URL)
	providerDesc := constants.XAYCON_DESC

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)

	// Create all matches group
	allMatchesChannels, err := getXayconAllMatchesChannels()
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

// getXayconAllMatchesChannels fetches and converts all Xaycon matches to channels
func getXayconAllMatchesChannels() (*[]classes.Channel, error) {
	matches, err := fetchXayconMatches()
	if err != nil {
		return nil, err
	}

	currentTime := time.Now()

	var liveMatches []XayconMatch
	var hotMatches []XayconMatch
	var regularMatches []XayconMatch

	for _, match := range matches {
		startTime, err := time.Parse(time.RFC3339, match.StartTime)
		if err != nil {
			continue
		}

		startTimeGMT7 := startTime.Add(7 * time.Hour)

		if !match.IsLive && startTimeGMT7.Before(currentTime.Add(-3*time.Hour)) {
			continue
		}

		if match.IsLive {
			liveMatches = append(liveMatches, match)
		} else if match.IsHot {
			hotMatches = append(hotMatches, match)
		} else {
			regularMatches = append(regularMatches, match)
		}
	}

	var channels []classes.Channel
	count := 0
	maxItems := 20

	for _, match := range liveMatches {
		if count >= maxItems {
			break
		}
		channel := convertXayconMatchToChannel(match)
		channels = append(channels, channel)
		count++
	}

	for _, match := range hotMatches {
		if count >= maxItems {
			break
		}
		channel := convertXayconMatchToChannel(match)
		channels = append(channels, channel)
		count++
	}

	for _, match := range regularMatches {
		if count >= maxItems {
			break
		}
		channel := convertXayconMatchToChannel(match)
		channels = append(channels, channel)
		count++
	}

	return &channels, nil
}

// fetchXayconMatches fetches matches from Xaycon API
func fetchXayconMatches() ([]XayconMatch, error) {
	apiURL := constants.XAYCON_API_URL

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch matches: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var apiResponse XayconAPIResponse
	err = json.Unmarshal(body, &apiResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %v", err)
	}

	if !apiResponse.Success {
		return nil, fmt.Errorf("API returned error: %s", apiResponse.Message)
	}

	return apiResponse.Data, nil
}

// convertXayconMatchToChannel converts a Xaycon match to a Channel
func convertXayconMatchToChannel(match XayconMatch) classes.Channel {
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
		"xaycon",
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
			if fc.Commentator.Nickname != "" {
				commentators[fc.Commentator.Nickname] = true
			}
		}

		if len(commentators) == 1 {
			for name := range commentators {
				labels = append(labels, interfaces.ILabelData{
					Text:      name,
					TextColor: "#FFFFFF",
					Color:     "#0066CC",
					Position:  interfaces.PositionBottomLeft,
				})
				break
			}
		} else if len(commentators) > 1 {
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

	source := classes.Source{
		ID:   fmt.Sprintf("xaycon-source-%d", match.ID),
		Name: "Xây Con TV",
	}

	content := classes.Content{
		ID:   fmt.Sprintf("xaycon-content-%d", match.ID),
		Name: match.Title,
	}

	// Create stream with remote data (will fetch StreamLinks dynamically)
	streamName := "Live"
	if len(match.FixtureCommentators) > 0 && match.FixtureCommentators[0].Commentator.Nickname != "" {
		streamName = match.FixtureCommentators[0].Commentator.Nickname
	}

	stream := classes.Stream{
		ID:   fmt.Sprintf("xaycon-stream-%d", match.ID),
		Name: streamName,
		RemoteData: &interfaces.IRemoteData{
			URL: fmt.Sprintf("%s/xaycon/stream/%d", serverDomain, match.ID),
		},
	}

	content.Streams = []classes.Stream{stream}
	source.Contents = []classes.Content{content}
	sources = []classes.Source{source}

	channelName := match.Title
	if channelName == "" {
		channelName = fmt.Sprintf("%s vs %s", match.HomeTeam.Name, match.AwayTeam.Name)
	}

	return classes.Channel{
		ID:       fmt.Sprintf("xaycon-%d", match.ID),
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

// GetXayconGroupResult returns all channels for the remote data endpoint
func GetXayconGroupResult() *classes_result.RemoteGroupResult {
	channels, err := getXayconAllMatchesChannels()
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

// GetXayconStreamResult returns stream links for a specific match
func GetXayconStreamResult(matchID string) *classes_result.RemoteStreamResult {
	matchIDInt, err := strconv.Atoi(matchID)
	if err != nil {
		return nil
	}

	matches, err := fetchXayconMatches()
	if err != nil {
		return nil
	}

	var targetMatch *XayconMatch
	for _, match := range matches {
		if match.ID == matchIDInt {
			targetMatch = &match
			break
		}
	}

	if targetMatch == nil {
		return nil
	}

	var streamLinks []classes.StreamLink
	streamIndex := 0

	for _, fc := range targetMatch.FixtureCommentators {
		commentator := fc.Commentator

		for _, stream := range commentator.Streams {
			streamName := stream.Name
			if streamName == "" {
				streamName = commentator.Nickname
			}

			comment := GetXayconComment(matchID)
			showComments := true

			requestHeaderPtrs := GetXayconRequestHeaders()
			requestHeaders := make([]interfaces.IRequestHeaderRow, len(requestHeaderPtrs))
			for j, hdr := range requestHeaderPtrs {
				requestHeaders[j] = *hdr
			}

			sanitizedURL := strings.TrimSpace(stream.SourceURL)

			streamLink := classes.StreamLink{
				ID:             fmt.Sprintf("stream-%d-%d", commentator.ID, stream.ID),
				Name:           fmt.Sprintf("%s - %s", commentator.Nickname, streamName),
				Type:           classes.StreamLinkTypeHLS,
				Default:        streamIndex == 0,
				URL:            sanitizedURL,
				ShowComments:   &showComments,
				Comments:       []classes.Comment{*comment},
				RequestHeaders: requestHeaders,
			}
			streamLinks = append(streamLinks, streamLink)
			streamIndex++
		}
	}

	if len(streamLinks) == 0 {
		return &classes_result.RemoteStreamResult{
			StreamLinks: []classes.StreamLink{},
		}
	}

	return &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}
}

func GetXayconRequestHeaders() []*interfaces.IRequestHeaderRow {
	return []*interfaces.IRequestHeaderRow{
		{
			Key:   "Referer",
			Value: constants.XAYCON_REFERER,
		},
	}
}

func GetXayconComment(matchID string) *classes.Comment {
	return &classes.Comment{
		Name: "Chat",
		URL:  constants.XAYCON_ROOM_CHAT_URL,
	}
}
