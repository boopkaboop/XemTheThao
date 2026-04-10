package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

// Luong Son TV API structures based on luongson_api.txt
type LuongSonResponse struct {
	ContentType        interface{} `json:"contentType"`
	SerializerSettings interface{} `json:"serializerSettings"`
	StatusCode         int         `json:"statusCode"`
	Value              struct {
		Success bool                `json:"success"`
		Datas   []LuongSonMatchData `json:"datas"`
	} `json:"value"`
}

type LuongSonMatchData struct {
	LeagueLogo           *string                `json:"leagueLogo"`
	AwayName             string                 `json:"awayName"`
	HomeName             string                 `json:"homeName"`
	HomeLogo             string                 `json:"homeLogo"`
	AwayLogo             string                 `json:"awayLogo"`
	AwayScore            int                    `json:"awayScore"`
	HomeScore            int                    `json:"homeScore"`
	MatchID              string                 `json:"matchId"`
	RefMatchID           string                 `json:"refMatchId"`
	TheSportsUUID        *string                `json:"thesportsUuid"`
	LiveGame             bool                   `json:"liveGame"`
	IsLiveHomePage       bool                   `json:"isLiveHomePage"`
	MatchTime            int64                  `json:"matchTime"`
	Status               int                    `json:"status"`
	ViewNumber           int                    `json:"viewNumber"`
	CommentatorID        int                    `json:"commentatorId"`
	HalfStartTime        int64                  `json:"halfStartTime"`
	LeagueName           string                 `json:"leagueName"`
	Commentator          string                 `json:"commentator"`
	LeagueShortName      string                 `json:"leagueShortName"`
	LeagueColor          string                 `json:"leagueColor"`
	Avatar               string                 `json:"avatar"`
	CommentatorSortOrder int                    `json:"commentatorSortOrder"`
	LiveScoreRefs        []LuongSonLiveScoreRef `json:"liveScoreRefs"`
}

type LuongSonLiveScoreRef struct {
	MatchID     string `json:"matchId"`
	Commentator string `json:"commentator"`
	Avatar      string `json:"avatar"`
	SortOrder   int    `json:"sortOrder"`
	Status      int    `json:"status"`
	IsOnline    bool   `json:"isOnline"`
}

type LuongSonMatchDetailResponse struct {
	ContentType        interface{} `json:"contentType"`
	SerializerSettings interface{} `json:"serializerSettings"`
	StatusCode         int         `json:"statusCode"`
	Value              struct {
		Success bool                    `json:"success"`
		Datas   LuongSonMatchDetailData `json:"datas"` // Note: API uses "datas" not "data"
	} `json:"value"`
}

type LuongSonMatchDetailData struct {
	ID                   int                    `json:"id"`
	MatchID              string                 `json:"matchId"`
	LeagueName           string                 `json:"leagueName"`
	LeagueShortName      string                 `json:"leagueShortName"`
	LeagueColor          string                 `json:"leagueColor"`
	IsLeague             bool                   `json:"isLeague"`
	MatchIDRedirect      *string                `json:"matchIdRedirect"`
	MatchTime            int64                  `json:"matchTime"`
	HalfStartTime        int64                  `json:"halfStartTime"`
	Status               int                    `json:"status"`
	LeagueID             string                 `json:"leagueId"`
	HomeID               string                 `json:"homeId"`
	HomeName             string                 `json:"homeName"`
	AwayID               string                 `json:"awayId"`
	AwayName             string                 `json:"awayName"`
	HomeScore            int                    `json:"homeScore"`
	AwayScore            int                    `json:"awayScore"`
	HomeHalfScore        int                    `json:"homeHalfScore"`
	CommentatorID        int                    `json:"commentatorId"`
	AwayHalfScore        int                    `json:"awayHalfScore"`
	UpdateTime           int64                  `json:"updateTime"`
	SortOrder            int                    `json:"sortOrder"`
	CreateAt             string                 `json:"createAt"`
	Commentator          string                 `json:"commentator"`
	IsLiveHomePage       bool                   `json:"isLiveHomePage"`
	HasLineup            bool                   `json:"hasLineup"`
	IsCustom             bool                   `json:"isCustom"`
	LinkLive             string                 `json:"linkLive"`
	LinkLiveFlv          string                 `json:"linkLiveFlv"`
	AwayLogo             string                 `json:"awayLogo"`
	HomeLogo             string                 `json:"homeLogo"`
	RefMatchID           string                 `json:"refMatchId"`
	IsDisplayHomePage    bool                   `json:"isDisplayHomePage"`
	LiveGame             bool                   `json:"liveGame"`
	TheSportsUUID        *string                `json:"thesportsUuid"`
	CanPlay              bool                   `json:"canPlay"`
	CdnURL               *string                `json:"cdnUrl"`
	EuropeOddDraw        *float64               `json:"europeOddDraw"`
	EuropeOddHome        *float64               `json:"europeOddHome"`
	EuropeOddAway        *float64               `json:"europeOddAway"`
	Avatar               *string                `json:"avatar"`
	CommentatorSortOrder int                    `json:"commentatorSortOrder"`
	LiveScoreRefs        []LuongSonLiveScoreRef `json:"liveScoreRefs"`
	ListCommentators     []LuongSonCommentator  `json:"listCommentators"`
	FollowCount          int                    `json:"followCount"`
	PageName             string                 `json:"pageName"`
	ViewNumber           int                    `json:"viewNumber"`
	PhoneNumber          string                 `json:"phoneNumber"`
}

type LuongSonCommentator struct {
	MatchID       string `json:"matchId"`
	Commentator   string `json:"commentator"`
	Avatar        string `json:"avatar"`
	FollowBLV     int    `json:"followBLV"`
	CommentatorID int    `json:"commentatorId"`
	IsOnline      bool   `json:"isOnline"`
}

// GetLuongSonProvider returns the Luong Son TV provider
// Uses services.GetServerDomain() which automatically checks for request-scoped base URL
func GetLuongSonProvider() *classes.Provider {
	// Get configuration from environment variables
	providerID := constants.LUONGSON_ID
	providerName := constants.LUONGSON_NAME
	providerURL := services.GetProviderURL(constants.LUONGSON_PARAM, "/luongson")
	providerColor := constants.LUONGSON_COLOR
	providerImageURL := services.ResolveImageURL(constants.LUONGSON_IMAGE_URL)
	providerDesc := constants.LUONGSON_DESC

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)

	// Create groups array and add related providers group
	groups := []classes.Group{*relatedGroup}

	return &classes.Provider{
		Id:          providerID,
		Url:         providerURL,
		Name:        providerName,
		Color:       &providerColor,
		Description: &providerDesc,
		Image: &interfaces.IImage{
			URL: providerImageURL,
		},
		Channels: getLuongSonChannels(),
		Groups:   &groups,
		Notice:   services.CreateStandardNotice(),
		Option: &classes.ProviderOption{
			SaveHistory:       ptrBoolBunChar(false),
			SaveSearchHistory: ptrBoolBunChar(false),
			SaveWishlist:      ptrBoolBunChar(false),
		},
	}
}

// getLuongSonChannels fetches and converts Luong Son matches to channels
func getLuongSonChannels() *[]classes.Channel {
	response, err := fetchLuongSonMatches()
	if err != nil {
		return &[]classes.Channel{}
	}

	if !response.Value.Success {
		return &[]classes.Channel{}
	}

	channels := make([]classes.Channel, 0, len(response.Value.Datas))

	for _, match := range response.Value.Datas {
		channel := convertLuongSonMatchToChannel(match)
		channels = append(channels, channel)
	}

	return &channels
}

// fetchLuongSonMatches fetches matches from Luong Son API
func fetchLuongSonMatches() (*LuongSonResponse, error) {
	resp, err := http.Get(constants.LUONGSON_API_URL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Luong Son matches: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Luong Son API returned status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read Luong Son response: %v", err)
	}

	var response LuongSonResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse Luong Son response: %v", err)
	}

	return &response, nil
}

// convertLuongSonMatchToChannel converts a Luong Son match to a Channel
func convertLuongSonMatchToChannel(match LuongSonMatchData) classes.Channel {
	// Generate channel ID
	channelID := fmt.Sprintf("luongson-%s", match.MatchID)

	// Create match title
	matchTitle := fmt.Sprintf("%s vs %s", match.HomeName, match.AwayName)

	// Create description with league and time
	// Convert UTC timestamp to GMT+7
	gmt7 := time.FixedZone("GMT+7", 7*60*60)
	matchTime := time.Unix(match.MatchTime, 0).In(gmt7)
	description := fmt.Sprintf("%s • %s", match.LeagueName, matchTime.Format("15:04"))

	// Create labels
	var labels []interfaces.ILabelData

	// Add live label if match is live
	if match.IsLiveHomePage {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionTopLeft,
			Text:      "● Live",
			Color:     "#FF0000", // Red
			TextColor: "#FFFFFF", // White
		})

		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionCenter,
			Text:      fmt.Sprintf("%d - %d", match.HomeScore, match.AwayScore),
			Color:     "#28a745", // Green
			TextColor: "#FFFFFF", // White
		})
	}

	// Add commentator count label, show commentator if commentator count is 1
	commentatorCount := len(match.LiveScoreRefs)
	if commentatorCount == 1 {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionBottomLeft,
			Text:      match.LiveScoreRefs[0].Commentator,
			Color:     "#4900A8", // Purple
			TextColor: "#FFFFFF", // White
		})
	} else if commentatorCount >= 2 {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionBottomLeft,
			Text:      fmt.Sprintf("%d BLV", commentatorCount),
			Color:     "#0066CC", // Blue
			TextColor: "#FFFFFF", // White
		})
	}

	// Generate image for the channel
	imageURL := generateLuongSonChannelImage(match)

	// Get server configuration - uses services.GetServerDomain() which checks request-scoped base URL
	serverDomain := services.GetServerDomain()
	endpointPath := constants.LUONGSON_PARAM

	// Create sources and streams based on liveScoreRefs (each ref is a stream/commentator)
	var sources []classes.Source

	// Group all streams under one source
	source := classes.Source{
		ID:   fmt.Sprintf("luongson-streams-%s", match.MatchID),
		Name: "Lương Sơn TV",
	}

	// Create content that contains streams directly
	content := classes.Content{
		ID:   fmt.Sprintf("luongson-content-%s", match.MatchID),
		Name: matchTitle,
	}

	// Create streams directly from liveScoreRefs (each ref is a stream)
	var streams []classes.Stream
	for _, ref := range match.LiveScoreRefs {
		stream := classes.Stream{
			ID:   ref.MatchID,     // stream.id is matchId
			Name: ref.Commentator, // stream.name is commentator
			RemoteData: &interfaces.IRemoteData{ // stream must has remote data
				URL: fmt.Sprintf("%s%s/stream/%s", serverDomain, endpointPath, ref.MatchID),
			},
		}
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

// generateLuongSonChannelImage generates an image URL for the Luong Son channel
func generateLuongSonChannelImage(match LuongSonMatchData) string {
	// Convert Unix timestamp to time (GMT+7)
	gmt7 := time.FixedZone("GMT+7", 7*60*60)
	matchTime := time.Unix(match.MatchTime, 0).In(gmt7)

	// Format date as DD/MM
	dateStr := matchTime.Format("02/01")

	// Generate image using the image service
	return services.GenerateChannelImage(
		"luongson",
		match.LeagueName,
		match.HomeName,
		match.HomeLogo,
		match.AwayName,
		match.AwayLogo,
		matchTime,
		&dateStr,
	)
}

// GetLuongSonStreamLinks returns stream links for a specific match ID
func GetLuongSonStreamLinks(matchID string) ([]classes.StreamLink, error) {
	// Get match details from API
	matchDetail, err := fetchLuongSonMatchDetail(matchID)
	if err != nil {
		return nil, fmt.Errorf("failed to get match detail: %v", err)
	}

	if !matchDetail.Value.Success {
		return nil, fmt.Errorf("API returned success=false for matchID: %s", matchID)
	}

	var streamLinks []classes.StreamLink

	// Create HLS stream link if available
	if matchDetail.Value.Datas.LinkLive != "" {
		hlsLink := classes.StreamLink{
			ID:      fmt.Sprintf("luongson-hls-%s", matchID),
			Name:    "HLS",
			Type:    classes.StreamLinkTypeHLS,
			Default: true,
			URL:     matchDetail.Value.Datas.LinkLive,
		}
		streamLinks = append(streamLinks, hlsLink)
	}

	// Create FLV stream link if available
	if matchDetail.Value.Datas.LinkLiveFlv != "" {
		flvLink := classes.StreamLink{
			ID:      fmt.Sprintf("luongson-flv-%s", matchID),
			Name:    "FLV",
			Type:    classes.StreamLinkTypeHLS,              // Both use HLS type as per API docs
			Default: matchDetail.Value.Datas.LinkLive == "", // Default if no HLS
			URL:     matchDetail.Value.Datas.LinkLiveFlv,
		}
		streamLinks = append(streamLinks, flvLink)
	}

	// If no stream links found, return an error for debugging
	if len(streamLinks) == 0 {
		return nil, fmt.Errorf("no stream links found for matchID: %s, LinkLive: '%s', LinkLiveFlv: '%s'",
			matchID, matchDetail.Value.Datas.LinkLive, matchDetail.Value.Datas.LinkLiveFlv)
	}

	return streamLinks, nil
}

// fetchLuongSonMatchDetail fetches match details from Luong Son API
func fetchLuongSonMatchDetail(matchID string) (*LuongSonMatchDetailResponse, error) {
	url := fmt.Sprintf(constants.LUONGSON_MATCH_URL, matchID)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch match detail for %s: %v", matchID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Luong Son API returned status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read match detail response: %v", err)
	}

	var response LuongSonMatchDetailResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse match detail response: %v", err)
	}

	return &response, nil
}
