package main

import (
	"fmt"
	"os"
	"strings"
)

const charHeight = 8

func loadBanner(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

func getBannerFile(style string) (string, error) {
	switch style {
	case "standard", "shadow", "thinkertoy", "standards":
		return style + ".txt", nil
	default:
		return "", fmt.Errorf("invalid banner style")
	}
}

// Build banner instead of printing
func buildBanner(input string, banner []string) string {
	var result strings.Builder
	lines := strings.Split(input, "\n")

	for li, text := range lines {

		if text == "" {
			if li < len(lines)-1 {
				result.WriteString("\n")
			}
			continue
		}

		for row := 0; row < charHeight; row++ {
			for _, r := range text {
				if r < 32 || r > 126 {
					continue
				}
				index := (int(r)-32)*9 + 1 + row
				result.WriteString(banner[index])
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}

func processor(input, style string) string {

	// Expect: program "text" style
	// if len(os.Args) != 3 {
	// 	fmt.Println("Usage: go run . \"text\" <style>")
	// 	return ""
	// }

	// Get banner file
	file, err := getBannerFile(style)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	// Load banner
	banner, err := loadBanner(file)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	// Build ASCII art
	return buildBanner(input, banner)
}
