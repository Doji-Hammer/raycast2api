/*
 * @Author: Vincent Yang
 * @Date: 2025-04-08 22:43:16
 * @LastEditors: Vincent Yang
 * @LastEditTime: 2025-05-23 13:22:09
 * @FilePath: /raycast2api/service/config.go
 * @Telegram: https://t.me/missuo
 * @GitHub: https://github.com/missuo
 *
 * Copyright © 2025 by Vincent, All Rights Reserved.
 */

package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Configuration constants
const (
	RaycastAPIURL    = "https://backend.raycast.com/api/v1/ai/chat_completions"
	RaycastModelsURL = "https://backend.raycast.com/api/v1/ai/models"
	UserAgent        = "Raycast/1.99.2 (macOS Version 15.5 (Build 24F74))"
	DefaultProvider  = "anthropic"
	DefaultModel     = "claude-3-7-sonnet-latest"
	ModelCacheTTL          = 6 * time.Hour // Cache models for 6 hours
	DefaultSignatureSecret = "6bc455473576ce2cd6f70426caff867aabbe3f7291c1a79681af5e8ce0ca1408"
)

// Config represents the application configuration
type Config struct {
	RaycastBearerToken string
	RaycastDeviceID    string
	SignatureSecret    string
	APIKey             string
	ModelCache         *ModelCache
	Port               string
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Details string `json:"details,omitempty"`
	} `json:"error"`
}

// ModelCache represents the cache for models
type ModelCache struct {
	models    map[string]ModelCacheEntry
	expiresAt time.Time
	mutex     sync.RWMutex
}

// ModelCacheEntry stores information about a model
type ModelCacheEntry struct {
	Model    string `json:"model"`
	Provider string `json:"provider"`
}

// validateAPIKey validates the API key from the request
func validateAPIKey(c *gin.Context, config Config) bool {
	if config.APIKey == "" {
		return true // If no API key is set, allow all requests
	}

	authHeader := c.GetHeader("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return false
	}

	// Extract the token from the Authorization header
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Split the config.APIKey by comma and trim spaces
	validKeys := strings.Split(config.APIKey, ",")
	for _, key := range validKeys {
		if strings.TrimSpace(key) == token {
			return true
		}
	}

	return false
}

// rot13rot5 applies ROT13 to letters and ROT5 to digits
func rot13rot5(s string) string {
	result := make([]byte, len(s))
	for i, c := range []byte(s) {
		switch {
		case c >= 'A' && c <= 'Z':
			result[i] = 'A' + (c-'A'+13)%26
		case c >= 'a' && c <= 'z':
			result[i] = 'a' + (c-'a'+13)%26
		case c >= '0' && c <= '9':
			result[i] = '0' + (c-'0'+5)%10
		default:
			result[i] = c
		}
	}
	return string(result)
}

// computeSignatureV2 computes the X-Raycast-Signature-v2 header value
func computeSignatureV2(timestamp, deviceID string, requestBody []byte, secret string) string {
	bodyHash := sha256.Sum256(requestBody)
	bodyHashHex := hex.EncodeToString(bodyHash[:])

	message := fmt.Sprintf("%s.%s.%s",
		rot13rot5(timestamp),
		rot13rot5(deviceID),
		rot13rot5(bodyHashHex),
	)

	// Secret is used as raw UTF-8 string, not hex-decoded
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

// getRaycastHeaders returns headers for Raycast API requests.
// When requestBody is provided and RAYCAST_DEVICE_ID is configured,
// V2 signature headers are included.
func getRaycastHeaders(config Config, requestBody []byte) map[string]string {
	headers := map[string]string{
		"Host":            "backend.raycast.com",
		"Accept":          "application/json",
		"User-Agent":      UserAgent,
		"Authorization":   "Bearer " + config.RaycastBearerToken,
		"Accept-Language": "en-US,en;q=0.9",
		"Content-Type":    "application/json",
		"Connection":      "close",
	}

	if config.RaycastDeviceID != "" {
		timestamp := fmt.Sprintf("%d", time.Now().Unix())
		secret := config.SignatureSecret
		if secret == "" {
			secret = DefaultSignatureSecret
		}
		signature := computeSignatureV2(timestamp, config.RaycastDeviceID, requestBody, secret)
		headers["X-Raycast-Timestamp"] = timestamp
		headers["X-Raycast-DeviceId"] = config.RaycastDeviceID
		headers["X-Raycast-Signature-v2"] = signature
	}

	return headers
}

// InitConfig initializes the configuration
func InitConfig() *Config {
	// Initialize model cache
	modelCache := NewModelCache()

	// Load configuration from environment variables
	config := &Config{
		RaycastBearerToken: os.Getenv("RAYCAST_BEARER_TOKEN"),
		RaycastDeviceID:    os.Getenv("RAYCAST_DEVICE_ID"),
		SignatureSecret:    os.Getenv("RAYCAST_SIGNATURE_SECRET"),
		APIKey:             os.Getenv("API_KEY"),
		ModelCache:         modelCache,
		Port:               os.Getenv("PORT"),
	}

	// Log environment variable status
	log.Printf("RAYCAST_BEARER_TOKEN: %s", map[bool]string{true: "Set", false: "Not set"}[config.RaycastBearerToken != ""])
	log.Printf("RAYCAST_DEVICE_ID: %s", map[bool]string{true: "Set", false: "Not set"}[config.RaycastDeviceID != ""])
	log.Printf("API_KEY: %s", map[bool]string{true: "Set", false: "Not set"}[config.APIKey != ""])

	// Validate required environment variables
	if config.RaycastBearerToken == "" {
		log.Fatal("Missing required environment variable: RAYCAST_BEARER_TOKEN")
	}

	if config.Port == "" {
		config.Port = "8080"
	}

	return config
}
