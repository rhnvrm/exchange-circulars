# Search and the circular register

Run `just serve` or `go run ./cmd/server`. The Go binary embeds Bleve. It needs a writable search directory and the Markdown archive. The search index covers the text available in that archive. PDFs and ZIP files are never downloaded during a query.

## Storage and refresh

The default directory is `./app-data/search`. Set `SEARCH_INDEX_DIR` to change it. In Docker, mount a writable volume at `/data/search` for reuse across deployments. Use a separate directory per process and keep it outside the Git checkout used by the sync job.

On startup the server reads the Markdown files and hashes the fields used in search. A matching index with the expected document count can be reopened. Otherwise the server builds a new generation in batches. Allow space for two generations during refresh. A damaged generation is renamed with an `.invalid-` suffix for inspection.

After Git sync, readers continue to use the current generation until the replacement passes validation. The server swaps both indexes together and closes the previous search index after outstanding searches finish. A failed refresh leaves the current generation serving requests and retries at the next successful sync. To force a clean rebuild, point a stopped instance at a fresh directory.

## Spelling corrections

When a single unquoted word of 5 to 32 English letters has no text matches, the search tries one correction from title words and stock symbols. It accepts a single insertion, deletion, substitution or adjacent letter swap only when exactly one candidate exists. The register shows the correction and a link to search the original spelling. The API returns the corrected word in `correction` when used. Set `exact=1` to disable both spelling and prefix expansion.

## Register shortcuts

Press `/` to focus search. Type `topic:`, `impact:`, `source:` or `category:` to browse suggestions with matching counts. Arrow keys move through suggestions, Enter accepts a value and Escape cancels. Changes in the Filters panel appear in the search bar. Edit or delete a filter there to update the panel.

For example, `margin source:nse source:bse impact:high from:2025-01-01` searches both exchanges. Use `to:2025-12-31` for an end date, `stock:RELIANCE` for a symbol, `exact:true` for phrase matching and `body:false` to exclude notice bodies. Quote literal text such as `"topic:asm"` to search for it.

The browser converts these shortcuts into URL parameters, including `tag` for `topic:`, `exact=1` for `exact:true` and `body=0` for `body:false`. Use the parameters directly for API calls and feeds.

## Queries

The register at `/`, the legacy `/search` route, `/api/search` and `/feed.xml` accept the same filters. Source, tag and stock paths supply their own corresponding filter. The API returns JSON and defaults to 20 items per page. The register defaults to 50. Feeds return the first 50 matches.

| Parameter | Meaning |
| --- | --- |
| q | All words must match. A final unquoted word of at least four letters also matches the start of a title word or stock symbol, so `atom` finds Atomberg. Use double quotes for an ordered phrase. Limit 256 bytes and 20 terms. |
| exact=1 | Treat the query as a phrase. Case and punctuation are normalized. |
| body=0 | Exclude Markdown body and key points. |
| source | Repeat for multiple venues, or separate them with commas. |
| tag, stock | Exact tag slug and stock symbol. Repeat tag to require every selected tag. |
| category, impact | Exact classification values. |
| from, to | Inclusive dates in YYYY-MM-DD format. |
| year | Supplies missing date bounds for a calendar year. |
| sort | newest, oldest, relevant, title, category, source or impact. Prefix a column name with a minus sign to reverse its order. |
| page, per_page | One-based page number and page size from 1 to 100. |

Examples include `/?q=T%2B1&source=nse`, `/api/search?q=F%26O&year=2026` and `/feed.xml?tag=buyback`. Encode literal plus and ampersand characters in URLs.

Relevance gives extra weight to IDs, symbols, titles and contiguous phrases. The default order is newest first, with circular ID as a tie-breaker. Each facet count applies all other filters. The list of suggested topics in `config/topics.txt` is shared by the processing prompt and the register. Use `/tags/?topics=1` for curated tags. Typing two or more characters after `topic:` also suggests other tags. Clicking a tag on an expanded row adds it to the current search. Click a selected tag to remove it.

Click a source in a row to limit the current search to that source. When a row filter changes the page containing the notice, the register follows the notice and keeps its preview open.

Use Subscribe beside the result count to copy the feed URL, or build a feed from topics, stock, keywords, impact and sources at `/feeds/`. The register’s RSS link keeps the filters and follows the 50 newest matches regardless of table pagination and sort order. For example, `/feed.xml?tag=mutual-fund&tag=bandhan` requires both tags.

## Deployment

The previous external search service and its credentials are no longer used by the binary. Verify the health endpoint, a known phrase, source filters and a filtered RSS feed after rollout. Keep the previous image and its service available for rollback until those checks pass.
