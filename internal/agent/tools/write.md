Create or overwrite a file with given content; auto-creates parent dirs. Cannot append. Read the file first to avoid conflicts. For surgical changes use edit or multiedit.

<usage>
- Provide file path to write
- Include content to write to file
- Tool creates necessary parent directories automatically
</usage>

<features>
- Creates new files or overwrites existing ones
- Auto-creates parent directories if missing
- Checks if file modified since last read for safety
- Avoids unnecessary writes when content unchanged
</features>

<limitations>
- Read file before writing to avoid conflicts
- Cannot append (rewrites entire file)
</limitations>

<cross_platform>
- Use forward slashes (/) for compatibility
</cross_platform>

<errors>
- `file_path is required` → No path provided → Provide an absolute file path.
- `content is required` → No content provided → Include the content to write to the file.
- `Path is a directory, not a file` → Path points to a directory → Provide a file path, not a directory.
- `File has been modified since it was last read` → File was changed externally after it was last read → Re-read the file with `view` to get current content, resolve conflicts, then retry the write. Stop if the external changes are incompatible with your intent.
- `File already contains the exact content` → No changes needed → The file already has the content you want. No action required.
</errors>

<tips>
- Use View tool first to examine existing files before modifying
- Use LS tool to verify location when creating new files
- Combine with Glob/Grep to find and modify multiple files
- Include descriptive comments when changing existing code
</tips>
