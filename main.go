package main

import (
	"XemTheThao/db"
	"XemTheThao/models/classes_result"
	"XemTheThao/providers"
	"XemTheThao/replay"
	"XemTheThao/repositories"
	"XemTheThao/services"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func ptrInt(i int) *int    { return &i }
func boolPtr(b bool) *bool { return &b }

var enableMonplayerRedirect = false
var appCacheDir = "images/cache"
var replayRepo replay.ReplayVideoRepository

// =============================================================================
// JSON response helpers
// =============================================================================

func writeJSONHeaders(w http.ResponseWriter, data interface{}, extra map[string]string) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	for k, v := range extra {
		w.Header().Set(k, v)
	}
	w.Write(jsonData)
	return nil
}

func writeJSONWithCache(w http.ResponseWriter, data interface{}) error {
	return writeJSONHeaders(w, data, map[string]string{
		"Cache-Control":     "public, max-age=30, s-maxage=30",
		"CDN-Cache-Control": "max-age=30",
	})
}

func writeJSONNoCache(w http.ResponseWriter, data interface{}) error {
	return writeJSONHeaders(w, data, map[string]string{
		"Cache-Control":     "no-store, no-cache, must-revalidate, private",
		"CDN-Cache-Control": "no-store",
		"Pragma":            "no-cache",
	})
}

func writeJSON(w http.ResponseWriter, data interface{}) error {
	return writeJSONHeaders(w, data, nil)
}

// =============================================================================
// Middleware helpers
// =============================================================================

// withBaseURL sets/clears the request-scoped base URL for every handler.
func withBaseURL(next func(w http.ResponseWriter, r *http.Request, baseURL string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		baseURL := services.GetBaseURLFromRequest(r)
		services.SetRequestBaseURL(baseURL)
		defer services.ClearRequestBaseURL()
		next(w, r, baseURL)
	}
}

// redirectIfEnabled sends a 302 monplayer deep link when the feature flag is on.
// Returns true when a redirect was sent (caller should return immediately).
func redirectIfEnabled(w http.ResponseWriter, baseURL, path string) bool {
	if !enableMonplayerRedirect {
		return false
	}
	deepLink := fmt.Sprintf("monplayer://monplayer.org?link=%s&type=provider", baseURL+path)
	w.Header().Set("Location", deepLink)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusFound)
	return true
}

// extractSegment extracts a slash-split URL segment at index.
// Writes 400 and returns ("", false) when the path is too short.
func extractSegment(w http.ResponseWriter, path string, index int) (string, bool) {
	parts := strings.Split(path, "/")
	if len(parts) <= index {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return "", false
	}
	return parts[index], true
}

// =============================================================================
// Handler factories
// =============================================================================

// makeProviderHandler creates a simple provider handler:
// logs, optionally redirects, then returns cached provider JSON.
func makeProviderHandler(tag string, getProvider func() (any, error)) http.HandlerFunc {
	return withBaseURL(func(w http.ResponseWriter, r *http.Request, baseURL string) {
		fmt.Printf("[%s] %s - %s\n", tag, r.RemoteAddr, r.UserAgent())
		if redirectIfEnabled(w, baseURL, r.URL.Path) {
			return
		}
		provider, err := getProvider()
		if err != nil {
			log.Printf("[%s] Error getting provider: %v", tag, err)
			http.Error(w, "Error generating provider", http.StatusInternalServerError)
			return
		}
		if err := writeJSONWithCache(w, provider); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	})
}

// makeStreamHandler creates a /{provider}/stream/{id} handler.
// getStream receives the extracted ID; a nil return is treated as 404.
func makeStreamHandler(tag, idLabel string, getStream func(id string) (any, error)) http.HandlerFunc {
	return withBaseURL(func(w http.ResponseWriter, r *http.Request, _ string) {
		fmt.Printf("[%s] %s - %s - Stream Links\n", tag, r.RemoteAddr, r.UserAgent())
		id, ok := extractSegment(w, r.URL.Path, 3)
		if !ok {
			return
		}
		fmt.Printf("[%s] Fetching stream links for %s: %s\n", tag, idLabel, id)
		result, err := getStream(id)
		if err != nil {
			log.Printf("[%s] Error getting stream links for %s: %v", tag, id, err)
			http.Error(w, fmt.Sprintf("Error getting stream links: %v", err), http.StatusInternalServerError)
			return
		}
		if result == nil {
			http.Error(w, "Stream not found", http.StatusNotFound)
			return
		}
		if err := writeJSONNoCache(w, result); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	})
}

// =============================================================================
// Cache helpers
// =============================================================================

func clearImageCache() (int, []string) {
	files, err := os.ReadDir(appCacheDir)
	if err != nil {
		log.Printf("[Cache Worker] Error reading cache directory: %v", err)
		return 0, []string{fmt.Sprintf("Error reading cache directory: %v", err)}
	}
	var errs []string
	deleted := 0
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		path := filepath.Join(appCacheDir, file.Name())
		if err := os.Remove(path); err != nil {
			errs = append(errs, fmt.Sprintf("Failed to delete %s: %v", file.Name(), err))
			log.Printf("[Cache Worker] Error deleting file %s: %v", path, err)
		} else {
			deleted++
		}
	}
	return deleted, errs
}

func logCacheResult(prefix string, deleted int, errs []string) {
	if len(errs) > 0 {
		log.Printf("[Cache Worker] %s: %d files deleted, %d errors", prefix, deleted, len(errs))
	} else {
		log.Printf("[Cache Worker] %s: %d files deleted", prefix, deleted)
	}
}

func startCacheClearWorker() {
	go func() {
		log.Println("[Cache Worker] Starting automatic cache clearing worker (every 3 days)")
		time.Sleep(5 * time.Second)
		deleted, errs := clearImageCache()
		logCacheResult("Initial cache clear", deleted, errs)

		ticker := time.NewTicker(3 * 24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			log.Println("[Cache Worker] Running scheduled cache clear...")
			deleted, errs := clearImageCache()
			logCacheResult("Scheduled cache clear", deleted, errs)
		}
	}()
}

// =============================================================================
// Misc helpers
// =============================================================================

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func queryInt(r *http.Request, key string, defaultVal int) int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 0 {
		return defaultVal
	}
	return v
}

func monplayerStatus() string {
	return map[bool]string{true: "ENABLED", false: "DISABLED"}[enableMonplayerRedirect]
}

// =============================================================================
// Sort request handlers
// =============================================================================

func handleBunCharSortRequest(w http.ResponseWriter, r *http.Request, sportID string) {
	fmt.Printf("[BunChar] %s - %s - Sort Request for sport: %s\n", r.RemoteAddr, r.UserAgent(), sportID)
	channels, err := providers.GetBunCharGroupChannels(sportID)
	if err != nil {
		log.Printf("Error getting channels for sport %s: %v", sportID, err)
		http.Error(w, "Error getting channels", http.StatusInternalServerError)
		return
	}
	result := classes_result.SortResult{GridNumber: ptrInt(2), Channels: channels}
	if err := writeJSON(w, result); err != nil {
		http.Error(w, "Error creating JSON", http.StatusInternalServerError)
	}
}

func handleStreamedSortRequest(w http.ResponseWriter, r *http.Request, sportID string) {
	fmt.Printf("[Streamed] %s - %s - Sort Request for sport: %s\n", r.RemoteAddr, r.UserAgent(), sportID)
	channels, err := providers.GetStreamedChannels(sportID)
	if err != nil {
		log.Printf("Error getting channels for sport %s: %v", sportID, err)
		http.Error(w, "Error getting channels", http.StatusInternalServerError)
		return
	}
	result := classes_result.SortResult{GridNumber: ptrInt(2), Channels: channels}
	if err := writeJSON(w, result); err != nil {
		http.Error(w, "Error creating JSON", http.StatusInternalServerError)
	}
}

// streamedSportName resolves a display name for a sport ID.
// Falls back to title-casing the ID when not found.
func streamedSportName(sportID string) (string, error) {
	sports, err := providers.GetStreamedSports()
	if err != nil {
		return "", err
	}
	for _, s := range sports {
		if s.ID == sportID {
			return s.Name, nil
		}
	}
	return strings.ToUpper(string(sportID[0])) + sportID[1:], nil
}

// =============================================================================
// Replay / highlight handlers
// =============================================================================

// handleHoadaoVideoList is the shared implementation for replays and highlights.
func handleHoadaoVideoList(w http.ResponseWriter, r *http.Request, isHighlight bool) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if replayRepo == nil {
		http.Error(w, "Replay service unavailable", http.StatusServiceUnavailable)
		return
	}
	opts := replay.ListReplayVideosOptions{
		Provider:    "hoadao",
		Sport:       r.URL.Query().Get("sport"),
		IsHighlight: boolPtr(isHighlight),
		IsActive:    boolPtr(true),
		Limit:       queryInt(r, "limit", 50),
		Offset:      queryInt(r, "offset", 0),
	}
	list, err := replayRepo.ListByProvider(opts)
	if err != nil {
		log.Printf("[Replay] ListByProvider: %v", err)
		http.Error(w, "Error listing videos", http.StatusInternalServerError)
		return
	}
	if err := writeJSONWithCache(w, list); err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
	}
}

func handleHoadaoReplays(w http.ResponseWriter, r *http.Request) {
	handleHoadaoVideoList(w, r, false)
}

func handleHoadaoHighlights(w http.ResponseWriter, r *http.Request) {
	handleHoadaoVideoList(w, r, true)
}

// =============================================================================
// main
// =============================================================================

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using system environment variables")
	}
	services.SetCacheDir(appCacheDir)

	if err := os.MkdirAll(appCacheDir, 0755); err != nil {
		log.Printf("Warning: Failed to create cache directory %s: %v", appCacheDir, err)
	}

	startCacheClearWorker()

	if mysqlDB, err := db.OpenMySQL(); err != nil {
		log.Printf("[Replay] DB skipped: %v", err)
	} else if mysqlDB != nil {
		replayRepo = repositories.NewReplayMySQL(mysqlDB)
		log.Println("[Replay] DB connected")
	}

	serverPort := getEnv("PORT", getEnv("SERVER_PORT", "80"))

	// -------------------------------------------------------------------------
	// Provider endpoints
	// -------------------------------------------------------------------------

	// Streamed & BunChar are special: they accept an optional sport sort param.
	http.HandleFunc("/streamed", withBaseURL(func(w http.ResponseWriter, r *http.Request, baseURL string) {
		fmt.Printf("[Streamed] %s - %s\n", r.RemoteAddr, r.UserAgent())
		if sportID := r.URL.Query().Get("s"); sportID != "" {
			handleStreamedSortRequest(w, r, sportID)
			return
		}
		if redirectIfEnabled(w, baseURL, r.URL.Path) {
			return
		}
		provider, err := providers.GenerateStreamedProvider()
		if err != nil {
			log.Printf("[Streamed] Error generating provider: %v", err)
			http.Error(w, "Error generating provider", http.StatusInternalServerError)
			return
		}
		if err := writeJSONWithCache(w, provider); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	http.HandleFunc("/buncha", withBaseURL(func(w http.ResponseWriter, r *http.Request, baseURL string) {
		fmt.Printf("[BunChar] %s - %s\n", r.RemoteAddr, r.UserAgent())
		if sportID := r.URL.Query().Get("s"); sportID != "" {
			handleBunCharSortRequest(w, r, sportID)
			return
		}
		if redirectIfEnabled(w, baseURL, r.URL.Path) {
			return
		}
		provider := providers.GetBunCharProvider()
		if err := writeJSONWithCache(w, provider); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	// Simple providers: redirect or return cached JSON.
	http.HandleFunc("/luongson", makeProviderHandler("LuongSon", func() (any, error) { return providers.GetLuongSonProvider(), nil }))
	http.HandleFunc("/khandaia", makeProviderHandler("Khandaia", func() (any, error) { return providers.GetKhandaiaProvider(), nil }))
	http.HandleFunc("/gavang", makeProviderHandler("GaVang", func() (any, error) { return providers.GetGaVangProvider(), nil }))
	http.HandleFunc("/thiendinh", makeProviderHandler("ThienDinh", func() (any, error) { return providers.GetThienDinhProvider(), nil }))
	http.HandleFunc("/hoiquan", makeProviderHandler("Hoiquan", func() (any, error) { return providers.GetHoiquanProvider(), nil }))
	http.HandleFunc("/socolive", makeProviderHandler("SocoLive", func() (any, error) { return providers.GetSocoLiveProvider(), nil }))
	http.HandleFunc("/hoadao", makeProviderHandler("Hoadao", func() (any, error) { return providers.GetHoadaoProvider(), nil }))
	http.HandleFunc("/quechoa", makeProviderHandler("QueChoa", func() (any, error) { return providers.GetQuechoaProvider(), nil }))
	http.HandleFunc("/xaycon", makeProviderHandler("Xaycon", func() (any, error) { return providers.GetXayconProvider(), nil }))

	// -------------------------------------------------------------------------
	// Streamed sub-routes
	// -------------------------------------------------------------------------

	http.HandleFunc("/streamed/sport/", withBaseURL(func(w http.ResponseWriter, r *http.Request, _ string) {
		fmt.Printf("[Streamed] %s - %s - Sport Detail\n", r.RemoteAddr, r.UserAgent())
		sportID, ok := extractSegment(w, r.URL.Path, 3)
		if !ok {
			return
		}
		channels, err := providers.GetStreamedChannels(sportID)
		if err != nil {
			log.Printf("[Streamed] Error getting channels for sport %s: %v", sportID, err)
			http.Error(w, "Error getting channels", http.StatusInternalServerError)
			return
		}
		sportName, err := streamedSportName(sportID)
		if err != nil {
			log.Printf("[Streamed] Error getting sports: %v", err)
			http.Error(w, "Error getting sports", http.StatusInternalServerError)
			return
		}
		result := classes_result.RemoteGroupResult{Name: sportName, GridNumber: ptrInt(2), Channels: channels}
		if err := writeJSON(w, result); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	http.HandleFunc("/streamed/live", withBaseURL(func(w http.ResponseWriter, r *http.Request, _ string) {
		fmt.Printf("[Streamed] %s - %s - Live Matches\n", r.RemoteAddr, r.UserAgent())
		channels, err := providers.GetStreamedLiveChannels()
		if err != nil {
			log.Printf("[Streamed] Error getting live channels: %v", err)
			http.Error(w, "Error getting live channels", http.StatusInternalServerError)
			return
		}
		result := classes_result.RemoteGroupResult{Name: "Live", GridNumber: ptrInt(2), Channels: channels}
		if err := writeJSON(w, result); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	http.HandleFunc("/streamed/stream/", withBaseURL(func(w http.ResponseWriter, r *http.Request, _ string) {
		fmt.Printf("[Streamed] %s - %s - Stream Detail\n", r.RemoteAddr, r.UserAgent())
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 5 {
			http.Error(w, "Invalid URL format", http.StatusBadRequest)
			return
		}
		source, matchID := parts[3], parts[4]
		streams, err := providers.HandleStreamedStream(source, matchID)
		if err != nil {
			log.Printf("[Streamed] Error getting streams for %s/%s: %v", source, matchID, err)
			http.Error(w, "Error getting streams", http.StatusInternalServerError)
			return
		}
		result := classes_result.RemoteContentResult{Streams: streams}
		if err := writeJSON(w, result); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	// -------------------------------------------------------------------------
	// Stream link endpoints
	// -------------------------------------------------------------------------

	http.HandleFunc("/luongson/stream/", makeStreamHandler("LuongSon", "matchID", func(id string) (any, error) {
		links, err := providers.GetLuongSonStreamLinks(id)
		if err != nil {
			return nil, err
		}
		return classes_result.RemoteStreamResult{StreamLinks: links}, nil
	}))

	http.HandleFunc("/khandaia/stream/", makeStreamHandler("Khandaia", "matchID", func(id string) (any, error) { return providers.GetKhandaiaStreamLinks(id) }))
	http.HandleFunc("/gavang/stream/", makeStreamHandler("GaVang", "matchID", func(id string) (any, error) { return providers.GetGaVangStreamLinks(id) }))
	http.HandleFunc("/thiendinh/stream/", makeStreamHandler("ThienDinh", "matchID", func(id string) (any, error) { return providers.GetThienDinhStreamLinks(id) }))
	http.HandleFunc("/socolive/stream/", makeStreamHandler("SocoLive", "roomNum", func(id string) (any, error) { return providers.GetSocoLiveStreamLinks(id) }))
	http.HandleFunc("/hoadao/stream/", makeStreamHandler("Hoadao", "matchID", func(id string) (any, error) { return providers.GetHoadaoStreamLinks(id) }))
	http.HandleFunc("/quechoa/stream/", makeStreamHandler("QueChoa", "matchSlug", func(id string) (any, error) { return providers.GetQuechoaStreamLinks(id) }))

	// These model functions return (*T, nil) — nil result → 404 via makeStreamHandler.
	http.HandleFunc("/hoiquan/stream/", makeStreamHandler("Hoiquan", "matchID", func(id string) (any, error) { return providers.GetHoiquanStreamResult(id), nil }))
	http.HandleFunc("/xaycon/stream/", makeStreamHandler("Xaycon", "matchID", func(id string) (any, error) { return providers.GetXayconStreamResult(id), nil }))

	// -------------------------------------------------------------------------
	// Group channel endpoints
	// -------------------------------------------------------------------------

	http.HandleFunc("/buncha/group/", withBaseURL(func(w http.ResponseWriter, r *http.Request, _ string) {
		fmt.Printf("[BunChar] %s - %s - Group Channels\n", r.RemoteAddr, r.UserAgent())
		groupID, ok := extractSegment(w, r.URL.Path, 3)
		if !ok {
			return
		}
		fmt.Printf("[BunChar] Fetching channels for group: %s\n", groupID)
		channels, err := providers.GetBunCharGroupChannels(groupID)
		if err != nil {
			log.Printf("[BunChar] Error getting channels for group %s: %v", groupID, err)
			http.Error(w, fmt.Sprintf("Error getting channels: %v", err), http.StatusInternalServerError)
			return
		}
		fmt.Printf("[BunChar] Found %d channels for group: %s\n", len(channels), groupID)
		result := classes_result.RemoteGroupResult{Name: fmt.Sprintf("BunChar %s", groupID), Channels: channels}
		if err := writeJSON(w, result); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	http.HandleFunc("/khandaia/group/", withBaseURL(func(w http.ResponseWriter, r *http.Request, _ string) {
		fmt.Printf("[Khandaia] %s - %s - Group Channels\n", r.RemoteAddr, r.UserAgent())
		groupID, ok := extractSegment(w, r.URL.Path, 3)
		if !ok {
			return
		}
		fmt.Printf("[Khandaia] Fetching channels for group: %s\n", groupID)
		result, err := providers.GetKhandaiaGroupChannels(groupID)
		if err != nil {
			log.Printf("[Khandaia] Error getting channels for group %s: %v", groupID, err)
			http.Error(w, fmt.Sprintf("Error getting channels: %v", err), http.StatusInternalServerError)
			return
		}
		fmt.Printf("[Khandaia] Found %d channels for group: %s\n", len(result.Channels), groupID)
		if err := writeJSON(w, result); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	// -------------------------------------------------------------------------
	// SocoLive matches group
	// -------------------------------------------------------------------------

	http.HandleFunc("/socolive/matches", withBaseURL(func(w http.ResponseWriter, r *http.Request, _ string) {
		fmt.Printf("[SocoLive] %s - %s - Matches\n", r.RemoteAddr, r.UserAgent())
		channelsPtr, err := providers.GetSocoLiveMatchChannels()
		if err != nil {
			log.Printf("[SocoLive] Error getting match channels: %v", err)
			http.Error(w, "Error getting match channels", http.StatusInternalServerError)
			return
		}
		result := classes_result.RemoteGroupResult{Name: "⚽ Trận đấu", GridNumber: ptrInt(2), Channels: *channelsPtr}
		if err := writeJSON(w, result); err != nil {
			http.Error(w, "Error creating JSON", http.StatusInternalServerError)
		}
	}))

	// -------------------------------------------------------------------------
	// Hoadao replay / highlight endpoints (Phase 3, optional)
	// -------------------------------------------------------------------------

	if replayRepo != nil {
		http.HandleFunc("/hoadao/replays", handleHoadaoReplays)
		http.HandleFunc("/hoadao/highlights", handleHoadaoHighlights)
	}

	// -------------------------------------------------------------------------
	// Admin / utility endpoints
	// -------------------------------------------------------------------------

	http.HandleFunc("/toggle-redirect", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed. Use POST.", http.StatusMethodNotAllowed)
			return
		}
		enableMonplayerRedirect = !enableMonplayerRedirect
		fmt.Printf("[Toggle] Monplayer redirect is now %s\n", monplayerStatus())
		response := map[string]interface{}{
			"success": true,
			"enabled": enableMonplayerRedirect,
			"message": fmt.Sprintf("Monplayer redirect is now %s", monplayerStatus()),
		}
		if err := writeJSON(w, response); err != nil {
			http.Error(w, "Error creating JSON response", http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/redirect-status", func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"enabled": enableMonplayerRedirect,
			"message": fmt.Sprintf("Monplayer redirect is %s", monplayerStatus()),
		}
		if err := writeJSON(w, response); err != nil {
			http.Error(w, "Error creating JSON response", http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/clear-cache", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[Cache] %s - %s - Clear Cache Request\n", r.RemoteAddr, r.UserAgent())
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed. Use POST.", http.StatusMethodNotAllowed)
			return
		}
		deleted, errs := clearImageCache()
		response := map[string]interface{}{
			"success":       len(errs) == 0,
			"deleted_count": deleted,
			"message":       fmt.Sprintf("Deleted %d files from cache", deleted),
		}
		if len(errs) > 0 {
			response["errors"] = errs
			response["message"] = fmt.Sprintf("Deleted %d files with %d errors", deleted, len(errs))
		}
		fmt.Printf("[Cache] Deleted %d files from cache\n", deleted)
		if err := writeJSON(w, response); err != nil {
			http.Error(w, "Error creating JSON response", http.StatusInternalServerError)
		}
	})

	// -------------------------------------------------------------------------
	// Static file handlers
	// -------------------------------------------------------------------------

	http.Handle("/images/", services.SetupImageHandler())
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets/"))))

	// Phase 4: CMS has been moved to a separate repository.

	fmt.Printf("Server started on port %s\n", serverPort)
	log.Fatal(http.ListenAndServe(":"+serverPort, nil))
}
