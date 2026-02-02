package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Downloader downloads images from URLs
type Downloader struct {
	outputDir string
}

// New creates a new downloader
func New(outputDir string) *Downloader {
	return &Downloader{
		outputDir: outputDir,
	}
}

// Download downloads an image from a URL and saves it to the specified path
// If outputPath is empty, uses the default output directory with auto-generated filename
func (d *Downloader) Download(url, format, outputPath string) (string, error) {
	var filePath string

	if outputPath != "" {
		// Use the custom output path provided by user
		filePath = outputPath
		// Create directory if it doesn't exist
		dir := filepath.Dir(filePath)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return "", fmt.Errorf("failed to create output directory: %w", err)
			}
		}
	} else {
		// Create output directory if it doesn't exist
		if err := os.MkdirAll(d.outputDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create output directory: %w", err)
		}

		// Normalize extension
		ext := format
		if format == "jpeg" {
			ext = "jpg"
		}

		// Generate unique filename
		timestamp := time.Now().Format("20060102_150405")
		filename := fmt.Sprintf("image_%s.%s", timestamp, ext)
		filePath = filepath.Join(d.outputDir, filename)

		// Handle if file already exists (add counter)
		counter := 1
		for {
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				break
			}
			filename = fmt.Sprintf("image_%s_%d.%s", timestamp, counter, ext)
			filePath = filepath.Join(d.outputDir, filename)
			counter++
		}
	}

	// Download file
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// Create file
	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy content
	if _, err := io.Copy(file, resp.Body); err != nil {
		return "", fmt.Errorf("failed to save image: %w", err)
	}

	return filePath, nil
}
