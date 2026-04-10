package providers

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/classes_result"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

// HoadaoTeam represents a team in a Hoadao match
type HoadaoTeam struct {
	Name      string `json:"name"`
	Logo      string `json:"logo"`
	NameShort string `json:"name_short"`
}

// HoadaoMatch represents a match from Hoadao.tv HTML parsing
type HoadaoMatch struct {
	BLVName    string     `json:"blv_name"`
	League     string     `json:"league"`
	HomeTeam   HoadaoTeam `json:"home_team"`
	AwayTeam   HoadaoTeam `json:"away_team"`
	TimeInPlay string     `json:"time_in_play"`
	Score      string     `json:"score"`
	Time       string     `json:"time"`
	Date       string     `json:"date"`
	Href       string     `json:"href"`
	IsLive     bool       `json:"is_live"`
	SportType  string     `json:"sport_type"` // soccer, volleyball, basketball, etc.
}

var (
	hoadaoCacheMutex     sync.RWMutex
	hoadaoCacheTime      time.Time
	hoadaoCachedProvider *classes.Provider
)

// GetHoadaoProvider returns the Hoadao provider with parsed HTML data
func GetHoadaoProvider() *classes.Provider {
	providerID := constants.HOADAO_ID
	providerName := constants.HOADAO_NAME
	providerURL := services.GetProviderURL(constants.HOADAO_PARAM, "/hoadao")
	providerColor := constants.HOADAO_COLOR
	providerImageURL := services.ResolveImageURL(constants.HOADAO_IMAGE_URL)
	providerDesc := constants.HOADAO_DESC

	// Use cache for channels
	hoadaoCacheMutex.RLock()
	if time.Since(hoadaoCacheTime) < 5*time.Minute && hoadaoCachedProvider != nil {
		defer hoadaoCacheMutex.RUnlock()
		// Return cached provider but with updated config
		cachedProvider := *hoadaoCachedProvider
		cachedProvider.Id = providerID
		cachedProvider.Url = providerURL
		cachedProvider.Name = providerName
		cachedProvider.Color = &providerColor
		cachedProvider.Description = &providerDesc
		cachedProvider.Image = &interfaces.IImage{
			URL: providerImageURL,
		}
		return &cachedProvider
	}
	hoadaoCacheMutex.RUnlock()

	hoadaoCacheMutex.Lock()
	defer hoadaoCacheMutex.Unlock()

	// Double-check after acquiring write lock
	if time.Since(hoadaoCacheTime) < 5*time.Minute && hoadaoCachedProvider != nil {
		cachedProvider := *hoadaoCachedProvider
		cachedProvider.Id = providerID
		cachedProvider.Url = providerURL
		cachedProvider.Name = providerName
		cachedProvider.Color = &providerColor
		cachedProvider.Description = &providerDesc
		cachedProvider.Image = &interfaces.IImage{
			URL: providerImageURL,
		}
		return &cachedProvider
	}

	// Generate new provider with channels
	provider := generateHoadaoProvider(providerID, providerName, providerURL, providerColor, providerImageURL, providerDesc)
	hoadaoCachedProvider = provider
	hoadaoCacheTime = time.Now()

	return provider
}

// fetchHoadaoHTML fetches the HTML content from hoadao.tv
func fetchHoadaoHTML() (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", constants.HOADAO_BASE_URL, nil)
	if err != nil {
		return "", err
	}

	// Set User-Agent as specified
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// parseHoadaoMatches parses matches from HTML content using regex
func parseHoadaoMatches(htmlContent string) []HoadaoMatch {
	matches := []HoadaoMatch{}

	// Debug: Log if we received HTML content
	if len(htmlContent) < 100 {
		fmt.Printf("[Hoadao] HTML content too short: %d bytes\n", len(htmlContent))
		return matches
	}

	// Find all card-single divs with sport type
	// First, split by card-single to get individual cards
	cardSplits := strings.Split(htmlContent, `<div class="card-single`)

	for i, cardSplit := range cardSplits {
		if i == 0 || len(cardSplit) < 100 {
			continue // Skip first split or too short content
		}

		// Extract sport type from the beginning of the split
		sportTypeRegex := regexp.MustCompile(`^\s*(\w+)[^"]*"`)
		sportMatch := sportTypeRegex.FindStringSubmatch(cardSplit)
		if len(sportMatch) < 2 {
			continue
		}

		sportType := sportMatch[1]

		// Get the content of this card (everything until next major div or end)
		endIndex := strings.Index(cardSplit, `<div class="card-single`)
		if endIndex == -1 {
			endIndex = len(cardSplit)
		}
		cardContent := cardSplit[:endIndex]

		match := HoadaoMatch{
			SportType: sportType,
		}

		// Parse BLV name
		blvNameRegex := regexp.MustCompile(`<div\s+class="blv-name"[^>]*>\s*<span>([^<]+)<\/span>`)
		if blvMatch := blvNameRegex.FindStringSubmatch(cardContent); len(blvMatch) > 1 {
			match.BLVName = strings.TrimSpace(html.UnescapeString(blvMatch[1]))
		}

		// Parse league
		leagueRegex := regexp.MustCompile(`<div\s+class="league"[^>]*>([^<]+)<\/div>`)
		if leagueMatch := leagueRegex.FindStringSubmatch(cardContent); len(leagueMatch) > 1 {
			match.League = strings.TrimSpace(html.UnescapeString(leagueMatch[1]))
		}

		// Parse home team
		homeTeamRegex := regexp.MustCompile(`<div\s+class="card-team\s+team-home"[^>]*>([\s\S]*?)<\/div>\s*<div\s+class="(?:current|card-team)`)
		if homeMatch := homeTeamRegex.FindStringSubmatch(cardContent); len(homeMatch) > 1 {
			homeContent := homeMatch[1]

			// Home team name
			nameRegex := regexp.MustCompile(`<span\s+class="name-short"[^>]*>([^<]+)<\/span>`)
			if nameMatch := nameRegex.FindStringSubmatch(homeContent); len(nameMatch) > 1 {
				decodedName := html.UnescapeString(nameMatch[1])
				match.HomeTeam.NameShort = strings.TrimSpace(decodedName)
				match.HomeTeam.Name = match.HomeTeam.NameShort
			}

			// Home team logo
			logoRegex := regexp.MustCompile(`<img[^>]+(?:data-src|src)="([^"]+)"`)
			if logoMatch := logoRegex.FindStringSubmatch(homeContent); len(logoMatch) > 1 {
				match.HomeTeam.Logo = logoMatch[1]
			}
		}

		// Parse away team
		awayTeamRegex := regexp.MustCompile(`<div\s+class="card-team\s+team-away"[^>]*>([\s\S]*?)<\/div>\s*<\/div>`)
		if awayMatch := awayTeamRegex.FindStringSubmatch(cardContent); len(awayMatch) > 1 {
			awayContent := awayMatch[1]

			// Away team name
			nameRegex := regexp.MustCompile(`<span\s+class="name-short"[^>]*>([^<]+)<\/span>`)
			if nameMatch := nameRegex.FindStringSubmatch(awayContent); len(nameMatch) > 1 {
				decodedName := html.UnescapeString(nameMatch[1])
				match.AwayTeam.NameShort = strings.TrimSpace(decodedName)
				match.AwayTeam.Name = match.AwayTeam.NameShort
			}

			// Away team logo
			logoRegex := regexp.MustCompile(`<img[^>]+(?:src|data-src)="([^"]+)"`)
			if logoMatch := logoRegex.FindStringSubmatch(awayContent); len(logoMatch) > 1 {
				match.AwayTeam.Logo = logoMatch[1]
			}
		}

		// Parse score (for live matches)
		scoreRegex := regexp.MustCompile(`<div\s+class="score"[^>]*>[\s\S]*?<span>(\d+)<\/span>\s*<span[^>]*>-<\/span>\s*<span>(\d+)<\/span>`)
		if scoreMatch := scoreRegex.FindStringSubmatch(cardContent); len(scoreMatch) > 2 {
			match.Score = fmt.Sprintf("%s - %s", scoreMatch[1], scoreMatch[2])
			match.IsLive = true
		}

		// Parse time in play
		timeInPlayRegex := regexp.MustCompile(`<div\s+class="text-timeinplay"[^>]*>([^<]+)<\/div>`)
		if timeMatch := timeInPlayRegex.FindStringSubmatch(cardContent); len(timeMatch) > 1 {
			// Decode HTML entities (e.g., &#39; to ')
			decodedText := html.UnescapeString(timeMatch[1])
			match.TimeInPlay = strings.TrimSpace(decodedText)
			match.IsLive = true
		}

		// Check for live indicator
		if strings.Contains(cardContent, "live-indicator") {
			match.IsLive = true
		}

		// Parse match time and date
		matchTimeRegex := regexp.MustCompile(`<div\s+class="time"[^>]*><span>([^<]+)<\/span>\s*\|\s*<span>([^<]+)<\/span><\/div>`)
		if timeMatch := matchTimeRegex.FindStringSubmatch(cardContent); len(timeMatch) > 2 {
			match.Time = strings.TrimSpace(timeMatch[1])
			match.Date = strings.TrimSpace(timeMatch[2])
		}

		// Parse href
		hrefRegex := regexp.MustCompile(`<a\s+href="([^"]+)"[^>]*class="match-link-overlay"`)
		if hrefMatch := hrefRegex.FindStringSubmatch(cardContent); len(hrefMatch) > 1 {
			match.Href = hrefMatch[1]
		}

		// Only add match if it has minimum required data
		if match.League != "" && match.HomeTeam.Name != "" && match.AwayTeam.Name != "" {
			matches = append(matches, match)
			fmt.Printf("[Hoadao] Added match: %s vs %s (%s)\n", match.HomeTeam.Name, match.AwayTeam.Name, match.League)
		} else {
			fmt.Printf("[Hoadao] Skipped match - missing data: League=%s, Home=%s, Away=%s\n",
				match.League, match.HomeTeam.Name, match.AwayTeam.Name)
		}
	}

	fmt.Printf("[Hoadao] Total matches parsed: %d\n", len(matches))
	return matches
}

// generateHoadaoProvider generates the provider from parsed HTML
func generateHoadaoProvider(providerID, providerName, providerURL, providerColor, providerImageURL, providerDesc string) *classes.Provider {
	htmlContent, err := fetchHoadaoHTML()
	if err != nil {
		return nil
	}

	fmt.Printf("[Hoadao] Fetched HTML: %d bytes\n", len(htmlContent))
	matches := parseHoadaoMatches(htmlContent)

	// Group matches by sport type
	soccerMatches := []HoadaoMatch{}
	otherMatches := []HoadaoMatch{}

	for _, match := range matches {
		if match.SportType == "soccer" {
			soccerMatches = append(soccerMatches, match)
		} else {
			otherMatches = append(otherMatches, match)
		}
	}

	// Create channels from matches
	soccerChannels := []classes.Channel{}
	for _, match := range soccerMatches {
		channel := createHoadaoChannel(match)
		soccerChannels = append(soccerChannels, channel)
	}

	otherChannels := []classes.Channel{}
	for _, match := range otherMatches {
		channel := createHoadaoChannel(match)
		otherChannels = append(otherChannels, channel)
	}

	groups := []classes.Group{}

	if len(soccerChannels) > 0 {
		groups = append(groups, classes.Group{
			ID:         "soccer",
			Name:       "Bóng đá",
			Channels:   soccerChannels,
			Display:    classes.GroupDisplayHorizontal,
			GridNumber: services.IntPtr(2),
		})
	}

	if len(otherChannels) > 0 {
		groups = append(groups, classes.Group{
			ID:         "other",
			Name:       "Môn khác",
			Channels:   otherChannels,
			Display:    classes.GroupDisplayHorizontal,
			GridNumber: services.IntPtr(2),
		})
	}

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)

	groups = append(groups, *relatedGroup)

	groupsPtr := &groups
	return &classes.Provider{
		Id:          providerID,
		Url:         providerURL,
		Name:        providerName,
		Color:       &providerColor,
		Description: &providerDesc,
		Image: &interfaces.IImage{
			URL: providerImageURL,
		},
		Groups: groupsPtr,
		Notice: services.CreateStandardNotice(),
		Option: &classes.ProviderOption{
			SaveHistory:       services.BoolPtr(false),
			SaveSearchHistory: services.BoolPtr(false),
			SaveWishlist:      services.BoolPtr(false),
		},
	}
}

// createHoadaoChannel creates a channel from a Hoadao match
func createHoadaoChannel(match HoadaoMatch) classes.Channel {
	// Generate match ID from href
	matchID := strings.TrimPrefix(match.Href, "/")
	if matchID == "" {
		matchID = fmt.Sprintf("%s-%s-%d", match.HomeTeam.NameShort, match.AwayTeam.NameShort, time.Now().Unix())
	}

	// Create labels
	labels := []interfaces.ILabelData{}

	// BLV label - bottom-left position
	if match.BLVName != "" {
		labels = append(labels, interfaces.ILabelData{
			Text:      match.BLVName,
			Color:     services.StringPtr("#0066FF"), // Blue background
			TextColor: services.StringPtr("#FFFFFF"),
			Position:  interfaces.PositionBottomLeft,
		})
	}

	// Live/Score label - center position
	if match.IsLive {
		if match.Score != "" {
			labels = append(labels, interfaces.ILabelData{
				Text:      match.Score,
				Color:     services.StringPtr("#00AA00"), // Dark green
				TextColor: services.StringPtr("#FFFFFF"),
				Position:  interfaces.PositionCenter,
			})
		}
		// Time in play - also center position (hide if "Chưa Bắt Đầu")
		if match.TimeInPlay != "" && match.TimeInPlay != "Chưa Bắt Đầu" {
			labels = append(labels, interfaces.ILabelData{
				Text:      match.TimeInPlay,
				Color:     services.StringPtr("#FF0000"), // Red for live
				TextColor: services.StringPtr("#FFFFFF"),
				Position:  interfaces.PositionCenter,
			})
		}
	}

	// Generate image
	imageURL := generateHoadaoChannelImage(match)

	// Create title
	title := fmt.Sprintf("%s vs %s", match.HomeTeam.Name, match.AwayTeam.Name)

	displayCover := interfaces.ImageDisplayCover
	shapeSquare := interfaces.ImageShapeSquare

	image := &interfaces.IImage{
		URL:     imageURL,
		Display: &displayCover,
		Shape:   &shapeSquare,
		Width:   services.IntPtr(640),
		Height:  services.IntPtr(480),
	}

	// Create source with provider name
	providerName := os.Getenv("HOADAO_NAME")
	if providerName == "" {
		providerName = "Hoa Đào TV"
	}

	// Get server domain
	serverDomain := services.GetServerDomain()

	// Create stream with BLV name and remote for stream links
	streamRemote := &interfaces.IRemoteData{
		URL: fmt.Sprintf("%s/hoadao/stream/%s", serverDomain, matchID),
	}

	stream := classes.Stream{
		ID:         fmt.Sprintf("%s-stream", matchID),
		Name:       match.BLVName,
		RemoteData: streamRemote,
	}

	// Create content with channel name and streams
	content := classes.Content{
		ID:      fmt.Sprintf("%s-content", matchID),
		Name:    title,
		Streams: []classes.Stream{stream},
	}

	// Create source
	source := classes.Source{
		ID:       fmt.Sprintf("%s-source", matchID),
		Name:     providerName,
		Contents: []classes.Content{content},
	}

	sources := []classes.Source{source}

	channel := classes.Channel{
		ID:      matchID,
		Name:    title,
		Image:   image,
		Labels:  labels,
		Sources: sources,
		Type:    classes.ChannelTypeSingle,
		Display: classes.ChannelDisplayThumbnailOnly,
	}

	return channel
}

// generateHoadaoChannelImage generates an image for Hoadao channel
func generateHoadaoChannelImage(match HoadaoMatch) string {
	// Parse time and date
	now := time.Now()
	matchTime := now // Default to now

	// Try to parse time from match.Time (format like "21:00")
	if match.Time != "" {
		timeParts := strings.Split(match.Time, ":")
		if len(timeParts) == 2 {
			// Create a time with today's date
			matchTime = time.Date(now.Year(), now.Month(), now.Day(),
				parseTimeInt(timeParts[0]), parseTimeInt(timeParts[1]), 0, 0, time.Local)
		}
	}

	// Format date
	dateStr := match.Date
	if dateStr == "" && match.Time != "" {
		// If no date provided, use formatted date
		dateStr = matchTime.Format("02/01")
	}

	// Generate image using the image service
	return services.GenerateChannelImage(
		"hoadao",
		match.League,
		match.HomeTeam.Name,
		match.HomeTeam.Logo,
		match.AwayTeam.Name,
		match.AwayTeam.Logo,
		matchTime,
		&dateStr,
	)
}

// parseTimeInt safely parses string to int for time
func parseTimeInt(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}

// GetHoadaoStreamLinks returns stream links for a specific match
func GetHoadaoStreamLinks(matchID string) (*classes_result.RemoteStreamResult, error) {
	// Fetch the match page HTML
	matchURL := fmt.Sprintf("%s%s", constants.HOADAO_BASE_URL, matchID)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", matchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	htmlContent := string(body)

	// Parse stream links from the HTML
	// Look for pattern: const/let/var serverStreamLinks = {...}
	streamLinksRegex := regexp.MustCompile(`(?:let|const|var)\s+serverStreamLinks\s*=\s*(\{[^;]+\})`)
	streamMatch := streamLinksRegex.FindStringSubmatch(htmlContent)

	if len(streamMatch) < 2 {
		// No stream links found, return empty result
		return &classes_result.RemoteStreamResult{
			StreamLinks: []classes.StreamLink{},
		}, nil
	}

	// Parse available modes (optional, for reference)
	// modesRegex := regexp.MustCompile(`let\s+availableModes\s*=\s*\[([^\]]+)\]`)
	// modesMatch := modesRegex.FindStringSubmatch(htmlContent)

	// Extract individual stream URLs from the JSON-like string
	streamLinks := []classes.StreamLink{}
	linksData := streamMatch[1]

	// Parse each mode's URL (include all modes from availableModes)
	modes := []string{"sd", "hd", "fullhd", "flv", "flv2", "ndsd", "ndhd", "emulator"}

	// First, check if fullhd has a valid URL to determine default
	fullhdRegex := regexp.MustCompile(`"fullhd"\s*:\s*"([^"]+)"`)
	fullhdMatch := fullhdRegex.FindStringSubmatch(linksData)
	hasValidFullHD := len(fullhdMatch) > 1 && fullhdMatch[1] != ""

	var comments []classes.Comment
	showComments := false

	// Collect all potential chat URLs to avoid duplicates while prioritizing names
	var defaultChatURL, mainChatURL, roomChatURL string

	// Primary chat iframe
	chatIframeRegex := regexp.MustCompile(`id="chat-iframe"\s+src="([^"]+)"`)
	if match := chatIframeRegex.FindStringSubmatch(htmlContent); len(match) > 1 {
		defaultChatURL = match[1]
	}

	// Main channel chat (btnMainChannel)
	mainChatRegex := regexp.MustCompile(`btnMainChannel\.addEventListener\([\s\S]*?(?:setAttribute\('data-src',\s*|src\s*=\s*)'([^']+)'`)
	if match := mainChatRegex.FindStringSubmatch(htmlContent); len(match) > 1 {
		mainChatURL = match[1]
	}

	// Room channel chat (btnRoomChannel)
	roomChatRegex := regexp.MustCompile(`btnRoomChannel\.addEventListener\([\s\S]*?(?:setAttribute\('data-src',\s*|src\s*=\s*)'([^']+)'`)
	if match := roomChatRegex.FindStringSubmatch(htmlContent); len(match) > 1 {
		roomChatURL = match[1]
	}

	// Build comments slice with priority: Main -> Room -> Default
	if mainChatURL != "" {
		comments = append(comments, GetHoadaoComments("Kênh Chính", mainChatURL)...)
		showComments = true
	}
	if roomChatURL != "" {
		comments = append(comments, GetHoadaoComments("Kênh Room", roomChatURL)...)
		showComments = true
	}

	// Add default chat only if it's unique or we have no channels yet
	if defaultChatURL != "" && defaultChatURL != mainChatURL && defaultChatURL != roomChatURL {
		name := "Chat Mặc Định"
		if len(comments) == 0 {
			name = "Chat"
		}
		comments = append(comments, GetHoadaoComments(name, defaultChatURL)...)
		showComments = true
	}

	for _, mode := range modes {
		// Look for pattern: "mode":"url"
		modeRegex := regexp.MustCompile(fmt.Sprintf(`"%s"\s*:\s*"([^"]+)"`, mode))
		modeMatch := modeRegex.FindStringSubmatch(linksData)

		if len(modeMatch) > 1 && modeMatch[1] != "" {
			// Create referer using the mode key directly
			referer := fmt.Sprintf(constants.HOADAO_REFERER, matchID, mode)

			// Determine stream type based on URL
			streamType := classes.StreamLinkTypeHLS
			if strings.Contains(modeMatch[1], "tracker-hd") || strings.Contains(modeMatch[1], "emulator") {
				// Skip emulator/tracker links as they're not direct streams
				continue
			}
			// Note: FLV files will also use HLS type as there's no specific FLV type available

			// Create display name
			displayName := "Full HD"
			switch mode {
			case "sd":
				displayName = "SD"
			case "hd":
				displayName = "HD"
			case "flv":
				displayName = "FLV 1"
			case "flv2":
				displayName = "FLV 2"
			case "ndsd":
				displayName = "SD (ND)"
			case "ndhd":
				displayName = "HD (ND)"
			}

			// Set default: fullhd if available, otherwise first stream
			isDefault := false
			if hasValidFullHD {
				isDefault = (mode == "fullhd")
			} else {
				isDefault = (len(streamLinks) == 0) // First valid stream is default
			}

			streamLink := classes.StreamLink{
				ID:      fmt.Sprintf("hoadao-%s", mode),
				Name:    displayName,
				URL:     modeMatch[1],
				Type:    streamType,
				Default: isDefault,
				RequestHeaders: []interfaces.IRequestHeaderRow{
					{
						Key:   "Referer",
						Value: referer,
					},
				},
				ShowComments: &showComments,
			}
			if len(comments) > 0 {
				streamLink.Comments = comments
			}
			streamLinks = append(streamLinks, streamLink)
		}
	}

	// If no links found, return empty
	if len(streamLinks) == 0 {
		return &classes_result.RemoteStreamResult{
			StreamLinks: []classes.StreamLink{},
		}, nil
	}

	result := &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}

	return result, nil
}

// Get Sport type emoji
func getSportEmoji(sport string) string {
	switch sport {
	case "soccer":
		return "⚽"
	case "basketball":
		return "🏀"
	case "volleyball":
		return "🏐"
	case "vothuat":
		return "🥊"
	case "esports":
		return "🎮"
	default:
		return ""
	}
}

// Get Comment for each Streamlink
func GetHoadaoComments(name string, chatIframeRegex string) []classes.Comment {
	return []classes.Comment{
		{
			Name: name,
			URL:  chatIframeRegex,
		},
	}
}
