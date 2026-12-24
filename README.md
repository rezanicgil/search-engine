# Search engine

Collects content from a JSON feed and an XML feed, ranks it and makes it searchable from one screen. The API is written in Go, the client in React.

[How I built it](https://www.rezan.dev/project/search-engine) · [API tests](https://github.com/rezanicgil/search-engine/actions/workflows/search.yml) · [Client tests](https://github.com/rezanicgil/search-engine/actions/workflows/client.yml)

## Architecture

Two feeds can describe content in different formats. The two sample feeds are public mock data. The sync command normalizes JSON and XML into the same MySQL schema, then calculates scores so the web client can search both feeds with one request.

```mermaid
flowchart LR
  JSON[JSON feed] --> Sync[Go sync command]
  XML[XML feed] --> Sync
  Sync --> DB[(MySQL)]
  UI[React UI] --> API[Gin search API]
  API --> DB
  API --> Cache[Search result cache]
```

### Decisions and trade-offs

- Each feed adapts its wire format to the same [Go interface](backend/internal/provider/base_provider.go). The [JSON](backend/internal/provider/json_provider.go) and [XML](backend/internal/provider/xml_provider.go) implementations parse their own responses. The [sync manager](backend/internal/provider/manager.go) calls the same fetch method for both and owns persistence. A third feed can plug into the manager once its fields map to the shared content model. A change to that model still needs review across providers.
- A title must contain every word of the query. Plain words use MySQL's full-text index, which keeps ingestion and search in one database. MySQL reads signs such as `+` and `"` as search operators, so a word like `C++` uses a [substring query](backend/internal/repository/title_query.go) instead. So do short words and common English words, which the index leaves out. Substring queries can scan more rows.
- The sync command calculates ranking from views or reading time, likes or reactions, content type and freshness. Reads can sort by a stored score, but freshness reflects the last recalculation.
- Search results have a TTL. Repeated queries can reuse results, but a cached result can lag behind the latest sync.

### Speed

The list sorts by a column and then by `id`. The first score index could not return that order, because InnoDB ends each index with an ascending `id` and the index ran in the other direction. MySQL read and sorted all rows to show ten. A [new index and one direction for both columns](backend/migrations/003_sort_with_indexes.sql) fixed it:

| 200,000 generated titles | Before | After |
| --- | --- | --- |
| All, best score first | 125 ms | 15 ms |
| Videos, best score first | 110 ms | 11 ms |
| All, oldest first | 123 ms | 15 ms |
| All, by title | 161 ms | 15 ms |
| A word in 40,000 titles | 118 ms | 108 ms |
| A word in 100 titles | 1 ms | 1 ms |

These are medians of 40 searches without the cache. The [Search speed](.github/workflows/search-speed.yml) workflow builds both versions, measures them on the same GitHub machine and fails if a list needs a sort again. [This run](https://github.com/rezanicgil/search-engine/actions/runs/51588347788) produced the table. [A second run](https://github.com/rezanicgil/search-engine/actions/runs/51588824831) on a slower machine gave 162 ms and 21 ms for the first row, and no difference for the two word searches. Almost all of the remaining time goes into counting the results for the page numbers. A common word is still slow, because MySQL sorts all its matches by score.

### Reliability and limits

The sync identifies content by provider and external ID. A later sequential sync can update an existing record. The current upsert reads before it writes, so schedule a single sync worker when using the same feeds. Content and tags are written separately. Inspect sync errors before treating a run as complete.

The unit tests cover the search conditions, the ranking formula, the request limit and parsing migration statements. The [integration workflow](.github/workflows/search.yml) starts the API against a disposable MySQL 8 database, applies the application migrations, and checks full-text search, short words, special characters, filtering, ranking and pagination over HTTP. It does not establish provider availability, behavior under many users at once or safe concurrent ingestion. The Compose environment is intended for local development.

## Run it

You need Docker.

```bash
docker compose up -d
docker compose exec backend go run ./cmd/sync   # read both feeds and score the content
docker compose exec backend go run ./cmd/seed   # optional: 50 more items to page through
```

- Client: http://localhost:3000
- API documentation: http://localhost:8080/swagger/index.html
- Health check: http://localhost:8080/health

The API runs its migrations when it starts. Both containers reload when a file changes.

To run the API outside Docker, copy `backend/.env.example` to `backend/.env`, then use `make run` in `backend`. Redis is optional. Without it, the cache and the rate limiter use memory. The client starts with `npm install` and `npm run dev` in `frontend`.

## API

| Request | Answer |
| --- | --- |
| `GET /api/v1/search` | Results for `query`, `type`, `provider_id`, `start_date`, `end_date`, `page`, `per_page`, `sort_by` and `sort_order` |
| `GET /api/v1/content/:id` | One item |
| `GET /api/v1/providers` | The feeds |
| `GET /api/v1/stats` | Totals |

## Tests

`npm test` in `frontend` runs the whole client in a simulated browser and replaces only the network. It checks that clearing the box shows everything again and that a slow answer to an earlier search does not replace a newer one. `make test` in `backend` runs the unit tests. The integration workflow runs [search-smoke.sh](backend/tests/search-smoke.sh) against a real MySQL.

## License

[Apache 2.0](LICENSE)
