package main

import (
	"strings"
	"testing"
	"os"
)

var banners = []string{"standard", "shadow", "thinkertoy"}

func TestLoadBanner(t *testing.T) {
	for _, name := range banners {
		chars, err := loadBanner(name)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		if len(chars) != 95 {
			t.Errorf("%s: expected 95 chars, got %d", name, len(chars))
		}
		for i, block := range chars {
			if len(block) != 8 {
				t.Errorf("%s char %d: expected 8 rows, got %d", name, i, len(block))
			}
		}
	}
}

func TestLoadBanner_FileNotFound(t *testing.T) {
	if _, err := loadBanner("nonexistent"); err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestPrintArt_SingleLine(t *testing.T) {
	for _, name := range banners {
		chars, _ := loadBanner(name)
		lines := strings.Split(strings.TrimRight(printArt([]string{"Hello"}, chars), "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("%s 'Hello': expected 8 lines, got %d", name, len(lines))
		}
	}
}

func TestPrintArt_MultiLine(t *testing.T) {
	for _, name := range banners {
		chars, _ := loadBanner(name)
		// Two segments → 8 rows each + trailing newline = 17 parts when split on "\n"
		parts := strings.Split(printArt([]string{"Hello", "World"}, chars), "\n")
		if len(parts) != 17 {
			t.Errorf("%s multi-line: expected 17 parts, got %d", name, len(parts))
		}
		// Last part should be empty string (trailing newline)
		if parts[16] != "" {
			t.Errorf("%s multi-line: expected trailing empty at index 16, got %q", name, parts[16])
		}
	}
}

func TestPrintArt_TrailingNewline(t *testing.T) {
	chars, _ := loadBanner("standard")
	if strings.HasSuffix(printArt([]string{"A", ""}, chars), "\n\n") {
		t.Error("trailing newline doubled")
	}
}

func TestPrintArt_AllPrintableASCII(t *testing.T) {
	var sb strings.Builder
	for ch := 32; ch <= 126; ch++ {
		sb.WriteRune(rune(ch))
	}
	for _, name := range banners {
		chars, _ := loadBanner(name)
		lines := strings.Split(strings.TrimRight(printArt([]string{sb.String()}, chars), "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("%s all ASCII: expected 8 lines, got %d", name, len(lines))
		}
	}
}

func TestOutputFile(t *testing.T) {
	for _, name := range banners {
		chars, _ := loadBanner(name)
		art := printArt([]string{"Hello"}, chars)
		path := t.TempDir() + "/out.txt"
		f, _ := os.Create(path)
		f.WriteString(art)
		f.Close()
		data, err := os.ReadFile(path)
		if err != nil || string(data) != art {
			t.Errorf("%s: output file mismatch", name)
		}
	}
}