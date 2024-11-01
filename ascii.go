package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const bannerHeight = 8

func main() {
	// Get the list of available banners
	availableBanners, err := getAvailableBanners("banners")
	if err != nil {
		fmt.Errorf("Error retrieving available banners: %v", err)
		return
		// os.Exit(1)
	}

	inputString, bannerName, color, keywordToColor, outputName, BannerExists, ColoriseAll := GetInput()

	// Load the banner file
	bannerFilePath := filepath.Join("banners", bannerName+".txt")
	bannerMap, err := createBannerMap(bannerFilePath)
	if err != nil || BannerExists == false {
		fmt.Println("Available banners are:")
		for _, b := range availableBanners {
			fmt.Println("-", b)
		}

	}

	// Replace occurrences of '\\n' with '\n' to handle newlines
	inputString = strings.ReplaceAll(inputString, "\\n", "\n")

	// Split the input string by newline characters
	lines := strings.Split(inputString, "\n")
	var output string
	// Process each line separately
	for _, line := range lines {
		// Handle empty lines
		if line == "" {
			output += "\n"
			continue
		}

		// Convert line and keyword to runes for proper Unicode handling
		lineRunes := []rune(line)
		keywordRunes := []rune(keywordToColor)
		lineLength := len(lineRunes)
		keywordLength := len(keywordRunes)

		// Generate ASCII art for the line
		for i := 0; i < bannerHeight; i++ {
			var outputLine string
			pos := 0
			for pos < lineLength {
				// Check if current position is the start of the keyword
				if isKeywordAtPosition(lineRunes, pos, keywordRunes) {
					// Apply color to each character in the keyword
					for k := 0; k < keywordLength; k++ {
						ch := lineRunes[pos+k]
						artLines, ok := bannerMap[ch]
						if ok == false {
							artLines = bannerMap[' ']
						}
						outputArtLine := artLines[i]
						if outputName == "" {
							outputArtLine = applyColor(outputArtLine, color)
						}
						outputLine += outputArtLine
					}
					pos += keywordLength
				} else {
					// Process non-keyword characters normally
					ch := lineRunes[pos]
					artLines, ok := bannerMap[ch]
					if !ok {
						artLines = bannerMap[' ']
					}
					if ColoriseAll == true && outputName == "" {
						outputLine += applyColor(artLines[i], color)
					} else {
						outputLine += artLines[i]
					}
					pos++
				}
			}
			// Write the output line to the file
			output += outputLine + "\n"
		}
	}
	if outputName == "" {
		fmt.Print(output)
	} else {
		// Open the output file for writing (overwrites existing content)
		outputFile, err := os.Create(outputName)
		if err != nil {
			fmt.Printf("Error creating output file '%s': %v\n", outputName, err)
			os.Exit(1)
		}
		defer outputFile.Close()

		// Create a buffered writer
		writer := bufio.NewWriter(outputFile)
		// Write the output line to the file
		writer.WriteString(output)
		// Flush the writer buffer to ensure all data is written to the file
		err = writer.Flush()
		if err != nil {
			fmt.Printf("Error writing to output file '%s': %v\n", outputName, err)
			os.Exit(1)
		}

	}
}
