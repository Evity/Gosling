#!/usr/bin/env bash
set +e
set -u

base='http://127.0.0.1:19081'
evidence='/home/evity/Repos/Gosling/docs/architecture/reviews/2026-09-30/qa-evidence'

run() {
  local id="$1"
  local invocation="$2"
  shift 2
  local log="$evidence/${id}.log"
  printf 'SURFACE: HTTP REST API\nCOMMAND: %s\n\n' "$invocation" > "$log"
  "$@" >> "$log" 2>&1
  local rc=$?
  printf '\nEXIT_CODE=%s\n' "$rc" >> "$log"
}

run '24-s05-health' "curl -i --noproxy '*' -sS $base/health" \
  curl -i --noproxy '*' -sS "$base/health"
run '25-s05-root' "curl -i --noproxy '*' -sS $base/" \
  curl -i --noproxy '*' -sS "$base/"
run '26-s05-api-info' "curl -i --noproxy '*' -sS $base/api/v1/" \
  curl -i --noproxy '*' -sS "$base/api/v1/"
run '27-s17-empty-search' "curl -i --noproxy '*' -sS '$base/api/v1/games?page=1&page_size=20'" \
  curl -i --noproxy '*' -sS "$base/api/v1/games?page=1&page_size=20"

run '28-s06-create' "curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{\"id\":\"qa-1\",\"name\":\"QA Alpha\",\"genres\":[\"Action\",\"RPG\"]}' $base/api/v1/games" \
  curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{"id":"qa-1","name":"QA Alpha","genres":["Action","RPG"]}' "$base/api/v1/games"
run '29-s07-duplicate-create' "curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{\"id\":\"qa-1\",\"name\":\"QA Alpha duplicate\"}' $base/api/v1/games" \
  curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{"id":"qa-1","name":"QA Alpha duplicate"}' "$base/api/v1/games"
run '30-s08-get-existing' "curl -i --noproxy '*' -sS $base/api/v1/games/qa-1" \
  curl -i --noproxy '*' -sS "$base/api/v1/games/qa-1"
run '31-s10-malformed-create' "curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{\"id\":\"qa-bad\"}' $base/api/v1/games" \
  curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{"id":"qa-bad"}' "$base/api/v1/games"
run '32-s10-invalid-json' "curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{bad-json' $base/api/v1/games" \
  curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{bad-json' "$base/api/v1/games"
run '33-s11-update' "curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{\"description\":\"updated\",\"developer\":\"QA Dev\"}' $base/api/v1/games/qa-1" \
  curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"description":"updated","developer":"QA Dev"}' "$base/api/v1/games/qa-1"
run '34-s12-malformed-update' "curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{bad-json' $base/api/v1/games/qa-1" \
  curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{bad-json' "$base/api/v1/games/qa-1"
run '35-s13-price-initial' "curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{\"price\":59.99,\"currency\":\"USD\"}' $base/api/v1/games/qa-1/price" \
  curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"price":59.99,"currency":"USD"}' "$base/api/v1/games/qa-1/price"
run '36-s13-price-sale' "curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{\"price\":29.99,\"currency\":\"USD\"}' $base/api/v1/games/qa-1/price" \
  curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"price":29.99,"currency":"USD"}' "$base/api/v1/games/qa-1/price"
run '37-s14-negative-price' "curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{\"price\":-1,\"currency\":\"USD\"}' $base/api/v1/games/qa-1/price" \
  curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"price":-1,"currency":"USD"}' "$base/api/v1/games/qa-1/price"
run '38-s17-filter-search' "curl -i --noproxy '*' -sS '$base/api/v1/games?query=QA&genres=Action&min_price=20&max_price=40&on_sale=true&page=1&page_size=20'" \
  curl -i --noproxy '*' -sS "$base/api/v1/games?query=QA&genres=Action&min_price=20&max_price=40&on_sale=true&page=1&page_size=20"
run '39-s18-on-sale' "curl -i --noproxy '*' -sS '$base/api/v1/games/on-sale?page=1&page_size=20'" \
  curl -i --noproxy '*' -sS "$base/api/v1/games/on-sale?page=1&page_size=20"
run '40-s19-top-rated' "curl -i --noproxy '*' -sS '$base/api/v1/games/top-rated?limit=10'" \
  curl -i --noproxy '*' -sS "$base/api/v1/games/top-rated?limit=10"
run '41-s20-sync-noop' "curl -i --noproxy '*' -sS -X POST $base/api/v1/games/qa-1/sync" \
  curl -i --noproxy '*' -sS -X POST "$base/api/v1/games/qa-1/sync"
run '42-s21-malformed-pagination' "curl -i --noproxy '*' -sS '$base/api/v1/games?page=abc&page_size=-1'" \
  curl -i --noproxy '*' -sS "$base/api/v1/games?page=abc&page_size=-1"
run '43-s15-delete' "curl -i --noproxy '*' -sS -X DELETE $base/api/v1/games/qa-1" \
  curl -i --noproxy '*' -sS -X DELETE "$base/api/v1/games/qa-1"
run '44-s16-get-deleted' "curl -i --noproxy '*' -sS $base/api/v1/games/qa-1" \
  curl -i --noproxy '*' -sS "$base/api/v1/games/qa-1"
run '45-s09-delete-missing' "curl -i --noproxy '*' -sS -X DELETE $base/api/v1/games/qa-1" \
  curl -i --noproxy '*' -sS -X DELETE "$base/api/v1/games/qa-1"
