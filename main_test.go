package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGetAvailableBanners checks if banners can be correctly listed from the directory
func TestGetAvailableBanners(t *testing.T) {
	bannersDir := "banners"
	os.Mkdir(bannersDir, 0755)
	defer os.RemoveAll(bannersDir)

	testBanner := filepath.Join(bannersDir, "test_banner.txt")
	os.WriteFile(testBanner, []byte("test banner content"), 0644)

	banners, err := getAvailableBanners(bannersDir)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if len(banners) != 1 || banners[0] != "test_banner" {
		t.Errorf("Expected [test_banner], got %v", banners)
	}
}

// TestGetInput checks if GetInput correctly interprets command-line arguments
func TestGetInput(t *testing.T) {
	os.Args = []string{"cmd", "Hello", "standard", "--color=red", "--output=output.txt"}
	inputString, bannerName, color, _, outputName, BannerExists, ColoriseAll := GetInput()

	if inputString != "Hello" {
		t.Errorf("Expected inputString 'Hello', got '%s'", inputString)
	}
	if bannerName != "standard" {
		t.Errorf("Expected bannerName 'standard', got '%s'", bannerName)
	}
	if color != "red" {
		t.Errorf("Expected color 'red', got '%s'", color)
	}
	if outputName != "output.txt" {
		t.Errorf("Expected outputName 'output.txt', got '%s'", outputName)
	}
	if !BannerExists {
		t.Error("Expected BannerExists to be true")
	}
	if !ColoriseAll {
		t.Error("Expected ColoriseAll to be true")
	}
}

// TestApplyColor checks if color codes are applied correctly
func TestApplyColor(t *testing.T) {
	text := "Hello"
	color := "red"
	coloredText := applyColor(text, color)

	if !strings.Contains(coloredText, "\033[31mHello\033[0m") {
		t.Errorf("Expected colored text with ANSI red, got '%s'", coloredText)
	}
}

// TestIsKeywordAtPosition checks if keywords are identified correctly at a position
func TestIsKeywordAtPosition(t *testing.T) {
	lineRunes := []rune("Hello World")
	keywordRunes := []rune("World")

	if !isKeywordAtPosition(lineRunes, 6, keywordRunes) {
		t.Error("Expected keyword 'World' to be at position 6")
	}
	if isKeywordAtPosition(lineRunes, 0, keywordRunes) {
		t.Error("Expected keyword 'World' to not be at position 0")
	}
}

// TestCreateBannerMap checks if bannerMap is created correctly
func TestCreateBannerMap(t *testing.T) {
	bannerFileName := "test_banner.txt"
	content := "ASCII art for character A\n\n\n\n\n\n\n\n"
	os.WriteFile(bannerFileName, []byte(content), 0644)
	defer os.Remove(bannerFileName)

	bannerMap, err := createBannerMap(bannerFileName)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if len(bannerMap['A']) != bannerHeight {
		t.Errorf("Expected 8 lines for character 'A', got %d", len(bannerMap['A']))
	}
}
