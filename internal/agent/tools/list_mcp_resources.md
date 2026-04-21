List available resource URIs from an MCP server by name; use before read_mcp_resource.

<when_to_use>
Use this tool to discover which resources are available before reading them.
</when_to_use>

<usage>
- Provide MCP server name
- Returns resource titles and URIs
</usage>

<parameters>
- mcp_name: The MCP server name
</parameters>

<errors>
- `MCP server not found` → Server name doesn't match a configured MCP → Check server names with `crush_info`. Verify the MCP server name in `crush.json`.
- `MCP server not connected` → Server is in error state or disconnected → Check `crush_info` for MCP status. Try restarting the MCP server.
</errors>

<notes>
- Results include resource titles, URIs, and metadata when available
</notes>
