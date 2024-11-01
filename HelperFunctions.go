package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Helper function to print usage instructions
func printUsage() {
	usage := `
Usage: go run . [OPTION] [STRING] [BANNER]

Options:
  --output=<fileName.txt>    Specify the output file name (default: result.txt)

Arguments:
  STRING                     The input string for ASCII art.
  BANNER                     The banner style (e.g., standard, shadow, block).
  --color                    The color (e.g., red, yellow, cyan. The string should be placed after the option).
  --output                   The output file name.
Example:
  go run . --output=hello.txt "Hello, World!" standard
  go run . "Hello, World!" standard --output=hello.txt
  go run . standard --output=hello.txt "Hello, World!"
  go run . --color=<color> <substring to be colored> "something"
  go run . --color=<cyan> some "something"

  ` + "\033[31mUsing" + ` only TEXT and BANNER REQUIRES the FORMAT : ` + "\033[37m" + `go run . [STRING] [BANNER]

`
	fmt.Println(usage)
}

// COLORS
// Checks if the keyword matches the line starting from the current position
func isKeywordAtPosition(lineRunes []rune, pos int, keywordRunes []rune) bool {
	if pos+len(keywordRunes) > len(lineRunes) {
		return false
	}
	for i := 0; i < len(keywordRunes); i++ {
		if lineRunes[pos+i] != keywordRunes[i] {
			return false
		}
	}
	return true
}

// Applies the ANSI color code to the given text
func applyColor(text, color string) string {
	colorCode := getColorCode(color)
	resetCode := "\033[0m"
	return colorCode + text + resetCode
}

// Maps color names to ANSI color codes
func getColorCode(color string) string {
	parts := strings.Fields(strings.ToLower(color))
	colorCodes := ""
	for _, part := range parts {
		switch part {
		// Text Colors
		case "black", "rgb(0,0,0)":
			colorCodes += "\033[30m" // ANSI
		case "red", "rgb(255,0,0)":
			colorCodes += "\033[31m" // ANSI
		case "green", "rgb(0,255,0)":
			colorCodes += "\033[32m" // ANSI
		case "yellow", "rgb(255,255,0)":
			colorCodes += "\033[33m" // ANSI
		case "blue", "rgb(0,0,255)":
			colorCodes += "\033[34m" // ANSI
		case "magenta", "rgb(255,0,255)":
			colorCodes += "\033[35m" // ANSI
		case "cyan", "rgb(0,255,255)":
			colorCodes += "\033[36m" // ANSI
		case "white", "rgb(255,255,255)":
			colorCodes += "\033[37m" // ANSI
		case "bright", "light":
			// Skip, as 'bright' is part of the next color
		case "bright black", "gray", "grey", "rgb(169,169,169)":
			colorCodes += "\033[90m" // ANSI
		}
	}
	if colorCodes == "" {
		return "\033[37m" // Default to white if no valid color code is found
	}
	return colorCodes
}

// BANNER
// createBannerMap loads the banner file and returns a map of rune to ASCII art lines
func createBannerMap(bannerFileName string) (map[rune][]string, error) {
	bannerFile, err := os.Open(bannerFileName)
	if err != nil {
		return nil, err
	}
	defer bannerFile.Close()

	bannerMap := make(map[rune][]string)
	scanner := bufio.NewScanner(bannerFile)

	// ASCII codes from space (32) to tilde (126)
	startChar := 32
	endChar := 126

	// Skip the first line if it's empty
	if scanner.Scan() {
		if scanner.Text() == "" {
			// Continue to the next line
		} else {
			// Reset scanner to the beginning
			bannerFile.Seek(0, 0)
			scanner = bufio.NewScanner(bannerFile)
		}
	}

	// Read the ASCII art for each character
	for asciiCode := startChar; asciiCode <= endChar; asciiCode++ {
		var artLines []string
		for i := 0; i < bannerHeight; i++ {
			if scanner.Scan() {
				artLines = append(artLines, scanner.Text())
			} else {
				return nil, fmt.Errorf("unexpected EOF while reading ASCII art for character %d", asciiCode)
			}
		}
		// Add the character and its ASCII art to the map
		bannerMap[rune(asciiCode)] = artLines
		// Skip the empty line between characters
		scanner.Scan()
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return bannerMap, nil
}

// getAvailableBanners lists the available banners in the banners directory
func  getAvailableBanners(bannersDir string) ([]string, error) {
	filesDir, err := os.ReadDir(bannersDir)
	if err != nil {
		return nil, err
	}

	var banners []string
	for _, file := range filesDir {
		if !file.IsDir() {
			name := file.Name()
			if strings.HasSuffix(name, ".txt") {
				bannerName := strings.TrimSuffix(name, ".txt")
				banners = append(banners, bannerName)
			}
		}
	}
	return banners, nil
}

func loadTheBanners() (map[string]bool, error) {
	// Get the list of available banners
	availableBanners, err := getAvailableBanners("banners")
	if err != nil {
		return nil, fmt.Errorf("Error retrieving available banners: %v", err)
	}

	// Create a set of available banners for quick lookup
	bannerSet := make(map[string]bool)
	for _, b := range availableBanners {
		bannerSet[strings.ToLower(b)] = true
	}

	// Return the bannerSet
	return bannerSet, nil
}

// GetOutputFileName extracts the filename from a string formatted as "--output=<fileName.txt>" or "--output=fileName.txt"
// It returns the filename and an error if the format is incorrect or the flag is not found.
// func GetOutputFileName(arg string) (string, error) {
//     const prefix = "--output="

//     // Check if the argument starts with the expected prefix
//     if !strings.HasPrefix(arg, prefix) {
//         return "", errors.New("argument does not start with '--output='")
//     }

//     // Extract the value after the prefix
//     value := strings.TrimPrefix(arg, prefix)

//     // Remove angle brackets if present
//     value = strings.Trim(value, "<>")

//     // Validate that the extracted value is not empty
//     if value == "" {
//         return "result", errors.New("no filename provided after '--output=', set to default")
//     }

//     return value, nil
// }
