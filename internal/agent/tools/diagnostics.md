Get LSP errors, warnings, and hints for a file or the whole project.

<usage>
- Provide file path to get diagnostics for that file
- Leave path empty to get diagnostics for entire project
- Results displayed in structured format with severity levels
</usage>

<features>
- Displays errors, warnings, and hints
- Groups diagnostics by severity
- Provides detailed information about each diagnostic
</features>

<limitations>
- Results limited to diagnostics provided by LSP clients
- May not cover all possible code issues
- Does not provide suggestions for fixing issues
</limitations>

<errors>
- `no diagnostics available` → LSP is not running or no issues detected → Ensure the relevant LSP is configured in `crush.json`. Use `lsp_restart` to restart the LSP if needed.
- `LSP not configured` → No LSP is defined for the current project → Add LSP configuration to `crush.json` under the `lsp` key.
</errors>

<tips>
- Use with other tools for comprehensive code review
- Combine with LSP client for real-time diagnostics
</tips>
