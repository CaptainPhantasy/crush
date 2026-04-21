Search the web via DuckDuckGo; returns titles, URLs, and snippets. Follow up with web_fetch to get full page content.

<usage>
- Provide a search query to find information on the web
- Returns a list of search results with titles, URLs, and snippets
- Use this to find relevant web pages, then use web_fetch to get full content
</usage>

<parameters>
- query: The search query string (required)
- max_results: Maximum number of results to return (default: 10, max: 20)
</parameters>

<errors>
- `query is required` → No search query provided → Provide a search query string.
- `no results found` → Query returned no matches → Try different search terms. Use broader queries. Check spelling.
- `rate limited` → Too many search requests → Wait and retry. Reduce max_results parameter.
</errors>

<tips>
- Use specific, targeted search queries for better results
- After getting results, use web_fetch to get the full content of relevant pages
- Combine multiple searches to gather comprehensive information
</tips>
