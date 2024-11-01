package main

import (
	"strings"
	"testing"
)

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
