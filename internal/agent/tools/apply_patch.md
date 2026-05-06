Apply a unified diff patch to files in the working directory. Supports dry-run mode for preview.

Given a standard unified diff (a/b format), writes it to a temp file and invokes `patch -p1`. For a safer alternative that validates changes, use verify_edit instead.

**Parameters:**
- `patch` (required): The unified diff content to apply. Must be standard `--- a/file` / `+++ b/file` format.
- `dry_run` (optional): Preview changes without applying them. Reports what would change.

**When to use:**
- Applying diffs from external tools or code review comments
- Bulk file changes expressed as patches
- Integrating changes from `git diff` output

**Avoid:**
- For single-file edits, prefer `edit` or `multiedit` — they have better error recovery
- For binary files — patch only handles text
