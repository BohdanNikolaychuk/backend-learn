#!/usr/bin/env bash
# Smoke test for the auth endpoints.
# Run the app first:  make env-up && make env-port-forward && make project-start
# Then:               bash scripts/smoke_auth.sh
set -u

BASE="${BASE:-http://localhost:8080/api/v1}"
EMAIL="smoke-$(date +%s)@example.com"
PASS="supersecret123"
NOW="$(date +%s)"

green() { printf '\033[32mPASS\033[0m  %s (%s)\n' "$1" "$2"; }
red()   { printf '\033[31mFAIL\033[0m  %s (want %s, got %s)\n' "$1" "$2" "$3"; }
check() { if [ "$2" = "$3" ]; then green "$1" "$3"; else red "$1" "$2" "$3"; fi; }

post() { # path, body -> prints http status code
  curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE$1" \
    -H "Content-Type: application/json" --data-binary "$2"
}

# Bodies built as variables: single-quoted literal JSON + "$var" expansions.
# (Avoids the nested-double-quote mangling that made the server see a JSON string.)
reg='{"email":"'"$EMAIL"'","password":"'"$PASS"'","full_name":"Smoke Test"}'
bad_email='{"email":"nope","password":"'"$PASS"'","full_name":"Smoke Test"}'
short_pass='{"email":"short-'"$NOW"'@x.com","password":"123","full_name":"Smoke Test"}'
login_ok='{"email":"'"$EMAIL"'","password":"'"$PASS"'"}'
login_wrong='{"email":"'"$EMAIL"'","password":"wrongpass123"}'
login_ghost='{"email":"ghost-'"$NOW"'@x.com","password":"'"$PASS"'"}'

printf 'base: %s\nemail: %s\n\n' "$BASE" "$EMAIL"

check "register valid"        201 "$(post /auth/register "$reg")"
check "register duplicate"    409 "$(post /auth/register "$reg")"
check "register bad email"    400 "$(post /auth/register "$bad_email")"
check "register short pass"   400 "$(post /auth/register "$short_pass")"
check "login valid"           200 "$(post /auth/login "$login_ok")"
check "login wrong password"  401 "$(post /auth/login "$login_wrong")"
check "login unknown email"   401 "$(post /auth/login "$login_ghost")"

# Oversized body (>1 MiB valid JSON) -> MaxBytes -> 400. Piped via stdin.
big_code=$({ printf '{"email":"big-'"$NOW"'@x.com","password":"'; head -c 2000000 /dev/zero | tr '\0' 'x'; printf '","full_name":"t"}'; } \
  | curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/auth/register" \
      -H "Content-Type: application/json" --data-binary @-)
check "oversized body (MaxBytes)" 400 "$big_code"

printf '\nlogin response (tokens):\n'
curl -s -X POST "$BASE/auth/login" -H "Content-Type: application/json" --data-binary "$login_ok"
printf '\n'
