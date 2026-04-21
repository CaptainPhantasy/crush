Download a URL directly to a local file (binary-safe, streaming, max 100MB); overwrites without warning. For reading content into context use fetch.

<usage>
- Provide URL to download from
- Specify local file path where content should be saved
- Optional timeout for request
</usage>

<features>
- Downloads any file type (binary or text)
- Auto-creates parent directories if missing
- Handles large files efficiently with streaming
- Sets reasonable timeouts to prevent hanging
- Validates input parameters before requests
</features>

<limitations>
- Max file size: 100MB
- Only supports HTTP and HTTPS protocols
- Cannot handle authentication or cookies
- Some websites may block automated requests
- Will overwrite existing files without warning
</limitations>

<errors>
- `URL is required` → No URL provided → Provide a valid HTTP or HTTPS URL to download from.
- `file_path is required` → No local path provided → Specify where to save the downloaded file.
- `file too large` → Download exceeds 100MB limit → The file is too large for this tool. Report the limitation to the user.
- `connection timeout` → Download exceeded timeout → Increase the timeout parameter. Retry once. Stop if the timeout persists.
- `unsupported protocol` → URL does not use HTTP or HTTPS → Only HTTP and HTTPS URLs are supported.
</errors>

<tips>
- Use absolute paths or paths relative to working directory
- Set appropriate timeouts for large files or slow connections
</tips>
