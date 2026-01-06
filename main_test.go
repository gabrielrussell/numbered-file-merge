package main

import (
	"path/filepath"
	"sort"
	"testing"
)

func TestNaturalLess(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want bool
	}{
		{"simple numbers", "file1.png", "file2.png", true},
		{"double digits", "file2.png", "file10.png", true},
		{"same prefix different numbers", "file9.png", "file10.png", true},
		{"larger numbers", "file99.png", "file100.png", true},
		{"equal strings", "file1.png", "file1.png", false},
		{"reverse order", "file10.png", "file2.png", false},
		{"different prefixes", "afile1.png", "bfile1.png", true},
		{"multiple numbers", "file1-2.png", "file1-10.png", true},
		{"multiple numbers different first", "file2-1.png", "file1-10.png", false},
		{"leading zeros", "file001.png", "file002.png", true},
		{"leading zeros vs no zeros", "file1.png", "file01.png", true}, // 1 == 01 numerically, so shorter string comes first
		{"parentheses", "image(1).png", "image(2).png", true},
		{"parentheses double digit", "image(2).png", "image(10).png", true},
		{"mixed separators", "file-1.png", "file_2.png", true}, // '-' < '_' in ASCII
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := naturalLess(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("naturalLess(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestNaturalSortBasenames(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "basic numeric sort",
			input: []string{"file10.png", "file2.png", "file1.png"},
			want:  []string{"file1.png", "file2.png", "file10.png"},
		},
		{
			name:  "user example with paths",
			input: []string{"a/file1.png", "a/file10.png", "a/file2.png", "b/file3.png"},
			want:  []string{"a/file1.png", "a/file2.png", "b/file3.png", "a/file10.png"},
		},
		{
			name:  "multiple files from different dirs",
			input: []string{"b/file2.png", "a/file10.png", "c/file1.png", "a/file5.png"},
			want:  []string{"c/file1.png", "b/file2.png", "a/file5.png", "a/file10.png"},
		},
		{
			name:  "consecutive numbers 1-10",
			input: []string{"file10.png", "file9.png", "file8.png", "file7.png", "file6.png", "file5.png", "file4.png", "file3.png", "file2.png", "file1.png"},
			want:  []string{"file1.png", "file2.png", "file3.png", "file4.png", "file5.png", "file6.png", "file7.png", "file8.png", "file9.png", "file10.png"},
		},
		{
			name:  "parentheses numbering",
			input: []string{"image(10).png", "image(2).png", "image(1).png"},
			want:  []string{"image(1).png", "image(2).png", "image(10).png"},
		},
		{
			name:  "multiple numbers per filename",
			input: []string{"img(2)(10).png", "img(1)(5).png", "img(2)(2).png"},
			want:  []string{"img(1)(5).png", "img(2)(2).png", "img(2)(10).png"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to sort
			got := make([]string, len(tt.input))
			copy(got, tt.input)

			// Sort using basename only (like the main code does)
			sort.Slice(got, func(i, j int) bool {
				baseI := filepath.Base(got[i])
				baseJ := filepath.Base(got[j])
				return naturalLess(baseI, baseJ)
			})

			// Compare results
			if len(got) != len(tt.want) {
				t.Fatalf("length mismatch: got %d, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("position %d: got %q, want %q\nfull result: %v", i, got[i], tt.want[i], got)
					break
				}
			}
		})
	}
}
