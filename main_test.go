package main

import (
	"os"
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
		{
			name:  "mixed zero-padding different values",
			input: []string{"file03.png", "file2.png", "file01.png"},
			want:  []string{"file01.png", "file2.png", "file03.png"},
		},
		{
			name:  "same value different padding",
			input: []string{"file1.png", "file01.png", "file001.png"},
			want:  []string{"file1.png", "file01.png", "file001.png"}, // shorter comes first when values equal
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

func TestIncrementNumber(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		// Basic cases
		{"single digit", "1", "2", false},
		{"double digit", "42", "43", false},
		{"triple digit", "999", "1000", false},

		// Zero-padding preservation
		{"two digit padding", "09", "10", false},
		{"three digit padding", "009", "010", false},
		{"four digit padding", "0009", "0010", false},
		{"four digit padding at 99", "0099", "0100", false},

		// Growth beyond original width (minimum, not maximum)
		{"grow from 2 to 3 digits", "99", "100", false},
		{"grow from 3 to 4 digits", "999", "1000", false},
		{"grow padded 3 to 4 digits", "0999", "1000", false},
		{"grow padded 4 to 5 digits", "9999", "10000", false},
		{"grow padded 00999", "00999", "01000", false},

		// Edge cases
		{"zero", "0", "1", false},
		{"zero with padding", "00", "01", false},
		{"large number", "123456", "123457", false},

		// Error cases
		{"invalid non-number", "abc", "", true},
		{"empty string", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := incrementNumber(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("incrementNumber(%q) expected error, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("incrementNumber(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.want {
				t.Errorf("incrementNumber(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestZeroPaddingIntegration(t *testing.T) {
	// Create temporary test directories
	testDir := t.TempDir()
	sourceDir := filepath.Join(testDir, "source")
	destDir := filepath.Join(testDir, "dest")

	if err := os.Mkdir(sourceDir, 0755); err != nil {
		t.Fatalf("failed to create source dir: %v", err)
	}
	if err := os.Mkdir(destDir, 0755); err != nil {
		t.Fatalf("failed to create dest dir: %v", err)
	}

	tests := []struct {
		name       string
		destFiles  []string // files that already exist in dest
		sourceFile string   // file to move from source
		wantName   string   // expected final name in dest
	}{
		{
			name:       "preserve 4-digit padding",
			destFiles:  []string{"file-0001.png", "file-0009.png"},
			sourceFile: "file-0009.png",
			wantName:   "file-0010.png",
		},
		{
			name:       "grow beyond padding width",
			destFiles:  []string{"file-0999.png"},
			sourceFile: "file-0999.png",
			wantName:   "file-1000.png",
		},
		{
			name:       "grow from 4 to 5 digits",
			destFiles:  []string{"file-9999.png"},
			sourceFile: "file-9999.png",
			wantName:   "file-10000.png",
		},
		{
			name:       "preserve 2-digit padding",
			destFiles:  []string{"img-00.jpg", "img-01.jpg"},
			sourceFile: "img-01.jpg",
			wantName:   "img-02.jpg",
		},
		{
			name:       "3-digit padding at boundary",
			destFiles:  []string{"photo-099.txt"},
			sourceFile: "photo-099.txt",
			wantName:   "photo-100.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up from previous test
			os.RemoveAll(sourceDir)
			os.RemoveAll(destDir)
			os.Mkdir(sourceDir, 0755)
			os.Mkdir(destDir, 0755)

			// Create dest files
			for _, f := range tt.destFiles {
				path := filepath.Join(destDir, f)
				if err := os.WriteFile(path, []byte{}, 0644); err != nil {
					t.Fatalf("failed to create dest file %s: %v", f, err)
				}
			}

			// Create source file
			sourcePath := filepath.Join(sourceDir, tt.sourceFile)
			if err := os.WriteFile(sourcePath, []byte("test"), 0644); err != nil {
				t.Fatalf("failed to create source file: %v", err)
			}

			// Move the file
			err := moveFile(sourcePath, destDir, 0)
			if err != nil {
				t.Fatalf("moveFile failed: %v", err)
			}

			// Check the file was moved with correct name
			wantPath := filepath.Join(destDir, tt.wantName)
			if _, err := os.Stat(wantPath); os.IsNotExist(err) {
				// List what's actually in dest
				entries, _ := os.ReadDir(destDir)
				var names []string
				for _, e := range entries {
					names = append(names, e.Name())
				}
				t.Errorf("expected file %s not found. dest contains: %v", tt.wantName, names)
			}

			// Verify source file is gone
			if _, err := os.Stat(sourcePath); !os.IsNotExist(err) {
				t.Errorf("source file %s still exists", sourcePath)
			}
		})
	}
}
