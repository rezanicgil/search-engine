package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"search-engine/backend/internal/migration"
	"search-engine/backend/internal/model"

	_ "github.com/go-sql-driver/mysql"
)

const speedRows = 200_000

// TestSearchSpeed prints how long Search takes on 200,000 generated titles.
// SEARCH_SPEED_DSN must name an empty, disposable database.
func TestSearchSpeed(t *testing.T) {
	dsn := os.Getenv("SEARCH_SPEED_DSN")
	if dsn == "" {
		t.Skip("SEARCH_SPEED_DSN is not set")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migration.NewMigrator(db, "../../migrations").Run(); err != nil {
		t.Fatal(err)
	}
	fill(t, db)

	video := model.ContentType("video")
	searches := []struct {
		name    string
		request model.SearchRequest
	}{
		{"All, best score first", model.SearchRequest{SortBy: "score", SortOrder: "desc"}},
		{"Videos, best score first", model.SearchRequest{Type: &video, SortBy: "score", SortOrder: "desc"}},
		{"All, newest first", model.SearchRequest{SortBy: "published_at", SortOrder: "desc"}},
		{"All, oldest first", model.SearchRequest{SortBy: "published_at", SortOrder: "asc"}},
		{"All, by title", model.SearchRequest{SortBy: "title", SortOrder: "asc"}},
		{"A word in 40,000 titles", model.SearchRequest{Query: "guide", SortBy: "score", SortOrder: "desc"}},
		{"A word in 100 titles", model.SearchRequest{Query: "topic0042", SortBy: "score", SortOrder: "desc"}},
		{"A word with a sign (C++)", model.SearchRequest{Query: "C++", SortBy: "score", SortOrder: "desc"}},
	}

	repo := NewContentRepository(db, 3)
	ctx := context.Background()
	fmt.Println("| Search | Results | Median | 95th percentile |\n| --- | --- | --- | --- |")
	for _, search := range searches {
		search.request.Page, search.request.PerPage = 1, 10
		var times []time.Duration
		var total int
		for run := 0; run < 45; run++ {
			started := time.Now()
			results, count, err := repo.Search(ctx, &search.request)
			if err != nil || len(results) != 10 {
				t.Fatalf("%s: %d results, %v", search.name, len(results), err)
			}
			total = count
			// The first runs only fill MySQL's memory.
			if run >= 5 {
				times = append(times, time.Since(started))
			}
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		ms := func(d time.Duration) string { return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000) }
		fmt.Printf("| %s | %d | %s | %s |\n", search.name, total, ms(times[len(times)/2]), ms(times[len(times)*95/100]))
	}
}

// fill writes the same titles, scores and dates on every run.
func fill(t *testing.T, db *sql.DB) {
	t.Helper()
	var rows int
	if err := db.QueryRow("SELECT COUNT(*) FROM contents").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows == speedRows {
		return
	}
	if rows != 0 {
		t.Fatalf("the database holds %d rows that are not from this test", rows)
	}
	digit := "(SELECT 0 d UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9)"
	for _, statement := range []string{
		"INSERT INTO providers (name, url, format) VALUES ('speed', 'https://example.invalid', 'json')",
		`INSERT INTO contents (provider_id, external_id, title, type, published_at, score)
		 SELECT p.id, n, CONCAT(ELT(1 + CRC32(CONCAT('a', n)) % 5, 'Practical', 'Short', 'Complete', 'Modern', 'Simple'),
		   ' topic', LPAD(n % 2000, 4, '0'), ' ', ELT(1 + n DIV 2000 % 5, 'guide', 'course', 'review', 'story', 'interview'),
		   IF(n % 1000 = 7, ' with C++', ''), ' ', n),
		   IF(CRC32(CONCAT('t', n)) % 2, 'video', 'article'),
		   '2024-01-01' + INTERVAL CRC32(CONCAT('p', n)) % 60000000 SECOND, CRC32(CONCAT('s', n)) % 1000000 / 10000
		 FROM providers p JOIN (SELECT a.d + 10*b.d + 100*c.d + 1000*e.d + 10000*f.d + 100000*g.d n
		   FROM ` + strings.Join([]string{digit + " a", digit + " b", digit + " c", digit + " e", digit + " f", "(SELECT 0 d UNION ALL SELECT 1) g"}, " JOIN ") + `) numbers
		 WHERE p.name = 'speed'`,
		"ANALYZE TABLE contents",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
}
