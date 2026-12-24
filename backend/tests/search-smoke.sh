#!/usr/bin/env bash
set -euo pipefail
# Use only the disposable database created by the integration workflow.
[[ "${DB_NAME}" == search_test ]]
MYSQL_PWD="$DB_PASSWORD" mysql -h "$DB_HOST" -u "$DB_USER" "$DB_NAME" <<'SQL'
INSERT INTO providers (name,url,format) VALUES ('search-fixture','https://example.invalid','json');
SET @provider = LAST_INSERT_ID();
INSERT INTO contents (provider_id, external_id, title, type, published_at, score) VALUES
(@provider,'1','Orchard Guide','article',NOW(),10),
(@provider,'2','Orchard Tour','video',NOW(),30),
(@provider,'3','Go Recipes','article',NOW(),20),
(@provider,'4','C++ Basics','article',NOW(),9),
(@provider,'5','CSS Basics','article',NOW(),8),
(@provider,'6','How to Bake 100% Rye Bread','video',NOW(),7);
SQL

search() { curl -fsS "http://localhost:8080/api/v1/search?$1"; }
search 'query=Orchard&per_page=1&page=1' | jq -e '.data | .total == 2 and .total_pages == 2 and [.results[].title] == ["Orchard Tour"]'
search 'query=Orchard&per_page=1&page=2' | jq -e '.data | .total == 2 and [.results[].title] == ["Orchard Guide"]'
search 'query=Orchard&type=article' | jq -e '.data | .total == 1 and [.results[].title] == ["Orchard Guide"]'
search 'query=Go' | jq -e '.data | .total == 1 and [.results[].title] == ["Go Recipes"]'

# titles <text typed by the visitor> <expected titles, highest score first>
failed=0
titles() {
  local answer
  answer=$(curl -sS -G http://localhost:8080/api/v1/search --data-urlencode "query=$1" | jq -c 'if .data then [.data.results[].title] else .error.code end')
  if [[ "$answer" == "$2" ]]; then echo "ok    $1"; else echo "FAIL  $1: got $answer, want $2"; failed=1; fi
}

# MySQL reads + - * " ( ) < > ~ @ as search operators. Visitors type them as text.
titles 'C++' '["C++ Basics"]'
titles 'c++ basics' '["C++ Basics"]'
titles '"orchard guide"' '["Orchard Guide"]'
titles '(orchard' '["Orchard Tour","Orchard Guide"]'
titles 'orchard*' '["Orchard Tour","Orchard Guide"]'
titles 'bread @home' '[]'
titles '-orchard' '[]'
titles '***' '[]'

# % and _ are LIKE wildcards.
titles '%' '["How to Bake 100% Rye Bread"]'
titles '_' '[]'
titles '100%' '["How to Bake 100% Rye Bread"]'

# A title must contain every word, also the ones the full-text index leaves out.
titles 'orchard recipes' '[]'
titles 'go recipes' '["Go Recipes"]'
titles 'how to bake' '["How to Bake 100% Rye Bread"]'
titles 'orch gui' '["Orchard Guide"]'

# A title holds 500 characters, so a longer query is refused before it reaches MySQL.
status=$(curl -s -o /dev/null -w '%{http_code}' -G http://localhost:8080/api/v1/search --data-urlencode "query=$(printf 'a%.0s' {1..501})")
[[ "$status" == 400 ]] || { echo "FAIL  501 characters: got $status, want 400"; failed=1; }
# A client that has used up its limit still gets an answer from /health.
status_of() { curl -s -o /dev/null -w '%{http_code}' "http://localhost:8080$1"; }
for _ in {1..70}; do
  status=$(status_of /api/v1/providers)
  [[ "$status" == 429 ]] && break
done
[[ "$status" == 429 ]] || { echo "FAIL  70 requests: got $status, want 429"; failed=1; }
status=$(status_of /health)
[[ "$status" == 200 ]] || { echo "FAIL  /health after the limit: got $status, want 200"; failed=1; }
exit "$failed"
