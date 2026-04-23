package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func usage() {
	fmt.Fprintln(os.Stderr, "go run . [OPTION] [STRING] [BANNER]")
}

// loading the baner
func loadBanner(name string) ([][]string, error) {
	path := "banners/" + name + ".txt"
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read banner file %q: %w", path, err)
	}

	// Normalize line endings.
	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	// The file starts with a blank line then each 8-line character block,
	// separated by a single blank line. Splitting by "\n\n" gives one block
	// per character (the first element is the leading newline / empty).
	blocks := strings.Split(content, "\n\n")

	chars := make([][]string, 0, len(blocks))
	for _, block := range blocks {
		block = strings.TrimPrefix(block, "\n")
		if block == "" {
			continue
		}
		lines := strings.Split(block, "\n")
		if len(lines) < 8 {
			continue
		}
		chars = append(chars, lines[:8])
	}

	return chars, nil
}

// printArt renders lines of text as ASCII art and returns the full string.
func printArt(lines []string, chars [][]string) string {
	var sb strings.Builder

	for i, line := range lines {
		if line == "" {
			// An empty segment prints a blank line, unless it's the trailing
			// empty produced by a final \n.
			if i < len(lines)-1 {
				sb.WriteString("\n")
			}
			continue
		}

		// Validate all characters are printable ASCII.
		for _, ch := range line {
			idx := int(ch) - 32 // Getting the index for each Char
			if idx < 0 || idx >= len(chars) {
				// Handling Unsupported Chars
				fmt.Fprintf(os.Stderr, "character %q is not supported\n", ch)
				os.Exit(1)
			}
		}

		// Assemble each of the 8 rows across all characters in the line.
		for row := 0; row < 8; row++ {
			for _, ch := range line {
				idx := int(ch) - 32
				sb.WriteString(chars[idx][row])
			}
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func main() {
	if len(os.Args) != 4 && len(os.Args) != 2 {
		usage()
	}
	inputText := ""
	bannerType := "standard"
	outputFileName := "banner.txt"

	if len(os.Args) == 4 {
		if strings.HasPrefix(os.Args[1], "--output=") {
			outputFileName = strings.TrimPrefix(os.Args[1], "--output=")
		} else {
			usage()
		}
		inputText = os.Args[2]
		bannerType = os.Args[3]
	} else if len(os.Args) == 2 {
		inputText = os.Args[1]
	}

	banner, err := loadBanner(bannerType)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error loading banner:", err)
		return
	}

	inputText = strings.ReplaceAll(inputText, "\\n", "\n")
	lines := strings.Split(inputText, "\n")

	builder := printArt(lines, banner)

	//creating the ouput file
	outputFile, err := os.Create(outputFileName)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error creating output file: ", err)
		return
	}

	//closing the created output file
	defer outputFile.Close()

	//writting to the output file
	writer := bufio.NewWriter(outputFile)

	_, err = writer.WriteString(builder)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error creating output file: ", err)
		return
	}

	writer.Flush()

}
