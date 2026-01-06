package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"unicode"
)

// verbosityFlag implements flag.Value to support both -v counting and --verbose=N
type verbosityFlag int

func (v *verbosityFlag) Set(s string) error {
	if s == "" || s == "true" {
		// -v with no value or boolean true, increment
		*v++
		return nil
	}
	if s == "false" {
		// Boolean false, don't change
		return nil
	}
	// --verbose=N
	val, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("invalid verbosity level: %s", s)
	}
	*v = verbosityFlag(val)
	return nil
}

func (v *verbosityFlag) String() string {
	return strconv.Itoa(int(*v))
}

func (v *verbosityFlag) IsBoolFlag() bool {
	// Allows -v without a value
	return true
}

// filenameParts holds the decomposed filename with the last number extracted
type filenameParts struct {
	prefix string // everything before the last number
	number string // the last number as a string (preserves format for future padding support)
	suffix string // everything after the last number
}

// parseLastNumber extracts the last number from a filename
// Returns nil if no number is found
func parseLastNumber(filename string) *filenameParts {
	// Regex to find the last number in the filename
	re := regexp.MustCompile(`^(.*?)(\d+)([^\d]*)$`)
	matches := re.FindStringSubmatch(filename)

	if matches == nil {
		return nil
	}

	return &filenameParts{
		prefix: matches[1],
		number: matches[2],
		suffix: matches[3],
	}
}

// incrementNumber increments the number string while preserving zero-padding
// The original width acts as a minimum, but numbers can grow beyond it
func incrementNumber(numStr string) (string, error) {
	num, err := strconv.Atoi(numStr)
	if err != nil {
		return "", err
	}
	num++

	// Preserve zero-padding: use original width as minimum
	width := len(numStr)
	return fmt.Sprintf("%0*d", width, num), nil
}

// reconstructFilename rebuilds the filename from parts
func reconstructFilename(parts *filenameParts) string {
	return parts.prefix + parts.number + parts.suffix
}

// findNonConflictingName finds a filename that doesn't conflict in destDir
func findNonConflictingName(filename string, destDir string) (string, error) {
	destPath := filepath.Join(destDir, filename)

	// If no conflict, return original filename
	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		return filename, nil
	}

	// Conflict exists, parse the filename
	parts := parseLastNumber(filename)
	if parts == nil {
		return "", fmt.Errorf("file %s has a conflict but contains no number to increment", filename)
	}

	// Keep incrementing until we find a non-conflicting name
	for {
		newNum, err := incrementNumber(parts.number)
		if err != nil {
			return "", fmt.Errorf("error incrementing number: %w", err)
		}
		parts.number = newNum

		newFilename := reconstructFilename(parts)
		newDestPath := filepath.Join(destDir, newFilename)

		if _, err := os.Stat(newDestPath); os.IsNotExist(err) {
			return newFilename, nil
		}
	}
}

// moveFile moves a source file to destination directory, handling conflicts
func moveFile(sourcePath string, destDir string, verbosity int) error {
	filename := filepath.Base(sourcePath)

	// Find a non-conflicting name
	finalFilename, err := findNonConflictingName(filename, destDir)
	if err != nil {
		return err
	}

	destPath := filepath.Join(destDir, finalFilename)

	// Perform the move
	err = os.Rename(sourcePath, destPath)
	if err != nil {
		return fmt.Errorf("error moving %s to %s: %w", sourcePath, destPath, err)
	}

	// Report based on verbosity level
	wasRenamed := finalFilename != filename
	if verbosity >= 2 || (verbosity >= 1 && wasRenamed) {
		if wasRenamed {
			fmt.Printf("Moved %s -> %s (renamed to avoid conflict)\n", sourcePath, destPath)
		} else {
			fmt.Printf("Moved %s -> %s\n", sourcePath, destPath)
		}
	}

	return nil
}

// naturalLess compares two strings using natural/numeric ordering
func naturalLess(a, b string) bool {
	ia, ib := 0, 0

	for ia < len(a) && ib < len(b) {
		// Check if both positions start with a digit
		aIsDigit := unicode.IsDigit(rune(a[ia]))
		bIsDigit := unicode.IsDigit(rune(b[ib]))

		if aIsDigit && bIsDigit {
			// Both are digits, extract and compare numbers
			aNumStart := ia
			for ia < len(a) && unicode.IsDigit(rune(a[ia])) {
				ia++
			}
			bNumStart := ib
			for ib < len(b) && unicode.IsDigit(rune(b[ib])) {
				ib++
			}

			aNum, _ := strconv.Atoi(a[aNumStart:ia])
			bNum, _ := strconv.Atoi(b[bNumStart:ib])

			if aNum != bNum {
				return aNum < bNum
			}
		} else if aIsDigit != bIsDigit {
			// One is digit, one is not - digit comes before non-digit
			return aIsDigit
		} else {
			// Both are non-digits, compare characters
			if a[ia] != b[ib] {
				return a[ia] < b[ib]
			}
			ia++
			ib++
		}
	}

	// If we've exhausted one string, the shorter one comes first
	return len(a) < len(b)
}

func main() {
	var verbosity verbosityFlag
	flag.Var(&verbosity, "v", "increase verbosity (can be repeated: -v -v or -vv)")
	flag.Var(&verbosity, "verbose", "set verbosity level (--verbose or --verbose=N)")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s [-v|-vv|--verbose[=N]] <sourcefile>... <dest-directory>\n", os.Args[0])
		os.Exit(1)
	}

	destDir := args[len(args)-1]
	sourceFiles := args[:len(args)-1]

	// Sort source files using natural/numeric ordering on basenames only
	sort.Slice(sourceFiles, func(i, j int) bool {
		baseI := filepath.Base(sourceFiles[i])
		baseJ := filepath.Base(sourceFiles[j])
		return naturalLess(baseI, baseJ)
	})

	// Verify destination is a directory
	destInfo, err := os.Stat(destDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: destination %s: %v\n", destDir, err)
		os.Exit(1)
	}
	if !destInfo.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: destination %s is not a directory\n", destDir)
		os.Exit(1)
	}

	// Process each source file
	hadErrors := false
	for _, sourceFile := range sourceFiles {
		// Verify source exists and is a file
		sourceInfo, err := os.Stat(sourceFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: source %s: %v\n", sourceFile, err)
			hadErrors = true
			continue
		}
		if sourceInfo.IsDir() {
			fmt.Fprintf(os.Stderr, "Error: source %s is a directory, skipping\n", sourceFile)
			hadErrors = true
			continue
		}

		// Move the file
		err = moveFile(sourceFile, destDir, int(verbosity))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			hadErrors = true
			continue
		}
	}

	if hadErrors {
		os.Exit(1)
	}
}
