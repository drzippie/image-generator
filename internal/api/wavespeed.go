package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// GenerationRequest represents a request to generate an image
type GenerationRequest struct {
	Prompt       string `json:"prompt"`
	Size         string `json:"size"`
	OutputFormat string `json:"output_format"`
}

// GenerationData represents the data portion of the generation response
type GenerationData struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	URLs   struct {
		Get string `json:"get"`
	} `json:"urls"`
}

// GenerationResponse represents the initial response from the API
type GenerationResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    GenerationData  `json:"data"`
}

// ResultData represents the data portion of the result response
type ResultData struct {
	ID      string   `json:"id"`
	Status  string   `json:"status"`
	Outputs []string `json:"outputs"`
	Error   string   `json:"error,omitempty"`
}

// ResultResponse represents the result from polling
type ResultResponse struct {
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Data    ResultData `json:"data"`
}

// Client is a WaveSpeed API client
type Client struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

// NewClient creates a new WaveSpeed API client
func NewClient(apiKey, baseURL, model string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		http: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Generate generates an image and returns the URL
func (c *Client) Generate(req GenerationRequest) (string, error) {
	// Build endpoint URL
	endpoint := fmt.Sprintf("%s/%s", c.baseURL, c.model)

	// Marshal request body
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse response
	var genResp GenerationResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	// Use the result URL directly from the response
	pollURL := genResp.Data.URLs.Get
	taskID := genResp.Data.ID

	// Poll for result
	return c.pollForResult(taskID, pollURL)
}

// pollForResult polls the API until the image is ready
func (c *Client) pollForResult(taskID, pollURL string) (string, error) {
	maxAttempts := 60 // 60 attempts * 2 seconds = 2 minutes max
	attempt := 0

	for attempt < maxAttempts {
		attempt++

		// Create HTTP request
		httpReq, err := http.NewRequest("GET", pollURL, nil)
		if err != nil {
			return "", fmt.Errorf("failed to create request: %w", err)
		}

		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

		// Send request
		resp, err := c.http.Do(httpReq)
		if err != nil {
			return "", fmt.Errorf("failed to poll result: %w", err)
		}

		// Check status code
		if resp.StatusCode != http.StatusOK {
			respBody, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return "", fmt.Errorf("poll request failed with status %d: %s", resp.StatusCode, string(respBody))
		}

		// Parse response
		var resultResp ResultResponse
		if err := json.NewDecoder(resp.Body).Decode(&resultResp); err != nil {
			resp.Body.Close()
			return "", fmt.Errorf("failed to decode result: %w", err)
		}
		resp.Body.Close()

		// Check status
		switch resultResp.Data.Status {
		case "completed":
			if len(resultResp.Data.Outputs) > 0 {
				return resultResp.Data.Outputs[0], nil
			}
			return "", fmt.Errorf("no image URL in response")
		case "failed":
			return "", fmt.Errorf("generation failed: %s", resultResp.Data.Error)
		case "processing", "pending", "created":
			// Wait before next attempt
			time.Sleep(2 * time.Second)
		default:
			return "", fmt.Errorf("unknown status: %s", resultResp.Data.Status)
		}
	}

	return "", fmt.Errorf("timeout waiting for image generation")
}

// GenerateAndDownload generates an image, downloads it, and returns the base64 encoded data
func (c *Client) GenerateAndDownload(req GenerationRequest) (string, string, error) {
	// Generate the image and get URL
	imageURL, err := c.Generate(req)
	if err != nil {
		return "", "", err
	}

	// Download the image
	resp, err := c.http.Get(imageURL)
	if err != nil {
		return "", "", fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// Read the image data
	imageData, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("failed to read image data: %w", err)
	}

	// Get content type from URL or default to png
	contentType := "image/png"
	if len(imageURL) > 0 {
		// Try to detect format from URL
		if strings.Contains(imageURL, ".jpg") || strings.Contains(imageURL, ".jpeg") {
			contentType = "image/jpeg"
		} else if strings.Contains(imageURL, ".webp") {
			contentType = "image/webp"
		}
	}

	// Encode to base64
	base64Data := base64.StdEncoding.EncodeToString(imageData)

	return contentType, base64Data, nil
}
