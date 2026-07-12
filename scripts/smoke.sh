#!/usr/bin/env bash

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
RESPONSE_FILE="$(mktemp)"
trap 'rm -f "$RESPONSE_FILE"' EXIT

request() {
  local expected_status="$1"
  local method="$2"
  local path="$3"
  local body="${4:-}"
  local token="${5:-}"
  local args=(-sS -o "$RESPONSE_FILE" -w '%{http_code}' -X "$method" "$BASE_URL$path")

  if [[ -n "$body" ]]; then
    args+=(-H 'Content-Type: application/json' --data "$body")
  fi
  if [[ -n "$token" ]]; then
    args+=(-H "Authorization: Bearer ${token}")
  fi

  local actual_status
  actual_status="$(curl "${args[@]}")"
  if [[ "$actual_status" != "$expected_status" ]]; then
    echo "FAIL $method $path: expected $expected_status, got $actual_status" >&2
    cat "$RESPONSE_FILE" >&2
    exit 1
  fi
  jq -e '.success != null and .status != null and .data != null' "$RESPONSE_FILE" >/dev/null
  echo "OK   $method $path ($actual_status)"
}

suffix="$(date +%s)-$$"
first_name="Smoke${suffix}"
last_name="Guest${suffix}"
batch_first="Batch${suffix}"
batch_last="One${suffix}"
batch_second_first="BatchTwo${suffix}"
batch_second_last="Two${suffix}"

request 200 GET /health
request 200 GET /menu
request 200 GET /wedding
request 200 GET /schedule

request 200 POST /auth/login '{"first_name":"Полина","last_name":"Наумова"}'
admin_token="$(jq -r '.data.success.access_token' "$RESPONSE_FILE")"
[[ -n "$admin_token" && "$admin_token" != "null" ]]

request 200 PATCH /wedding '{"wedding_at":"2030-08-15T14:00:00+03:00","venue_name":"Smoke venue","venue_address":"Smoke address","latitude":55.751244,"longitude":37.618423,"map_url":"https://maps.example.com/wedding"}' "$admin_token"
jq -e '.data.wedding.venue_name == "Smoke venue" and .data.wedding.venue_address == "Smoke address" and .data.wedding.latitude == 55.751244 and .data.wedding.longitude == 37.618423' "$RESPONSE_FILE" >/dev/null

request 200 GET /wedding
jq -e '.data.wedding.wedding_at != null and .data.wedding.map_url == "https://maps.example.com/wedding"' "$RESPONSE_FILE" >/dev/null

request 201 POST /schedule "{\"title\":\"Smoke ceremony $suffix\",\"description\":\"test\",\"start_time\":\"15:30\",\"position\":99}" "$admin_token"
schedule_item_id="$(jq -r '.data.schedule_item.id' "$RESPONSE_FILE")"
[[ -n "$schedule_item_id" && "$schedule_item_id" != "null" ]]

request 200 PATCH "/schedule/$schedule_item_id" '{"title":"Updated smoke ceremony","start_time":"16:00","position":100}' "$admin_token"
jq -e '.data.schedule_item.title == "Updated smoke ceremony" and .data.schedule_item.start_time == "16:00" and .data.schedule_item.position == 100' "$RESPONSE_FILE" >/dev/null

request 200 GET /schedule
jq -e --arg id "$schedule_item_id" '.data.schedule | any(.id == $id)' "$RESPONSE_FILE" >/dev/null

request 200 DELETE "/schedule/$schedule_item_id" '' "$admin_token"

request 201 POST /guests "{\"first_name\":\"$first_name\",\"last_name\":\"$last_name\"}" "$admin_token"
guest_id="$(jq -r '.data.guest.id' "$RESPONSE_FILE")"
[[ -n "$guest_id" && "$guest_id" != "null" ]]

request 409 POST /guests "{\"first_name\":\"$first_name\",\"last_name\":\"$last_name\"}" "$admin_token"

batch_body="{\"guests\":[
  {\"first_name\":\"$first_name\",\"last_name\":\"$last_name\"},
  {\"first_name\":\"$batch_first\",\"last_name\":\"$batch_last\"},
  {\"first_name\":\"$batch_second_first\",\"last_name\":\"$batch_second_last\"},
  {\"first_name\":\"$batch_first\",\"last_name\":\"$batch_last\"}
]}"
request 200 POST /guests/batch "$batch_body" "$admin_token"
jq -e '.data.success.created_count == 2 and .data.success.skipped_count == 2' "$RESPONSE_FILE" >/dev/null

request 200 POST /auth/login "{\"first_name\":\"$first_name\",\"last_name\":\"$last_name\"}"
guest_token="$(jq -r '.data.success.access_token' "$RESPONSE_FILE")"
[[ -n "$guest_token" && "$guest_token" != "null" ]]
jq -e '.data.success.guest.last_login_at != null and .data.success.guest.rsvp_status == null' "$RESPONSE_FILE" >/dev/null

request 200 PATCH /guests/me/rsvp '{"status":"attending","allergies":"nuts"}' "$guest_token"
jq -e '.data.guest.rsvp_status == "attending" and .data.guest.allergies == "nuts"' "$RESPONSE_FILE" >/dev/null

request 200 GET '/guests?rsvp_status=attending&limit=500' '' "$admin_token"
jq -e --arg id "$guest_id" '.data.guests | any(.id == $id)' "$RESPONSE_FILE" >/dev/null

request 200 GET /guests/stats '' "$admin_token"
jq -e '.data.stats.total >= 4 and .data.stats.attending >= 1 and .data.stats.unanswered >= 1' "$RESPONSE_FILE" >/dev/null

request 201 POST /menu "{\"name\":\"Smoke dish $suffix\",\"description\":\"test\",\"position\":99}" "$admin_token"
menu_item_id="$(jq -r '.data.menu_item.id' "$RESPONSE_FILE")"
[[ -n "$menu_item_id" && "$menu_item_id" != "null" ]]

request 200 PATCH "/menu/$menu_item_id" '{"name":"Updated smoke dish","position":100}' "$admin_token"
jq -e '.data.menu_item.name == "Updated smoke dish" and .data.menu_item.position == 100' "$RESPONSE_FILE" >/dev/null

request 200 GET /menu
jq -e --arg id "$menu_item_id" '.data.menu | any(.id == $id)' "$RESPONSE_FILE" >/dev/null

request 200 DELETE "/menu/$menu_item_id" '' "$admin_token"

echo "Smoke tests passed"
