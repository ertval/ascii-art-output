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
	// Check if at least 2 aruments exist
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Get the list of available banners
	availableBanners, err := getAvailableBanners("banners")
	if err != nil {
		fmt.Println("Error retrieving available banners:", err)
		os.Exit(1)
	}

	// Create a set of available banners for quick lookup
	bannerSet := make(map[string]bool)
	for _, b := range availableBanners {
		bannerSet[strings.ToLower(b)] = true
	}

	// Initialize variables
	var inputString string
	var bannerName string = "standard" // Default banner
	var color string = "white"
	var keywordToColor string
	ColoriseAll := true
	BannerExists := true
	outputName := "result.txt"

	// Iterate over the command-line arguments starting from index 1
	i := 1
	for i < len(os.Args) {
		arg := os.Args[i]
		if strings.HasPrefix(arg, "--color=") {
			color = strings.TrimPrefix(arg, "--color=")
			// Do not increment 'i' here
			if i+1 < len(os.Args) {
				keywordCandidate := os.Args[i+1]

				// Check if the next argument is not an option or banner name
				ColoriseOneWord := !strings.HasPrefix(keywordCandidate, "--") && !bannerSet[strings.ToLower(keywordCandidate)]
				if ColoriseOneWord == true {
					keywordToColor = keywordCandidate
					ColoriseAll = false
				}

			}

			// check if its output argument
		} else if strings.HasPrefix(arg, "--output=") {
			filename := strings.TrimPrefix(arg, "--output=")
			if filename == "" {
				fmt.Printf("Error: Output file name cannot be empty.\n")
				os.Exit(1)
			}
			outputName = filename
			// check if its banner
		} else if bannerSet[strings.ToLower(arg)] {
			bannerName = arg
			// if not any of the above make it input
		}
		if !strings.HasPrefix(arg, "--") {
			inputString = arg
		}

		i++
	}

	if ColoriseAll == true {
		keywordToColor = inputString
	}

	// UNCOMMENT ONLY FOR DEBBUGING
	/*
		fmt.Println("Keyword:", keywordToColor)
		fmt.Println("color:", color)
		fmt.Printf("Input String: %s\n", inputString)
		fmt.Printf("Banner Name: %s\n", bannerName)
		fmt.Printf("Output File: %s\n", outputName)

		//*/
	if !bannerSet[strings.ToLower(bannerName)] {
		BannerExists = false
		fmt.Printf("Banner %s does not exist. Using standard.\n", bannerName)
	}
	// Load the banner file
	bannerFilePath := filepath.Join("banners", bannerName+".txt")
	bannerMap, err := createBannerMap(bannerFilePath)
	if err != nil || BannerExists == false {
		fmt.Println("Available banners are:")
		for _, b := range availableBanners {
			fmt.Println("-", b)
		}

	}

	// Open the output file for writing (overwrites existing content)
	outputFile, err := os.Create(outputName)
	if err != nil {
		fmt.Printf("Error creating output file '%s': %v\n", outputName, err)
		os.Exit(1)
	}
	defer outputFile.Close()
	// Create a buffered writer
	writer := bufio.NewWriter(outputFile)
	// Replace occurrences of '\\n' with '\n' to handle newlines
	inputString = strings.ReplaceAll(inputString, "\\n", "\n")

	// Split the input string by newline characters
	lines := strings.Split(inputString, "\n")

	// Process each line separately
	for _, line := range lines {
		// Handle empty lines
		if line == "" {
			writer.WriteString("\n")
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
						if !ok {
							artLines = bannerMap[' ']
						}
						outputArtLine := artLines[i]
						outputArtLine = applyColor(outputArtLine, color)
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
					outputLine += artLines[i]
					pos++
				}
			}
			// Write the output line to the file
			writer.WriteString(outputLine + "\n")
		}
	}

	// Flush the writer buffer to ensure all data is written to the file
	err = writer.Flush()
	if err != nil {
		fmt.Printf("Error writing to output file '%s': %v\n", outputName, err)
		os.Exit(1)
	}
}
