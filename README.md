# merge-numbered-files

Moves files to a destination directory, automatically renaming on conflict by incrementing numbers in the filename. Useful for merging browser downloads with names like `image(1).png`, `image(2).png`.

## Installation

```bash
go build -o merge-numbered-files
```

## Usage

```bash
merge-numbered-files [options] <sourcefile>... <dest-directory>
```

Examples:
```bash
# Move files, rename on conflict
merge-numbered-files download/image(1).png download/image(2).png dest/

# Move multiple files
merge-numbered-files source/*.png dest/

# Show what gets renamed (use -v flag)
merge-numbered-files -v source/*.txt dest/
```

## How it works

### Number incrementing

When a source file conflicts with a file in the destination, the **last** number in the source filename is incremented until no conflict exists.

Examples:
- `image(5).png` → `image(6).png`
- `file-1000.txt` → `file-1001.txt`
- `JKLH:4(.png` → `JKLH:5(.png`
- `image(1)(3).png` → `image(1)(4).png` (only last number changes)

Works with any separator (parentheses, dashes, underscores, colons, etc.). Files without numbers that conflict will be skipped with an error.

### Zero-padding preservation

Zero-padding is preserved as a minimum width, but numbers can grow beyond it:
- `file-0009.png` → `file-0010.png` (preserves 4-digit width)
- `file-0999.png` → `file-1000.png` (grows to 4 digits)
- `file-9999.png` → `file-10000.png` (grows to 5 digits)

### Source file processing order

Source files are sorted by basename using natural/numeric ordering before processing. This prevents gaps when moving multiple numbered files.

Example: Moving `file1.png` through `file10.png` into a directory that already has `file1.png` results in consecutive renaming as `file2.png` through `file11.png`. Without natural sorting, files would be processed in lexicographic order (`file1.png`, `file10.png`, `file2.png`, ...) causing scattered numbering with gaps.
