package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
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

// QueChoa data structures extracted from Next.js RSC payload

type QueChoaTeam struct {
	Name  string `json:"name"`
	Logo  string `json:"logo"`
	Score int    `json:"score"`
}

type QueChoaCommentator struct {
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	CustomCommentatorLabel *string `json:"customCommentatorLabel"`
	Avatar                 string  `json:"avatar"`
	IsPrimary              bool    `json:"isPrimary"`
}

type QueChoaCommentatorWithStreams struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Username   string             `json:"username"`
	Image      string             `json:"image"`
	StreamUrls []QueChoaStreamURL `json:"streamUrls"`
}

type QueChoaStreamURL struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type QueChoaMatchInfo struct {
	Half     string  `json:"half"`
	Minute   string  `json:"minute"`
	Progress float64 `json:"progress"`
}

type QueChoaMatch struct {
	Slug                   string               `json:"slug"`
	IsLive                 bool                 `json:"isLive"`
	IsHot                  bool                 `json:"isHot"`
	Status                 string               `json:"status"`
	StartTime              string               `json:"startTime"`
	League                 string               `json:"league"`
	LeagueIcon             string               `json:"leagueIcon"`
	TeamA                  QueChoaTeam          `json:"teamA"`
	TeamB                  QueChoaTeam          `json:"teamB"`
	Commentator            *QueChoaCommentator  `json:"commentator"`
	AdditionalCommentators int                  `json:"additionalCommentators"`
	AllCommentators        []QueChoaCommentator `json:"allCommentators"`
	MatchInfo              *QueChoaMatchInfo    `json:"matchInfo"`
}

var (
	quechoaCacheMutex     sync.RWMutex
	quechoaCacheTime      time.Time
	quechoaCachedProvider *classes.Provider
)

// GetQuechoaProvider returns the Quechoa provider with parsed RSC data
func GetQuechoaProvider() *classes.Provider {
	quechoaCacheMutex.RLock()
	if time.Since(quechoaCacheTime) < 5*time.Minute && quechoaCachedProvider != nil {
		defer quechoaCacheMutex.RUnlock()
		return quechoaCachedProvider
	}
	quechoaCacheMutex.RUnlock()

	quechoaCacheMutex.Lock()
	defer quechoaCacheMutex.Unlock()

	// Double-check after acquiring write lock
	if time.Since(quechoaCacheTime) < 5*time.Minute && quechoaCachedProvider != nil {
		return quechoaCachedProvider
	}

	provider := generateQuechoaProvider()
	quechoaCachedProvider = provider
	quechoaCacheTime = time.Now()

	return provider
}

func generateQuechoaProvider() *classes.Provider {
	providerID := constants.QUECHOA_ID
	providerName := constants.QUECHOA_NAME
	providerURL := services.GetProviderURL(constants.QUECHOA_PARAM, "/quechoa")
	providerColor := constants.QUECHOA_COLOR
	providerImageURL := services.ResolveImageURL(constants.QUECHOA_IMAGE_URL)
	providerDesc := constants.QUECHOA_DESC

	// Fetch and parse matches from homepage
	matches, err := fetchQuechoaMatches()
	if err != nil {
		fmt.Printf("[QueChoa] Error fetching matches: %v\n", err)
		// Return empty provider on error
		emptyGroups := []classes.Group{}
		relatedGroup := services.CreateGroupForRelatedProviders(providerID)
		emptyGroups = append(emptyGroups, *relatedGroup)
		return &classes.Provider{
			Id:          providerID,
			Url:         providerURL,
			Name:        providerName,
			Color:       &providerColor,
			Description: &providerDesc,
			Image:       &interfaces.IImage{URL: providerImageURL},
			Groups:      &emptyGroups,
			Notice:      services.CreateStandardNotice(),
			Option: &classes.ProviderOption{
				SaveHistory:       services.BoolPtr(false),
				SaveSearchHistory: services.BoolPtr(false),
				SaveWishlist:      services.BoolPtr(false),
			},
		}
	}

	fmt.Printf("[QueChoa] Fetched %d matches\n", len(matches))

	// Sort: live first, then hot, then by start time
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].IsLive != matches[j].IsLive {
			return matches[i].IsLive
		}
		if matches[i].IsHot != matches[j].IsHot {
			return matches[i].IsHot
		}
		return matches[i].StartTime < matches[j].StartTime
	})

	// Convert matches to channels
	var channels []classes.Channel
	for _, match := range matches {
		channel := createQuechoaChannel(match)
		channels = append(channels, channel)
	}

	// Create groups
	groups := []classes.Group{}

	if len(channels) > 0 {
		groups = append(groups, classes.Group{
			ID:         "featured",
			Name:       "Tâm điểm",
			Channels:   channels,
			Display:    classes.GroupDisplayVertical,
			GridNumber: services.IntPtr(2),
		})
	}

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)
	groups = append(groups, *relatedGroup)

	return &classes.Provider{
		Id:          providerID,
		Url:         providerURL,
		Name:        providerName,
		Color:       &providerColor,
		Description: &providerDesc,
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

// fetchQuechoaHTML fetches the HTML content
func fetchQuechoaHTML() (string, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest("GET", constants.QUECHOA_BASE_URL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", constants.USER_AGENT)
	req.Header.Set("Accept", constants.ACCEPT)
	req.Header.Set("Accept-Language", constants.ACCEPT_LANGUAGE)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// fetchQuechoaMatches fetches and parses match data from the quechoa homepage RSC payload
func fetchQuechoaMatches() ([]QueChoaMatch, error) {
	htmlContent, err := fetchQuechoaHTML()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch HTML: %v", err)
	}

	fmt.Printf("[QueChoa] Fetched HTML: %d bytes\n", len(htmlContent))

	return parseQuechoaRSCPayload(htmlContent)
}

// parseQuechoaRSCPayload extracts match data from Next.js RSC payload in HTML
func parseQuechoaRSCPayload(htmlContent string) ([]QueChoaMatch, error) {
	var matches []QueChoaMatch

	// Extract all self.__next_f.push([1, "..."]) payloads
	rscRegex := regexp.MustCompile(`self\.__next_f\.push\(\[1,\s*"((?:[^"\\]|\\.)*)"\]\)`)
	rscMatches := rscRegex.FindAllStringSubmatch(htmlContent, -1)

	if len(rscMatches) == 0 {
		return nil, fmt.Errorf("no RSC payload found in HTML")
	}

	// Concatenate all RSC payload segments
	var rscPayload strings.Builder
	for _, m := range rscMatches {
		if len(m) > 1 {
			rscPayload.WriteString(m[1])
		}
	}

	fullPayload := rscPayload.String()

	// Parse match data from the RSC payload
	// Matches appear as props to the match card component ($L30)
	// Pattern: "$L30","slug-name",{"slug":"...","isLive":...,"teamA":{...},...}
	matchRegex := regexp.MustCompile(`\\"slug\\":\\"([^"\\]+)\\"[^}]*?\\"isLive\\":(true|false)[^}]*?\\"isHot\\":(true|false)[^}]*?\\"status\\":\\"([^"\\]+)\\"[^}]*?\\"startTime\\":\\"\$D([^"\\]+)\\"[^}]*?\\"league\\":\\"([^"\\]*)\\"`)
	matchResults := matchRegex.FindAllStringSubmatch(fullPayload, -1)

	// Track seen slugs to avoid duplicates
	seenSlugs := make(map[string]bool)

	for _, m := range matchResults {
		if len(m) < 7 {
			continue
		}

		slug := m[1]
		if seenSlugs[slug] {
			continue
		}
		seenSlugs[slug] = true

		match := QueChoaMatch{
			Slug:      slug,
			IsLive:    m[2] == "true",
			IsHot:     m[3] == "true",
			Status:    m[4],
			StartTime: m[5],
			League:    unescapeRSC(m[6]),
		}

		// Extract leagueIcon for this match
		leagueIconRegex := regexp.MustCompile(`\\"slug\\":\\"` + regexp.QuoteMeta(slug) + `\\"[^}]*?\\"leagueIcon\\":\\"([^"\\]+)\\"`)
		if leagueIconMatch := leagueIconRegex.FindStringSubmatch(fullPayload); len(leagueIconMatch) > 1 {
			match.LeagueIcon = unescapeRSC(leagueIconMatch[1])
		}

		// Extract team data - find the block for this specific match
		// Use a broader regex to capture the entire match block
		matchBlockRegex := regexp.MustCompile(`\\"slug\\":\\"` + regexp.QuoteMeta(slug) + `\\"[^]]*?\\"teamA\\":\{[^}]*?\\"name\\":\\"([^"\\]*)\\"[^}]*?\\"logo\\":\\"([^"\\]*)\\"[^}]*?\\"score\\":(\d+)\}[^]]*?\\"teamB\\":\{[^}]*?\\"name\\":\\"([^"\\]*)\\"[^}]*?\\"logo\\":\\"([^"\\]*)\\"[^}]*?\\"score\\":(\d+)\}`)
		if teamMatch := matchBlockRegex.FindStringSubmatch(fullPayload); len(teamMatch) > 6 {
			match.TeamA = QueChoaTeam{
				Name:  unescapeRSC(teamMatch[1]),
				Logo:  unescapeRSC(teamMatch[2]),
				Score: parseInt(teamMatch[3]),
			}
			match.TeamB = QueChoaTeam{
				Name:  unescapeRSC(teamMatch[4]),
				Logo:  unescapeRSC(teamMatch[5]),
				Score: parseInt(teamMatch[6]),
			}
		}

		// Extract commentator data
		commentatorRegex := regexp.MustCompile(`\\"slug\\":\\"` + regexp.QuoteMeta(slug) + `\\"[^]]*?\\"commentator\\":\{[^}]*?\\"id\\":\\"([^"\\]*)\\"[^}]*?\\"name\\":\\"([^"\\]*)\\"[^}]*?\\"avatar\\":\\"([^"\\]*)\\"`)
		if commentatorMatch := commentatorRegex.FindStringSubmatch(fullPayload); len(commentatorMatch) > 3 {
			match.Commentator = &QueChoaCommentator{
				ID:     unescapeRSC(commentatorMatch[1]),
				Name:   unescapeRSC(commentatorMatch[2]),
				Avatar: unescapeRSC(commentatorMatch[3]),
			}
		}

		// Extract matchInfo for live matches
		if match.IsLive {
			matchInfoRegex := regexp.MustCompile(`\\"slug\\":\\"` + regexp.QuoteMeta(slug) + `\\"[^]]*?\\"matchInfo\\":\{[^}]*?\\"half\\":\\"([^"\\]*)\\"[^}]*?\\"minute\\":\\"([^"\\]*)\\"`)
			if infoMatch := matchInfoRegex.FindStringSubmatch(fullPayload); len(infoMatch) > 2 {
				match.MatchInfo = &QueChoaMatchInfo{
					Half:   unescapeRSC(infoMatch[1]),
					Minute: unescapeRSC(infoMatch[2]),
				}
			}
		}

		// Only add match if we have minimum required data
		if match.TeamA.Name != "" && match.TeamB.Name != "" {
			matches = append(matches, match)
			fmt.Printf("[QueChoa] Parsed match: %s vs %s (%s) [%s]\n",
				match.TeamA.Name, match.TeamB.Name, match.League, match.Status)
		}
	}

	fmt.Printf("[QueChoa] Total matches parsed: %d\n", len(matches))
	return matches, nil
}

// createQuechoaChannel creates a channel from a QueChoa match
func createQuechoaChannel(match QueChoaMatch) classes.Channel {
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

	// Score label (for live matches)
	if match.IsLive {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionCenter,
			Text:      fmt.Sprintf("%d - %d", match.TeamA.Score, match.TeamB.Score),
			Color:     "#28a745",
			TextColor: "#ffffff",
		})
	}

	// Minute label for live matches
	if match.MatchInfo != nil && match.MatchInfo.Minute != "" {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionCenter,
			Text:      match.MatchInfo.Minute,
			Color:     "#ff0000",
			TextColor: "#ffffff",
		})
	}

	// BLV (commentator) label
	if match.Commentator != nil && match.Commentator.Name != "" {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionBottomLeft,
			Text:      match.Commentator.Name,
			Color:     "#007bff",
			TextColor: "#ffffff",
		})
	}

	// Generate image
	imageURL := generateQuechoaChannelImage(match)

	// Create title
	title := fmt.Sprintf("%s vs %s", match.TeamA.Name, match.TeamB.Name)
	description := fmt.Sprintf("%s", match.League)

	// Create stream with remote data for stream links
	serverDomain := services.GetServerDomain()
	streamRemote := &interfaces.IRemoteData{
		URL: fmt.Sprintf("%s/quechoa/stream/%s", serverDomain, match.Slug),
	}

	streamName := "Live"
	if match.Commentator != nil && match.Commentator.Name != "" {
		streamName = match.Commentator.Name
	}

	stream := classes.Stream{
		ID:         fmt.Sprintf("%s-stream", match.Slug),
		Name:       streamName,
		RemoteData: streamRemote,
	}

	content := classes.Content{
		ID:      fmt.Sprintf("%s-content", match.Slug),
		Name:    title,
		Streams: []classes.Stream{stream},
	}

	providerName := constants.QUECHOA_NAME

	source := classes.Source{
		ID:       fmt.Sprintf("%s-source", match.Slug),
		Name:     providerName,
		Contents: []classes.Content{content},
	}

	displayCover := interfaces.ImageDisplayCover
	shapeSquare := interfaces.ImageShapeSquare

	return classes.Channel{
		ID:          match.Slug,
		Name:        title,
		Description: &description,
		Image: &interfaces.IImage{
			URL:     imageURL,
			Display: &displayCover,
			Shape:   &shapeSquare,
			Width:   services.IntPtr(640),
			Height:  services.IntPtr(480),
		},
		Labels:  labels,
		Type:    classes.ChannelTypeSingle,
		Display: classes.ChannelDisplayThumbnailOnly,
		Sources: []classes.Source{source},
	}
}

// generateQuechoaChannelImage generates an image for QueChoa channel
func generateQuechoaChannelImage(match QueChoaMatch) string {
	// Parse start time (format: "2026-03-11T12:15:00.000Z")
	matchTime, err := time.Parse("2006-01-02T15:04:05.000Z", match.StartTime)
	if err != nil {
		matchTime, err = time.Parse("2006-01-02T15:04:05Z", match.StartTime)
		if err != nil {
			matchTime = time.Now()
		}
	}

	// Convert to GMT+7
	gmt7Time := matchTime.Add(7 * time.Hour)

	// Format date as DD/MM
	dateStr := gmt7Time.Format("02/01")

	return services.GenerateChannelImage(
		"quechoa",
		match.League,
		match.TeamA.Name,
		match.TeamA.Logo,
		match.TeamB.Name,
		match.TeamB.Logo,
		gmt7Time,
		&dateStr,
	)
}

// GetQuechoaStreamLinks returns stream links for a specific match
func GetQuechoaStreamLinks(matchSlug string) (*classes_result.RemoteStreamResult, error) {
	// Fetch the match page HTML
	matchURL := fmt.Sprintf(constants.QUECHOA_MATCH_URL, matchSlug)

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest("GET", matchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", constants.USER_AGENT)
	req.Header.Set("Accept", constants.ACCEPT)
	req.Header.Set("Accept-Language", constants.ACCEPT_LANGUAGE)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	htmlContent := string(body)

	// Extract RSC payload
	rscRegex := regexp.MustCompile(`self\.__next_f\.push\(\[1,\s*"((?:[^"\\]|\\.)*)"\]\)`)
	rscMatches := rscRegex.FindAllStringSubmatch(htmlContent, -1)

	var rscPayload strings.Builder
	for _, m := range rscMatches {
		if len(m) > 1 {
			rscPayload.WriteString(m[1])
		}
	}

	fullPayload := rscPayload.String()

	// 1. Chỉ trích xuất payload thuộc về matchSlug hiện tại để tránh lấy stream của relatedMatches
	targetPayload := fullPayload
	matchBlockRegex := regexp.MustCompile(fmt.Sprintf(`\\"slug\\":\\"%s\\"([\s\S]*?)(?:\\"slug\\":|$)`, regexp.QuoteMeta(matchSlug)))
	if matchBlock := matchBlockRegex.FindStringSubmatch(fullPayload); len(matchBlock) > 1 {
		targetPayload = matchBlock[1]
	}

	// Extract stream URLs from commentators
	var streamLinks []classes.StreamLink
	seenURLs := make(map[string]bool) // 2. Map để loại bỏ các link trùng lặp

	// Find all commentators with stream URLs
	commentatorStreamRegex := regexp.MustCompile(`\\"name\\":\\"([^"\\]+)\\"[^}]*?\\"streamUrls\\":\[([^\]]+)\]`)
	commentatorMatches := commentatorStreamRegex.FindAllStringSubmatch(targetPayload, -1)

	for _, cm := range commentatorMatches {
		if len(cm) < 3 {
			continue
		}

		commentatorName := unescapeRSC(cm[1])
		streamUrlsStr := cm[2]

		// Parse individual stream URLs
		urlRegex := regexp.MustCompile(`\\"label\\":\\"([^"\\]+)\\"[^}]*?\\"url\\":\\"([^"\\]+)\\"`)
		urlMatches := urlRegex.FindAllStringSubmatch(streamUrlsStr, -1)

		for _, um := range urlMatches {
			if len(um) < 3 {
				continue
			}

			label := unescapeRSC(um[1])
			url := unescapeRSC(um[2])

			// Bỏ qua nếu URL này đã tồn tại
			if seenURLs[url] {
				continue
			}
			seenURLs[url] = true

			streamLink := classes.StreamLink{
				ID:      fmt.Sprintf("quechoa-%s-%s", strings.ToLower(commentatorName), strings.ToLower(label)),
				Name:    fmt.Sprintf("%s - %s", commentatorName, label),
				URL:     url,
				Type:    classes.StreamLinkTypeHLS,
				Default: len(streamLinks) == 0,
				RequestHeaders: []interfaces.IRequestHeaderRow{
					{
						Key:   "Referer",
						Value: constants.QUECHOA_REFERER,
					},
				},
			}
			streamLinks = append(streamLinks, streamLink)
		}
	}

	if len(streamLinks) == 0 {
		return &classes_result.RemoteStreamResult{
			StreamLinks: []classes.StreamLink{},
		}, nil
	}

	return &classes_result.RemoteStreamResult{
		StreamLinks: streamLinks,
	}, nil
}

// Helper functions

func unescapeRSC(s string) string {
	// Unescape common RSC escape sequences
	s = strings.ReplaceAll(s, `\\/`, "/")
	s = strings.ReplaceAll(s, `\\\"`, `"`)
	s = strings.ReplaceAll(s, `\\n`, "\n")
	s = strings.ReplaceAll(s, `\\t`, "\t")
	return s
}

func parseInt(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}

// Ensure json import is used
var _ = json.Marshal
