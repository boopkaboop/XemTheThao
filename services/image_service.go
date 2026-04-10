package services

import (
	"fmt"
	"path/filepath"
	"time"
)


// GenerateChannelImage generates a match image dynamically based on the provider.
// provider: "luongson", "buncha", "khandaia", "gavang", "vachvoi", "chuoichien", "hoiquan", "hoadao", "socolive", "thiendinh", "quechoa", "xaycon"
func GenerateChannelImage(provider, tournamentName, homeName, homeLogoPath, awayName, awayLogoPath string, matchTime time.Time, matchDate *string) string {
	// Create image configuration
	config := NewDefaultImageConfig()
	config.Background = fmt.Sprintf("images/default_%s.png", provider)
	config.TournamentName = tournamentName
	config.HomeName = homeName
	config.HomeLogoPath = homeLogoPath
	config.AwayName = awayName
	config.AwayLogoPath = awayLogoPath

	// Format time
	config.Time = matchTime.Format("15:04")

	// Handle date: use provided date or default to matchTime's date
	if matchDate != nil && *matchDate != "" {
		config.Date = *matchDate
	} else {
		config.Date = matchTime.Format("02/01")
	}

	// Generate image
	imagePath, err := GenerateMatchImage(config)
	if err != nil {
		// Return a default image or placeholder
		return "/images/default-match.png"
	}

	// Convert to full URL
	fileName := filepath.Base(imagePath)
	return GetFullImageURL(fileName)
}
