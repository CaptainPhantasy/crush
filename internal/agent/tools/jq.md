Query and manipulate JSON files using jq expressions. The #1 structured data format agents encounter daily — package.json, tsconfig.json, API responses, lock files, configuration.

Requires `jq` to be installed on the system. Falls back to basic JSON path extraction if jq is unavailable.

**Parameters:**
- `input_file` (optional): Path to a JSON file to query. Relative paths resolved from working directory.
- `expression` (optional): jq filter expression. Defaults to `.` (identity — pretty-print entire file).
- `raw_json` (optional): Raw JSON string to query (alternative to input_file).
- `compact` (optional): Output compact JSON instead of pretty-printed (default: false).

**Examples:**
- Extract dependencies: `expression: ".dependencies | keys"`
- Get specific value: `expression: ".version"`
- Array filter: `expression: "[.[] | select(.type == \"function\")]"`

**When to use:**
- Reading or querying any JSON file
- Extracting specific fields from package.json, tsconfig, API responses
- Filtering or transforming JSON data
- Inspecting lock files or JSON configs
