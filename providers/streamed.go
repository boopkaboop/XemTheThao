package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
	"XemTheThao/services"
)

// Cache structures
type CacheItem struct {
	Data      interface{}
	Timestamp time.Time
}

// Global cache
var streamedCache = make(map[string]CacheItem)
var streamedCacheMutex = &sync.RWMutex{}

// Cache TTL (5 minutes)
const streamedCacheTTL = 5 * time.Minute

// getFromCacheOrFetch retrieves data from cache or fetches it if not found/expired
func getFromCacheOrFetch(key string, fetchFunc func() (interface{}, error)) (interface{}, error) {
	// Check cache
	streamedCacheMutex.RLock()
	item, found := streamedCache[key]
	streamedCacheMutex.RUnlock()

	// If found in cache and not expired
	if found && time.Since(item.Timestamp) < streamedCacheTTL {
		return item.Data, nil
	}

	// If not in cache or expired, fetch new data
	data, err := fetchFunc()
	if err != nil {
		return nil, err
	}

	// Update cache
	streamedCacheMutex.Lock()
	streamedCache[key] = CacheItem{
		Data:      data,
		Timestamp: time.Now(),
	}
	streamedCacheMutex.Unlock()

	return data, nil
}

// invalidateCache removes a key from cache
func invalidateCache(key string) {
	streamedCacheMutex.Lock()
	delete(streamedCache, key)
	streamedCacheMutex.Unlock()
}

// Streamed API response structures
type StreamedSport struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type StreamedMatch struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Date     int64  `json:"date"`
	Poster   string `json:"poster,omitempty"`
	Popular  bool   `json:"popular"`
	Teams    *struct {
		Home *struct {
			Name  string `json:"name"`
			Badge string `json:"badge"`
		} `json:"home,omitempty"`
		Away *struct {
			Name  string `json:"name"`
			Badge string `json:"badge"`
		} `json:"away,omitempty"`
	} `json:"teams,omitempty"`
	Sources []struct {
		Source string `json:"source"`
		ID     string `json:"id"`
	} `json:"sources"`
}

type StreamedStream struct {
	ID       string `json:"id"`
	StreamNo int    `json:"streamNo"`
	Language string `json:"language"`
	HD       bool   `json:"hd"`
	EmbedURL string `json:"embedUrl"`
	Source   string `json:"source"`
}

// GetStreamedSports fetches all available sports from Streamed API
func GetStreamedSports() ([]StreamedSport, error) {
	cacheKey := "streamed_sports"
	cachedData, err := getFromCacheOrFetch(cacheKey, func() (interface{}, error) {
		resp, err := http.Get(constants.STREAMED_API_URL)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch sports: %v", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %v", err)
		}

		var sports []StreamedSport
		err = json.Unmarshal(body, &sports)
		if err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %v", err)
		}

		return sports, nil
	})

	if err != nil {
		return nil, err
	}

	sports, ok := cachedData.([]StreamedSport)
	if !ok {
		invalidateCache(cacheKey)
		return GetStreamedSports()
	}

	return sports, nil
}

// getStreamedMatches fetches matches for a specific sport
func getStreamedMatches(sportID string) ([]StreamedMatch, error) {
	cacheKey := fmt.Sprintf("streamed_matches_%s", sportID)
	cachedData, err := getFromCacheOrFetch(cacheKey, func() (interface{}, error) {
		url := fmt.Sprintf(constants.STREAMED_MATCH_URL, sportID)
		resp, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch matches for %s: %v", sportID, err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %v", err)
		}

		var matches []StreamedMatch
		err = json.Unmarshal(body, &matches)
		if err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %v", err)
		}

		return matches, nil
	})

	if err != nil {
		return nil, err
	}

	matches, ok := cachedData.([]StreamedMatch)
	if !ok {
		invalidateCache(cacheKey)
		return getStreamedMatches(sportID)
	}

	return matches, nil
}

// getStreamedStreams fetches streams for a specific match
func getStreamedStreams(source, matchID string) ([]StreamedStream, error) {
	cacheKey := fmt.Sprintf("streamed_streams_%s_%s", source, matchID)
	cachedData, err := getFromCacheOrFetch(cacheKey, func() (interface{}, error) {
		url := fmt.Sprintf(constants.STREAMED_STREAM_URL, source, matchID)
		resp, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch streams for %s/%s: %v", source, matchID, err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %v", err)
		}

		var streams []StreamedStream
		err = json.Unmarshal(body, &streams)
		if err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %v", err)
		}

		return streams, nil
	})

	if err != nil {
		return nil, err
	}

	streams, ok := cachedData.([]StreamedStream)
	if !ok {
		invalidateCache(cacheKey)
		return getStreamedStreams(source, matchID)
	}

	return streams, nil
}

// convertStreamedMatchToChannel converts a StreamedMatch to a Channel
func convertStreamedMatchToChannel(match StreamedMatch, serverDomain, endpointPath string) classes.Channel {
	// Create labels
	var labels []interfaces.ILabelData
	if match.Poster == "" {
		labels = append(labels, interfaces.ILabelData{
			Position:  interfaces.PositionCenter,
			Text:      match.Title,
			Color:     "#000000",
			TextColor: "#FFFFFF",
		})
	}

	// Create channel
	channel := classes.Channel{
		ID:           fmt.Sprintf("streamed-%s", match.ID),
		Name:         match.Title,
		Type:         classes.ChannelTypeSingle,
		Display:      classes.ChannelDisplayTextBelow,
		Labels:       labels,
		EnableDetail: services.BoolPtr(true),
	}

	// Set image
	var imageURL string
	if match.Poster != "" {
		imageURL = fmt.Sprintf("https://streamed.pk%s", match.Poster)
	} else {
		imageURL = constants.STREAM_IMAGE_FALLBACK_URL
	}

	channel.Image = &interfaces.IImage{
		URL:     imageURL,
		Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
		Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
		Width:   services.IntPtr(444),
		Height:  services.IntPtr(250),
	}

	// Create sources and streams with remote data
	var sources []classes.Source
	for _, matchSource := range match.Sources {
		source := classes.Source{
			ID:   fmt.Sprintf("streamed-%s-%s", matchSource.Source, matchSource.ID),
			Name: strings.ToUpper(string(matchSource.Source[0])) + matchSource.Source[1:],
		}

		// Create content with remote data for streams
		content := classes.Content{
			ID:   fmt.Sprintf("streamed-content-%s-%s", matchSource.Source, matchSource.ID),
			Name: match.Title,
			RemoteData: &interfaces.IRemoteData{
				URL: fmt.Sprintf("%s/%s/stream/%s/%s", serverDomain, endpointPath, matchSource.Source, matchSource.ID),
			},
		}

		source.Contents = []classes.Content{content}
		sources = append(sources, source)
	}

	channel.Sources = sources
	return channel
}

// GetStreamedChannels fetches channels for a specific sport
func GetStreamedChannels(sportID string) ([]classes.Channel, error) {
	matches, err := getStreamedMatches(sportID)
	if err != nil {
		return nil, err
	}

	serverDomain := services.GetServerDomain()

	endpointPath := constants.STREAMED_PARAM
	endpointPath = strings.TrimPrefix(endpointPath, "/")

	var channels []classes.Channel
	for _, match := range matches {
		channel := convertStreamedMatchToChannel(match, serverDomain, endpointPath)
		channels = append(channels, channel)
	}

	return channels, nil
}

// GenerateStreamedProvider creates the Streamed provider
func GenerateStreamedProvider() (classes.Provider, error) {
	// Get environment variables
	providerID := constants.STREAMED_ID
	providerName := constants.STREAMED_NAME
	providerURL := services.GetProviderURL(constants.STREAMED_PARAM, "/streamed")
	providerColor := constants.STREAMED_COLOR
	providerImageURL := services.ResolveImageURL(constants.STREAMED_IMAGE_URL)
	providerDesc := constants.STREAMED_DESC
	serverDomain := services.GetServerDomain()
	endpointPath := constants.STREAMED_PARAM
	endpointPath = strings.TrimPrefix(endpointPath, "/")

	// Get sports
	sports, err := GetStreamedSports()
	if err != nil {
		return classes.Provider{}, fmt.Errorf("failed to get sports: %v", err)
	}

	// Initialize groups slice
	var groups []classes.Group

	// Create Live group first
	liveChannels, err := GetStreamedLiveChannels()
	if err == nil && len(liveChannels) > 0 {
		// Limit preview channels to 10
		var limitedLiveChannels []classes.Channel
		if len(liveChannels) > 10 {
			limitedLiveChannels = liveChannels[:10]
		} else {
			limitedLiveChannels = liveChannels
		}

		liveGroup := classes.Group{
			ID:         "streamed-live",
			Name:       "Live",
			Display:    classes.GroupDisplayHorizontal,
			Channels:   limitedLiveChannels,
			GridNumber: services.IntPtr(2),
			RemoteData: &interfaces.IRemoteData{
				URL: fmt.Sprintf("%s/%s/live", serverDomain, endpointPath),
			},
		}

		groups = append(groups, liveGroup)
	}

	// Create groups for only the first 2 sports to reduce API calls
	for i, sport := range sports {
		if i >= 2 {
			break // Only create groups for first 2 sports
		}

		// Get a few sample channels for preview
		channels, err := GetStreamedChannels(sport.ID)
		if err != nil {
			continue // Skip sports with errors
		}

		// Limit preview channels to 10
		var limitedChannels []classes.Channel
		if len(channels) > 10 {
			limitedChannels = channels[:10]
		} else {
			limitedChannels = channels
		}

		group := classes.Group{
			ID:         fmt.Sprintf("streamed-%s", sport.ID),
			Name:       sport.Name,
			Display:    classes.GroupDisplayHorizontal,
			Channels:   limitedChannels,
			GridNumber: services.IntPtr(2),
			RemoteData: &interfaces.IRemoteData{
				URL: fmt.Sprintf("%s/%s/sport/%s", serverDomain, endpointPath, sport.ID),
			},
		}

		groups = append(groups, group)
	}

	// Create sort items for remaining sports (from 3rd sport onwards)
	var sorts []interfaces.ISortItem
	if len(sports) > 2 {
		for i := 2; i < len(sports); i++ {
			sport := sports[i]
			sortURL := fmt.Sprintf("%s/%s?s=%s", serverDomain, endpointPath, sport.ID)

			sortItem := interfaces.ISortItem{
				Type: interfaces.SortItemTypeRadio,
				Text: services.StringPtr(sport.Name),
				URL:  services.StringPtr(sortURL),
			}

			sorts = append(sorts, sortItem)
		}
	}

	// Create related providers group
	relatedGroup := services.CreateGroupForRelatedProviders(providerID)
	// Add related group to the list of groups
	groups = append(groups, *relatedGroup)

	// Create provider
	provider := classes.Provider{
		Id:    providerID,
		Name:  providerName,
		Url:   providerURL,
		Color: services.StringPtr(providerColor),
		Image: &interfaces.IImage{
			URL:     providerImageURL,
			Display: services.PtrImageDisplay(interfaces.ImageDisplayCover),
			Shape:   services.PtrImageShape(interfaces.ImageShapeSquare),
		},
		Description: services.StringPtr(providerDesc),
		Groups:      &groups,
		Sorts:       &sorts,
		Notice:      services.CreateStandardNotice(),
		Option: &classes.ProviderOption{
			SaveHistory:       services.BoolPtr(false),
			SaveSearchHistory: services.BoolPtr(false),
			SaveWishlist:      services.BoolPtr(false),
		},
	}

	return provider, nil
}

// getStreamedLiveMatches fetches live matches from all sports
func getStreamedLiveMatches() ([]StreamedMatch, error) {
	cacheKey := "streamed_matches_live"
	cachedData, err := getFromCacheOrFetch(cacheKey, func() (interface{}, error) {
		url := constants.STREAME_LIVE_MATCHES_URL
		resp, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch live matches: %v", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %v", err)
		}

		var matches []StreamedMatch
		err = json.Unmarshal(body, &matches)
		if err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %v", err)
		}

		// Sort matches to prioritize popular ones
		var popularMatches []StreamedMatch
		var regularMatches []StreamedMatch

		for _, match := range matches {
			if match.Popular {
				popularMatches = append(popularMatches, match)
			} else {
				regularMatches = append(regularMatches, match)
			}
		}

		// Combine sorted lists with popular matches first
		sortedMatches := append(popularMatches, regularMatches...)
		return sortedMatches, nil
	})

	if err != nil {
		return nil, err
	}

	matches, ok := cachedData.([]StreamedMatch)
	if !ok {
		invalidateCache(cacheKey)
		return getStreamedLiveMatches()
	}

	return matches, nil
}

// GetStreamedLiveChannels fetches live channels from all sports
func GetStreamedLiveChannels() ([]classes.Channel, error) {
	matches, err := getStreamedLiveMatches()
	if err != nil {
		return nil, err
	}

	serverDomain := services.GetServerDomain()

	endpointPath := constants.STREAMED_PARAM
	endpointPath = strings.TrimPrefix(endpointPath, "/")

	var channels []classes.Channel
	for _, match := range matches {
		channel := convertStreamedMatchToChannel(match, serverDomain, endpointPath)
		channels = append(channels, channel)
	}

	return channels, nil
}

// HandleStreamedStream handles the stream endpoint for Streamed
func HandleStreamedStream(source, matchID string) ([]classes.Stream, error) {
	streams, err := getStreamedStreams(source, matchID)
	if err != nil {
		return nil, err
	}

	var result []classes.Stream
	for i, stream := range streams {
		quality := "SD"
		if stream.HD {
			quality = "HD"
		}

		streamName := fmt.Sprintf("%s (%s)", stream.Language, quality)

		streamLink := classes.StreamLink{
			ID:      fmt.Sprintf("streamed-link-%d", i),
			Name:    streamName,
			Type:    classes.StreamLinkTypeWebview,
			Default: stream.StreamNo == 1,
			URL:     stream.EmbedURL,
		}

		result = append(result, classes.Stream{
			ID:          fmt.Sprintf("streamed-stream-%d", i),
			Name:        streamName,
			StreamLinks: []classes.StreamLink{streamLink},
		})
	}

	return result, nil
}
