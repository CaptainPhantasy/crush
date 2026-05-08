Read a file by path with line numbers; supports offset and line limit (default 2000, max 200KB); renders images (PNG, JPEG, GIF, BMP, SVG, WebP); use ls for directories.

<usage>
- Provide file path to read
- Optional offset: start reading from specific line (0-based)
- Optional limit: control lines read (default 2000)
- Don't use for directories (use LS tool instead)
- Supports image files (PNG, JPEG, GIF, BMP, SVG, WebP)
</usage>

<features>
- Displays contents with line numbers
- Can read from any file position using offset
- Handles large files by limiting lines read
- Auto-truncates very long lines for display
- Suggests similar filenames when file not found
- Renders image files directly in terminal
</features>

<limitations>
- Max file size: 200KB
- Default limit: 2000 lines
- Lines >2000 chars truncated
- Binary files (except images) cannot be displayed
</limitations>

<cross_platform>
- Handles Windows (CRLF) and Unix (LF) line endings
- Works with forward slashes (/) and backslashes (\)
- Auto-detects text encoding for common formats
</cross_platform>

<errors>
- `file_path is required` → No path provided → Provide a file path. Use `ls` to list available files or `glob` to find files matching a pattern.
- `File not found: <path>` → Path does not point to an existing file → Verify the path with `ls`. Check for typos, case sensitivity, and relative vs absolute path issues. Use `glob` to search for similarly named files. Stop if the file genuinely does not exist.
- `Path is a directory, not a file` → Path points to a directory → Use `ls` to browse the directory contents, or provide a file path instead.
- `File is too large` → File exceeds 5MB limit → Use `offset` and `limit` parameters to read specific sections. Use `grep` to find relevant content first, then read targeted ranges.
- `File content is not valid UTF-8` → File is binary → Use `bash` with `file <path>` to identify the file type. Use `xxd` or `hexdump` for binary inspection if needed.
- `This model does not support image data` → Image file requested with non-vision model → The current model cannot process images. Describe what you need from the image instead.
</errors>

<tips>
- Use with Glob to find files first
- For code exploration: Grep to find relevant files, then View to examine
- For large files: use offset parameter for specific sections
- View tool automatically detects and renders image files
</tips>
