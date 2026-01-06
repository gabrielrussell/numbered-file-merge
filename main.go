package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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

// incrementNumber increments the number string
// Currently does simple increment; future enhancement will preserve zero-padding
func incrementNumber(numStr string) (string, error) {
	num, err := strconv.Atoi(numStr)
	if err != nil {
		return "", err
	}
	num++

	// TODO: Add zero-padding preservation here
	// For now, just return the incremented number as string
	return strconv.Itoa(num), nil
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
