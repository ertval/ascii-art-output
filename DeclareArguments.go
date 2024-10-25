package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func GetInput() (inputString string, bannerName string, color string, keywordToColor string, outputName string, BannerExists bool, ColoriseAll bool) {
	// Initialize variables
	bannerName = "standard" // Default banner
	ColoriseAll = true
	BannerExists = true
	outputName = ""
	bannerSet, err := loadTheBanners()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Check if at least 2 aruments exist
	if len(os.Args) < 2 || len(os.Args) > 6 {
		printUsage()
		os.Exit(1)
	}

	// Check if its not string for the STRING BANNER format
	if len(os.Args) == 3 && bannerSet[strings.ToLower(os.Args[1])] && bannerSet[strings.ToLower(os.Args[2])] {
		inputString = os.Args[1]
	} else if bannerSet[strings.ToLower(os.Args[1])] && len(os.Args) == 3 || (strings.HasPrefix(os.Args[1], "--") && (strings.HasPrefix(os.Args[2], "--"))) {
		printUsage()
		os.Exit(1)
	}
	// Check always,if option color exists and its not at the end.
	if strings.HasPrefix(os.Args[len(os.Args)-1], "--color=") && len(os.Args) > 2 {
		printUsage()
		os.Exit(1)
	}
	// Incase banner is given as the only argument means its the string
	SetBanner := true
	if len(os.Args) == 2 && bannerSet[strings.ToLower(os.Args[1])] {
		inputString = os.Args[1]
		SetBanner = false
	}
	// Iterate over the command-line arguments starting from index 1
	i := 1
	for i < len(os.Args) {
		arg := os.Args[i]
		if strings.HasPrefix(arg, "--color=") {
			color = strings.TrimPrefix(arg, "--color=")
			// Do not increment 'i' here
			if i+2 < len(os.Args) {
				// since the next arg from the color will be the keyword or the string
				keywordCandidate := os.Args[i+1]
				stringCandidate := os.Args[i+2]
				// Check if the next arguments are not an option or banner name
				ColoriseOneWord := !strings.HasPrefix(keywordCandidate, "--") && !bannerSet[strings.ToLower(keywordCandidate)] && !strings.HasPrefix(stringCandidate, "--") && !bannerSet[strings.ToLower(stringCandidate)]
				if ColoriseOneWord == true {
					keywordToColor = keywordCandidate
					ColoriseAll = false
					inputString = stringCandidate
				}
			} else {
				// if only 2 arguments are given with this option --color= means there is no keyword to search and the next argument is the string
				inputString = os.Args[i+1]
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
		} else if bannerSet[strings.ToLower(arg)] && SetBanner == true {
			bannerName = arg
		}
		// check for valid inputs (this is used incase color option doesnt exist)
		if !strings.HasPrefix(arg, "--") && (inputString == "") {
			inputString = arg
		}
		fmt.Println(inputString, "," ,i)
		i++

	}

	// Check if you need to colorise the hole string
	if ColoriseAll == true {
		keywordToColor = inputString
	}
	// IF for string and color positions
	ColorPosition := 0
	StringPosition := 0
	for i := range os.Args {
		arg := os.Args[i]
		if strings.HasPrefix(arg, "--color=") {
			ColorPosition = i
		}
		if inputString == arg {
			StringPosition = i
		}
	}
	if ColorPosition > StringPosition {
		fmt.Println("\033[31mOption Color must be before the string\033[37m")
		printUsage()
		os.Exit(1)
	}
	// UNCOMMENT ONLY FOR DEBBUGING
	
		fmt.Println("Keyword:", keywordToColor)
		fmt.Println("color:", color)
		fmt.Printf("Input String: %s\n", inputString)
		fmt.Printf("Banner Name: %s\n", bannerName)
		fmt.Printf("Output File: %s\n", outputName)

		//*/
	count := 0
	// check if more than one banners are given
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		for j := len(os.Args) - 1; j > 0; j-- {
			if os.Args[j] == arg && bannerSet[strings.ToLower(arg)] {
				count++
			}
		}
		if count < 2 || (count <= 2 && bannerName == inputString) || (bannerName == inputString && color != "" && count <= 3) {
			count = 0
		} else {
			fmt.Println("Detected more than 1 banner format.")
			printUsage()
			os.Exit(1)
			break
		}
	}

	if !bannerSet[strings.ToLower(bannerName)] {
		BannerExists = false
		fmt.Printf("Banner %s does not exist. Using standard.\n", bannerName)
	}

	// Check if any usuless arguments are given
	arguments := []string{"--output=" + outputName, bannerName, inputString, keywordToColor, "--color=" + color}

	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if !(slices.Contains(arguments, arg)) {
			fmt.Println("Exitting..... Unkown Command --> " + arg)
			os.Exit(1)
		}
	}
	return inputString, bannerName, color, keywordToColor, outputName, BannerExists, ColoriseAll
}
