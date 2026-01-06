# merge-numbered-files

A command-line tool for moving files to a destination directory with intelligent conflict resolution. When filename conflicts occur, the tool automatically increments the last number in the source filename until a non-conflicting name is found.

## Features

- Handles any numbering scheme (parentheses, dashes, underscores, colons, etc.)
- Works with multi-digit numbers
- Preserves zero-padding (e.g., `file-0009.png` → `file-0010.png`)
- Zero-padding acts as minimum width, not maximum (e.g., `file-0999.png` → `file-1000.png`)
- Only modifies the last number in filenames with multiple numbers
- Natural/numeric sorting of source files prevents gaps in renumbering
- Quiet by default (Unix-style)
- Optional verbosity levels for debugging and monitoring

## Installation

Requires Go 1.16 or later.

```bash
go build -o merge-numbered-files
```

## Usage

```bash
merge-numbered-files [-v|-vv|--verbose[=N]] <sourcefile>... <dest-directory>
```

### Options

**Verbosity levels:**
- No flag (default): Quiet mode - only show errors
- `-v` or `--verbose`: Show files that were renamed due to conflicts (level 1)
- `-v -v` or `-vv` or `--verbose=2`: Show all file moves (level 2)

You can specify verbosity in two ways:
1. Count `-v` flags: each `-v` increments the verbosity level
2. Use `--verbose` with an optional value: `--verbose` (level 1) or `--verbose=N`

### Examples

```bash
# Quiet mode (default)
merge-numbered-files image(1).png image(2).png dest/

# Show renames only (level 1)
merge-numbered-files -v *.png dest/
merge-numbered-files --verbose *.png dest/

# Show all moves (level 2)
merge-numbered-files -v -v *.txt dest/
merge-numbered-files -vv *.txt dest/
merge-numbered-files --verbose=2 *.txt dest/
```

## Behavior

When a source file conflicts with an existing file in the destination directory, the tool:

1. Extracts the **last** number from the source filename
2. Increments that number until no conflict exists
3. Moves the file with the new name

### Examples

- `image(5).png` conflicts with existing `image(5).png` → renamed to `image(6).png`
- `file-1000.txt` conflicts with existing `file-1000.txt` → renamed to `file-1001.txt`
- `JKLH:4(.png` conflicts with existing `JKLH:4(.png` → renamed to `JKLH:5(.png`
- `image(1)(3).png` conflicts → only the last number changes: `image(1)(4).png`
- `file-0009.png` conflicts → preserves padding: `file-0010.png`
- `file-0999.png` conflicts → grows beyond padding: `file-1000.png`

If a source file conflicts but contains no number, the tool will skip it and report an error.

### Processing Order

Source files are sorted using natural/numeric ordering by basename before processing. This ensures consecutive renumbering when moving multiple numbered files. For example, when moving `file1.png` through `file10.png` into a directory that already has `file1.png`, they will be renumbered consecutively as `file2.png` through `file11.png` (not scattered with gaps).

## License

Public domain
