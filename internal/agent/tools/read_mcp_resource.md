Read a resource by URI from an MCP server; returns text content.

<when_to_use>
Use this tool to fetch a specific resource URI exposed by an MCP server.
</when_to_use>

<usage>
- Provide MCP server name and resource URI
- Returns resource text content
</usage>

<parameters>
- mcp_name: The MCP server name
- uri: The resource URI to read
</parameters>

<errors>
- `MCP server not found` → Server name doesn't match a configured MCP → Check server names with `crush_info`. Verify the MCP server name in `crush.json`.
- `resource not found` → URI doesn't exist on the MCP server → Use `list_mcp_resources` to discover available URIs for this server.
- `MCP server not connected` → Server is in error state or disconnected → Check `crush_info` for MCP status.
</errors>

<notes>
- Returns text content by concatenating resource parts
- Binary resources are returned as UTF-8 text when possible
</notes>
