package controller

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"log"
	"net/url"
	"strings"
	"time"
	"url-shortener/backend/internal/constants"
	"url-shortener/backend/internal/entity"
	"url-shortener/backend/internal/repository/postgres"
	"url-shortener/backend/internal/repository/redis"
)

const maxRetries = 10

func ShortenURL(ctx context.Context, originalURL string, userID *int32, expiresAt *time.Time) (string, error) {
	normalizedURL, err := normalizeURL(originalURL)
	if err != nil {
		return "", err
	}
	err = validateURL(normalizedURL)
	if err != nil {
		return "", err
	}
	hash, err := generateUniqueHash(maxRetries)
	if err != nil || hash == "" {
		log.Printf("error generating unique hash: %v", err)
		return "", err
	}
	link := &entity.Link{
		Hash:        hash,
		OriginalURL: normalizedURL,
		UserID:      userID,
		ExpiresAt:   expiresAt,
		ClickCount:  0,
	}
	err = postgres.CreateLink(link)
	if err != nil {
		log.Printf("error creating link: %v", err)
		return "", err
	}
	err = redis.SetLinkURL(ctx, hash, normalizedURL)
	if err != nil {
		log.Printf("error setting link URL in cache: %v", err)
		return "", err
	}
	return hash, nil
}
func normalizeURL(urlString string) (string, error) {
	if urlString == "" {
		return "", constants.ErrURLRequired
	}
	urlString = strings.TrimSpace(urlString)
	if !strings.HasPrefix(urlString, "http://") && !strings.HasPrefix(urlString, "https://") {
		urlString = "https://" + urlString
	}
	parsedURL, err := url.Parse(urlString)
	if err != nil {
		return "", constants.ErrInvalidURLFormat
	}
	if parsedURL.Host == "" {
		return "", constants.ErrInvalidURLFormat
	}
	normalized := parsedURL.String()
	return normalized, nil
}

func validateURL(originalURL string) error {
	if originalURL == "" {
		return constants.ErrURLRequired
	}
	if !strings.HasPrefix(originalURL, "http://") && !strings.HasPrefix(originalURL, "https://") {
		return constants.ErrInvalidURLFormat
	}
	if len(originalURL) > 2048 {
		return constants.ErrURLTooLong
	}
	if _, err := url.Parse(originalURL); err != nil {
		log.Printf("error parsing URL: %v", err)
		return constants.ErrInvalidURLFormat
	}
	return nil
}

func generateHash() (string, error) {
	b := make([]byte, 6)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	// Encode to base64 URL-safe format and take first 8 characters
	hash := base64.URLEncoding.EncodeToString(b)
	// Remove padding and take first 8 characters
	hash = strings.TrimRight(hash, "=")
	if len(hash) > 8 {
		hash = hash[:8]
	}

	return hash, nil
}

func generateUniqueHash(maxRetries int) (string, error) {
	for i := 0; i < maxRetries; i++ {
		hash, err := generateHash()
		if err != nil {
			log.Printf("error generating hash: %v", err)
			return "", err
		}

		exists, err := postgres.HashExists(hash)
		if err != nil {
			log.Printf("error checking if hash exists: %v", err)
			return "", err
		}

		if !exists {
			return hash, nil
		}
	}

	return "", constants.ErrHashExists
}
