Create, edit, toggle, and list agent instruction files (.crushrules, .cursorrules, FLOYD.md). These files contain persistent instructions that shape agent behavior across sessions.

**Parameters:**
- `action` (required): One of: `create`, `edit`, `toggle`, `list`.
- `name` (optional): Rule file name without path. Defaults to `.crushrules`. Supported: `.crushrules`, `.cursorrules`, `FLOYD.md`.
- `content` (required for create/edit): The rule content to write.
- `enabled` (optional for toggle): Enable or disable the rule file. Defaults to toggling current state.

**Actions:**
- `create`: Creates a new rule file in the project root with the specified content.
- `edit`: Appends content to an existing rule file, or creates it if missing.
- `toggle`: Renames the file to add/remove `.disabled` suffix, effectively toggling it.
- `list`: Lists all recognized rule files with their enabled/disabled status.

**When to use:**
- When the agent needs to establish persistent project conventions
- Creating project-specific rules after discovering patterns
- Toggling rules on/off for specific workflows
- Documenting discovered project standards
