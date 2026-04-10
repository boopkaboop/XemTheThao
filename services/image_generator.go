package services

import (
	"XemTheThao/constants"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/deepteams/webp"
	"github.com/disintegration/imaging"
	"github.com/fogleman/gg"
)

// serverDomainFunc holds a function to get the server domain dynamically
// This allows the services package to inject its GetServerDomain function
var (
	serverDomainFuncMu sync.RWMutex
	serverDomainFunc   func() string
)

// SetServerDomainFunc sets the function used to get the server domain
// This should be called by the services package at initialization
func SetServerDomainFunc(f func() string) {
	serverDomainFuncMu.Lock()
	defer serverDomainFuncMu.Unlock()
	serverDomainFunc = f
}

// getServerDomain returns the server domain using the injected function or fallback
func getServerDomain() string {
	serverDomainFuncMu.RLock()
	f := serverDomainFunc
	serverDomainFuncMu.RUnlock()

	if f != nil {
		return f()
	}

	// Fallback to environment variable
	serverDomain := os.Getenv("SERVER_DOMAIN")
	if serverDomain == "" {
		serverDomain = "http://localhost"
	}
	return serverDomain
}

var (
	// cacheDir is the directory path for cached images
	cacheDir = "images/cache"
)

// SetCacheDir sets the directory used for caching images
func SetCacheDir(path string) {
	cacheDir = path
}

const (
	// Default logo URL when no logo is available
	defaultLogoURL = constants.FALLBACK_LOGO_URL
)

// ImageConfig holds all configurable parameters for image generation
type ImageConfig struct {
	// Required parameters
	Background     string // Path to background image or color hex
	TournamentName string // Tournament name to display
	HomeName       string // Home team name
	HomeLogoPath   string // Home team logo URL or path
	AwayName       string // Away team name
	AwayLogoPath   string // Away team logo URL or path
	Time           string // Match time to display
	Date           string // Match date to display (optional, if null shows "VS")

	// Optional styling parameters
	Width         int        // Image width (default: 640)
	Height        int        // Image height (default: 480)
	LogoSize      int        // Logo size (default: 120)
	FontPath      string     // Custom font path (default: "fonts/arial.ttf")
	FontSize      float64    // Main font size (default: 36)
	TimeColor     color.RGBA // Time text color (default: gold)
	TextColor     color.RGBA // General text color (default: white)
	FallbackColor color.RGBA // Background fallback color (default: dark gray)
}

// NewDefaultImageConfig creates an ImageConfig with default values
func NewDefaultImageConfig() *ImageConfig {
	return &ImageConfig{
		Width:         640,
		Height:        480,
		LogoSize:      120,
		FontPath:      "fonts/arial.ttf",
		FontSize:      36,
		TimeColor:     color.RGBA{255, 215, 0, 255},   // Gold
		TextColor:     color.RGBA{255, 255, 255, 255}, // White
		FallbackColor: color.RGBA{40, 44, 52, 255},    // Dark gray
	}
}

func drawWrappedText(dc *gg.Context, text string, x, y float64, maxWidth float64, fontSize float64, lineSpacing float64, maxLines int) {
	lines := dc.WordWrap(text, maxWidth)
	for i, line := range lines {
		if i >= maxLines {
			break
		}
		offsetY := y + float64(i)*(fontSize+lineSpacing)
		dc.DrawStringAnchored(line, x, offsetY, 0.5, 0.5)
	}
}

// GenerateMatchImage creates a flexible match image based on the provided configuration
func GenerateMatchImage(config *ImageConfig) (string, error) {
	if config == nil {
		return "", fmt.Errorf("config cannot be nil")
	}

	// Use default values if not set
	if config.Width == 0 {
		config.Width = 640
	}
	if config.Height == 0 {
		config.Height = 480
	}
	if config.LogoSize == 0 {
		config.LogoSize = 120
	}
	if config.FontPath == "" {
		config.FontPath = "fonts/arial.ttf"
	}
	if config.FontSize == 0 {
		config.FontSize = 36
	}

	// Generate unique image ID based on config parameters
	imageID := generateConfigImageID(config)
	imagePath := filepath.Join(cacheDir, imageID+".webp")

	// Check if image already exists in cache
	if _, err := os.Stat(imagePath); err == nil {
		return imagePath, nil
	}

	// Create drawing context with specified dimensions
	dc := gg.NewContext(config.Width, config.Height)

	// Handle background
	if err := setBackground(dc, config); err != nil {
		log.Printf("Error setting background: %v", err)
		// Use fallback color
		dc.SetColor(config.FallbackColor)
		dc.Clear()
	}

	// Draw tournament name
	dc.SetColor(config.TextColor)
	if err := dc.LoadFontFace(config.FontPath, config.FontSize); err != nil {
		log.Printf("Cannot load font: %v", err)
	}

	tournamentName := config.TournamentName
	if tournamentName == "" {
		tournamentName = "Football Match"
	}
	dc.DrawStringAnchored(tournamentName, float64(config.Width)/2, 120, 0.5, 0.5)

	// Load team logos
	homeLogo, err := loadTeamLogoWithSize(config.HomeLogoPath, config.LogoSize)
	if err != nil {
		log.Printf("Cannot load home logo: %v, using default", err)
		homeLogo, _ = loadTeamLogoWithSize(defaultLogoURL, config.LogoSize)
	}

	awayLogo, err := loadTeamLogoWithSize(config.AwayLogoPath, config.LogoSize)
	if err != nil {
		log.Printf("Cannot load away logo: %v, using default", err)
		awayLogo, _ = loadTeamLogoWithSize(defaultLogoURL, config.LogoSize)
	}

	// Draw home team logo (left side)
	if homeLogo != nil {
		dc.DrawImage(homeLogo, config.Width/4-config.LogoSize/2, config.Height/2-config.LogoSize/2)
	}

	// Draw away team logo (right side)
	if awayLogo != nil {
		dc.DrawImage(awayLogo, 3*config.Width/4-config.LogoSize/2, config.Height/2-config.LogoSize/2)
	}

	// Draw team names
	dc.SetColor(config.TextColor)
	if err := dc.LoadFontFace(config.FontPath, config.FontSize); err != nil {
		log.Printf("Cannot load font: %v", err)
	}

	// Home team name
	drawWrappedText(dc, config.HomeName, float64(config.Width)/4, float64(config.Height)/2+float64(config.LogoSize)/2+30, 140, 28, 6, 2)

	// Away team name
	drawWrappedText(dc, config.AwayName, float64(3*config.Width)/4, float64(config.Height)/2+float64(config.LogoSize)/2+30, 140, 28, 6, 2)

	// Draw match time in center
	dc.SetColor(config.TimeColor)
	if err := dc.LoadFontFace(config.FontPath, config.FontSize); err != nil {
		log.Printf("Cannot load font: %v", err)
	}
	dc.DrawStringAnchored(config.Time, float64(config.Width)/2, float64(config.Height)/2+50, 0.5, 0.5)

	// Draw Date. if null draw "VS" below time
	dc.SetColor(config.TextColor)
	if err := dc.LoadFontFace(config.FontPath, 24); err != nil {
		log.Printf("Cannot load font: %v", err)
	}
	textToShow := "VS"
	if config.Date != "" {
		textToShow = config.Date
	}
	dc.DrawStringAnchored(textToShow, float64(config.Width)/2, float64(config.Height)/2+80, 0.5, 0.5)

	// Ensure cache directory exists
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return "", fmt.Errorf("cannot create cache directory: %v", err)
	}

	// Save image to cache
	f, err := os.Create(imagePath)
	if err != nil {
		return "", fmt.Errorf("cannot create webp file: %v", err)
	}
	defer f.Close()

	if err := webp.Encode(f, dc.Image(), &webp.EncoderOptions{Quality: 90}); err != nil {
		return "", fmt.Errorf("cannot save image: %v", err)
	}

	return imagePath, nil
}

// setBackground handles setting the background based on config
func setBackground(dc *gg.Context, config *ImageConfig) error {
	if config.Background == "" {
		// No background specified, use fallback color
		dc.SetColor(config.FallbackColor)
		dc.Clear()
		return nil
	}

	// Check if background is a hex color
	if strings.HasPrefix(config.Background, "#") {
		return setBackgroundColor(dc, config.Background, config.Width, config.Height)
	}

	// Try to load as image file
	bgImage, err := imaging.Open(config.Background)
	if err != nil {
		return err
	}

	// Resize background image to fit canvas
	bgImage = imaging.Fill(bgImage, config.Width, config.Height, imaging.Center, imaging.Lanczos)
	dc.DrawImage(bgImage, 0, 0)
	return nil
}

// setBackgroundColor sets background from hex color string
func setBackgroundColor(dc *gg.Context, hexColor string, width, height int) error {
	// Parse hex color
	if len(hexColor) != 7 {
		return fmt.Errorf("invalid hex color format")
	}

	r, err := parseHex(hexColor[1:3])
	if err != nil {
		return err
	}
	g, err := parseHex(hexColor[3:5])
	if err != nil {
		return err
	}
	b, err := parseHex(hexColor[5:7])
	if err != nil {
		return err
	}

	dc.SetColor(color.RGBA{uint8(r), uint8(g), uint8(b), 255})
	dc.Clear()
	return nil
}

// parseHex converts hex string to int
func parseHex(s string) (int, error) {
	n := 0
	for _, c := range s {
		n *= 16
		if c >= '0' && c <= '9' {
			n += int(c - '0')
		} else if c >= 'a' && c <= 'f' {
			n += int(c - 'a' + 10)
		} else if c >= 'A' && c <= 'F' {
			n += int(c - 'A' + 10)
		} else {
			return 0, fmt.Errorf("invalid hex character: %c", c)
		}
	}
	return n, nil
}

// generateConfigImageID creates unique ID for image based on config
func generateConfigImageID(config *ImageConfig) string {
	data := fmt.Sprintf("%s-%s-%s-%s-%s-%s-%s-%s-%dx%d",
		config.Background,
		config.TournamentName,
		config.HomeName,
		config.HomeLogoPath,
		config.AwayName,
		config.AwayLogoPath,
		config.Time,
		config.Date,
		config.Width,
		config.Height)

	hash := md5.Sum([]byte(data))
	return "match-" + hex.EncodeToString(hash[:])
}

// loadTeamLogoWithSize loads and resizes logo to specified size
func loadTeamLogoWithSize(logoURL string, size int) (image.Image, error) {
	if logoURL == "" {
		return nil, fmt.Errorf("empty logo URL")
	}

	// Create cache filename from URL
	hash := md5.Sum([]byte(logoURL + fmt.Sprintf("-%d", size)))
	cacheFilename := filepath.Join(cacheDir, hex.EncodeToString(hash[:])+".png")

	// Check if logo is already cached
	if _, err := os.Stat(cacheFilename); err == nil {
		img, err := imaging.Open(cacheFilename)
		if err != nil {
			return nil, err
		}
		return img, nil
	}

	// Download logo from URL with proper headers
	req, err := http.NewRequest("GET", logoURL, nil)
	if err != nil {
		return nil, err
	}

	// Set User-Agent to avoid 403 errors from sites like Wikipedia
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cannot download logo, status code: %d", resp.StatusCode)
	}

	// Read image data
	imgData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Decode image
	img, _, err := image.Decode(strings.NewReader(string(imgData)))
	if err != nil {
		return nil, err
	}

	// Resize logo to specified size
	resizedImg := imaging.Resize(img, size, size, imaging.Lanczos)

	// Ensure cache directory exists
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, err
	}

	// Save logo to cache
	if err := imaging.Save(resizedImg, cacheFilename); err != nil {
		return nil, err
	}

	return resizedImg, nil
}

// GetFullImageURL returns the full URL for an image file
// Uses the injected server domain function for dynamic domain resolution
func GetFullImageURL(fileName string) string {
	serverDomain := getServerDomain()
	// If cacheDir is absolute (like /tmp/...), we still want the URL to be /images/cache/
	// because the SetupImageHandler handles the mapping
	return serverDomain + "/images/cache/" + fileName
}

// SetupImageHandler creates HTTP handler to serve images from cache directory
func SetupImageHandler() http.Handler {
	return http.StripPrefix("/images/cache/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Full path to image file
		filePath := filepath.Join(cacheDir, r.URL.Path)

		// Check if file exists
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			http.NotFound(w, r)
			return
		}

		// Serve file
		http.ServeFile(w, r, filePath)
	}))
}
