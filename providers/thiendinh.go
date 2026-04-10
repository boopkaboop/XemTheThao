package providers

import (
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

// Thiendinh API structures based on thiendinh_api.txt
type ThienDinhResponse struct {
	Success bool            `json:"success"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    []ThienDinhData `json:"data"`
}

type ThienDinhData struct {
	ID                  int             `json:"id"`
	ReferenceID         string          `json:"referenceId"`
	ChatChannelKeyID    string          `json:"chatChannelKeyId"`
	Slug                string          `json:"slug"`
	Title               string          `json:"title"`
	StartTime           string          `json:"startTime"`
	ElapsedTime         *string         `json:"elapsedTime"`
	IsLive              bool            `json:"isLive"`
	IsPinned            bool            `json:"isPinned"`
	IsHot               bool            `json:"isHot"`
	CreatedAt           string          `json:"createdAt"`
	UpdatedAt           string          `json:"updatedAt"`
	Sport               ThienDinhSport  `json:"sport"`
	League              ThienDinhLeague `json:"league"`
	HomeTeam            ThienDinhTeam   `json:"homeTeam"`
	AwayTeam            ThienDinhTeam   `json:"awayTeam"`
	Score               ThienDinhScore  `json:"score"`
	Status              *string         `json:"status"`
	FixtureCommentators []ThienDinhFC   `json:"fixtureCommentators"`
}

type ThienDinhSport struct {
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

type ThienDinhLeague struct {
	ID          int     `json:"id"`
	ReferenceID string  `json:"referenceId"`
	Slug        string  `json:"slug"`
	ShortName   *string `json:"shortName"`
	Name        string  `json:"name"`
	LogoURL     string  `json:"logoUrl"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type ThienDinhTeam struct {
	ID          int     `json:"id"`
	ReferenceID *string `json:"referenceId"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	LogoURL     string  `json:"logoUrl"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type ThienDinhScore struct {
	Home      int    `json:"home"`
	Away      int    `json:"away"`
	ID        int    `json:"id"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type ThienDinhFC struct {
	ID          int                  `json:"id"`
	Priority    int                  `json:"priority"`
	Commentator ThienDinhCommentator `json:"commentator"`
}

type ThienDinhCommentator struct {
	ID             int               `json:"id"`
	Username       string            `json:"username"`
	HashedPassword string            `json:"hashedPassword"`
	Email          *string           `json:"email"`
	PhoneNumber    *string           `json:"phoneNumber"`
	Name           *string           `json:"name"`
	Nickname       string            `json:"nickname"`
	Bio            *string           `json:"bio"`
	AvatarURL      string            `json:"avatarUrl"`
	CoverURL       *string           `json:"coverUrl"`
	Role           string            `json:"role"`
	Status         string            `json:"status"`
	CreatedAt      string            `json:"createdAt"`
	UpdatedAt      string            `json:"updatedAt"`
	Streams        []ThienDinhStream `json:"streams"`
}

type ThienDinhStream struct {
	ID        int    `json:"id"`
	Priority  int    `json:"priority"`
	Name      string `json:"name"`
	SourceURL string `json:"sourceUrl"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// GetThienDinhProvider returns the Thien Dinh TV provider
func GetThienDinhProvider() *classes.Provider {
	// Get environment variables
	providerID := constants.THIENDINH_ID
	providerName := constants.THIENDINH_NAME
	providerURL := services.GetProviderURL(constants.THIENDINH_PARAM, "/thiendinh")
	providerColor := constants.THIENDINH_COLOR
	providerImageURL := services.ResolveImageURL(constants.THIENDINH_IMAGE_URL)
	providerDesc := constants.THIENDINH_DESC

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)

	// Create hot matches group
	hotChannels, err := getThienDinhChannels()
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

	// Create Live/Upcoming group
	liveGroup := classes.Group{
		ID:       "thiendinh-live",
		Name:     "Trực tiếp & Sắp diễn ra",
		Display:  classes.GroupDisplayVertical,
		Channels: *hotChannels,
	}

	// Create groups array with live group and related providers group
	groups := []classes.Group{liveGroup, *relatedGroup}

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

// getThienDinhChannels fetches and converts Thien Dinh matches to channels
func getThienDinhChannels() (*[]classes.Channel, error) {
	// Fetch matches
	matches, err := fetchThienDinhMatches()
	if err != nil {
		return nil, err
	}

	// Convert matches to channels
	var channels []classes.Channel

	// Helper lists to sort channels
	var hotMatches []ThienDinhData
	var liveMatches []ThienDinhData
	var upcomingMatches []ThienDinhData

	for _, match := range matches.Data {
		if match.IsHot {
			hotMatches = append(hotMatches, match)
		} else if match.IsLive {
			liveMatches = append(liveMatches, match)
		} else {
			upcomingMatches = append(upcomingMatches, match)
		}
	}

	// Process hot matches
	for _, match := range hotMatches {
		channel := convertThienDinhMatchToChannel(match)
		channels = append(channels, channel)
	}

	// Process live matches
	for _, match := range liveMatches {
		channel := convertThienDinhMatchToChannel(match)
		channels = append(channels, channel)
	}

	// Process upcoming matches
	for _, match := range upcomingMatches {
		channel := convertThienDinhMatchToChannel(match)
		channels = append(channels, channel)
	}

	return &channels, nil
}

// fetchThienDinhMatches fetches matches from Thien Dinh API
func fetchThienDinhMatches() (*ThienDinhResponse, error) {
	// API endpoint
	apiURL := constants.THIENDINH_API_URL

	// Create request
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Set headers (mimic browser if needed, but keeping it simple for now)
	req.Header.Set("User-Agent", constants.USER_AGENT)

	// Send request
	client := &http.Client{Timeout: 10 * time.Second}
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
	var response ThienDinhResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("API returned success=false: %s", response.Message)
	}

	return &response, nil
}

// convertThienDinhMatchToChannel converts a Thien Dinh match to a Channel
func convertThienDinhMatchToChannel(match ThienDinhData) classes.Channel {
	// Create channel
	channel := classes.Channel{
		ID:      fmt.Sprintf("thiendinh-%d", match.ID),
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
			TextColor: services.StringPtr("#000000"),
			Color:     services.StringPtr("#FFA500"),
			Position:  interfaces.PositionTopLeft,
		}
		labels = append(labels, hotLabel)
	}

	// Add Score label if live
	if match.IsLive {
		scoreLabel := interfaces.ILabelData{
			Text:      fmt.Sprintf("%d - %d", match.Score.Home, match.Score.Away),
			TextColor: services.StringPtr("#000000"),
			Color:     services.StringPtr("#00FF00"),
			Position:  interfaces.PositionCenter,
		}
		labels = append(labels, scoreLabel)
	}

	// Add Commentator label
	if len(match.FixtureCommentators) > 0 {
		commentatorName := match.FixtureCommentators[0].Commentator.Username
		blvLabel := interfaces.ILabelData{
			Text:      commentatorName,
			TextColor: services.StringPtr("#FFFFFF"),
			Color:     services.StringPtr("#000000"),
			Position:  interfaces.PositionBottomLeft,
		}
		labels = append(labels, blvLabel)
	}

	// Set labels
	channel.Labels = labels

	// Set image
	channel.Image = &interfaces.IImage{
		URL:     generateThienDinhChannelImage(match),
		Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
		Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
		Width:   services.IntPtr(640),
		Height:  services.IntPtr(480),
	}

	// Create channel with proper hierarchy: Channel -> Source -> Content -> Stream
	remoteDataURL := fmt.Sprintf("%s/thiendinh/stream/%d", services.GetServerDomain(), match.ID)

	streamName := "Live"
	if len(match.FixtureCommentators) > 0 {
		streamName = match.FixtureCommentators[0].Commentator.Username
	}

	// Create stream with remote data
	stream := classes.Stream{
		ID:         fmt.Sprintf("%d_stream", match.ID),
		Name:       streamName,
		RemoteData: &interfaces.IRemoteData{URL: remoteDataURL},
	}

	// Create source with content and remote data
	source := classes.Source{
		ID:   fmt.Sprintf("thiendinh-source-%d", match.ID),
		Name: "Thiên Đình TV",
	}

	// Create content with remote data
	content := classes.Content{
		ID:      fmt.Sprintf("thiendinh-content-%d", match.ID),
		Name:    match.Title,
		Streams: []classes.Stream{stream},
	}

	// Add content to source
	source.Contents = []classes.Content{content}

	// Add source to channel
	channel.Sources = []classes.Source{source}

	return channel
}

// generateThienDinhChannelImage generates an image URL for the Thien Dinh channel
func generateThienDinhChannelImage(match ThienDinhData) string {
	// Parse match time
	matchTime, err := time.Parse("2006-01-02T15:04:05.000Z", match.StartTime)
	if err != nil {
		matchTime = time.Now() // Use current time as fallback
	}

	// Convert to GMT+7
	gmt7Time := matchTime.Add(7 * time.Hour)

	// Format date as DD/MM
	dateStr := gmt7Time.Format("02/01")

	// Use our image generation service
	return services.GenerateChannelImage(
		"thiendinh",
		match.League.Name,
		match.HomeTeam.Name,
		match.HomeTeam.LogoURL,
		match.AwayTeam.Name,
		match.AwayTeam.LogoURL,
		gmt7Time,
		&dateStr,
	)
}

// GetThienDinhStreamLinks returns stream links for a specific match ID
func GetThienDinhStreamLinks(matchID string) (*classes_result.RemoteStreamResult, error) {
	// Fetch match data again to get fresh stream links
	// Assuming the same endpoint returns the updated stream data
	matches, err := fetchThienDinhMatches()
	if err != nil {
		return nil, err
	}

	// Find the specific match
	// Convert matchID string to int
	var id int
	fmt.Sscanf(matchID, "%d", &id)

	var matchData *ThienDinhData
	for _, m := range matches.Data {
		if m.ID == id {
			matchData = &m
			break
		}
	}

	if matchData == nil {
		return nil, fmt.Errorf("match ID not found: %s", matchID)
	}

	// Create stream links
	var streamLinks []classes.StreamLink

	/*
		// Placeholder for chat link, not in provided API spec ?
		// Based on JSON data: chatChannelKeyId is present, maybe use it?
		// For now we can use a generic chat link or omit
		comments := []classes.Comment{
			{
				Name: "Chat",
				URL:  "https://chat.thiendinh.tv/...", // Need valid chat URL pattern
			},
		}
	*/

	for _, fc := range matchData.FixtureCommentators {
		recorders := fc.Commentator.Streams
		for _, rec := range recorders {
			isDefault := false

			// Logic for default: if name is FHD and sourceUrl not null (always true here)
			// Or just make the first one default
			if rec.Name == "FHD" {
				isDefault = true
			}

			// If no default set yet among added streams and this is the last one or something?
			// Simpler logic: if streamLinks is empty, make this one default?
			// Let's stick to FHD check, or if not found, maybe HD?

			link := classes.StreamLink{
				ID:      fmt.Sprintf("thiendinh-%d-%d", matchData.ID, rec.ID),
				Name:    rec.Name,
				Type:    classes.StreamLinkTypeHLS,
				Default: isDefault,
				URL:     rec.SourceURL,
				// RequestHeaders: ... (if needed, usually Referer)
				// Comments:     comments,
			}
			streamLinks = append(streamLinks, link)
		}
	}

	// If no stream links found, return an error
	if len(streamLinks) == 0 {
		return nil, fmt.Errorf("no stream links found for match ID: %s", matchID)
	}

	// Ensure at least one default
	hasDefault := false
	for _, sl := range streamLinks {
		if sl.Default {
			hasDefault = true
			break
		}
	}
	if !hasDefault && len(streamLinks) > 0 {
		streamLinks[0].Default = true
	}

	return &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}, nil
}
