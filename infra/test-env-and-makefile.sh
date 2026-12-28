#!/usr/bin/env bash
set -euo pipefail

# Regression tests for infra/_env.sh, infra/*.sh env loading, and Makefile hygiene:
#   1. load_env_file safely parses FIRESTORE_DATABASE=(default), quoted values,
#      comments, `#` in values, duplicate keys, and never executes subshells.
#   2. load_env_file preserves caller environment overrides and exports values.
#   3. Makefile respects Make CLI > Shell env > infra/.env > Makefile defaults
#      (including PORT=9090 make ... and make ... PORT=9090 over PORT=8080),
#      handles FIRESTORE_DATABASE=(default) and `#` safely, and never executes subshells.
#   4. Makefile DART_DEFINES omits Web Firebase keys when FIREBASE_ANDROID_* are blank,
#      includes Android keys when set, and vendor-lustrous defaults to 0.8.0.
#   5. bash -n passes for all infra/*.sh scripts and none source ENV_FILE directly.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
ENV_HELPER="${SCRIPT_DIR}/_env.sh"

TMP_BASE="$(mktemp -d)"
trap 'rm -rf "${TMP_BASE}"' EXIT

PASS_COUNT=0

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

assert_eq() {
  local actual="$1"
  local expected="$2"
  local label="$3"
  if [[ "${actual}" != "${expected}" ]]; then
    fail "${label}: expected '${expected}', got '${actual}'"
  fi
}

assert_contains() {
  local haystack="$1"
  local needle="$2"
  local label="$3"
  if [[ "${haystack}" != *"${needle}"* ]]; then
    fail "${label}: expected output to contain '${needle}', got: ${haystack}"
  fi
}

assert_not_contains() {
  local haystack="$1"
  local needle="$2"
  local label="$3"
  if [[ "${haystack}" == *"${needle}"* ]]; then
    fail "${label}: expected output NOT to contain '${needle}', got: ${haystack}"
  fi
}

# Helper: create an isolated workspace with real Makefile + infra/_env.sh + custom infra/.env
make_isolated_workspace() {
  local ws="$1"
  mkdir -p "${ws}/infra"
  cp "${REPO_ROOT}/Makefile" "${ws}/Makefile"
  cp "${ENV_HELPER}" "${ws}/infra/_env.sh"
  chmod +x "${ws}/infra/_env.sh"
  cat > "${ws}/inspect.mk" <<'EOF'
include Makefile
print-vars:
	@printf 'PORT=%s\n' "$(PORT)"
	@printf 'GOOGLE_CLOUD_PROJECT=%s\n' "$(GOOGLE_CLOUD_PROJECT)"
	@printf 'FIRESTORE_DATABASE=%s\n' "$(FIRESTORE_DATABASE)"
	@printf 'HASH_VAL=%s\n' "$(HASH_VAL)"
	@printf 'INJECT_CMD=%s\n' '$(INJECT_CMD)'
	@printf 'FIREBASE_API_KEY=%s\n' "$(FIREBASE_API_KEY)"
	@printf 'FIREBASE_APP_ID=%s\n' "$(FIREBASE_APP_ID)"
	@printf 'FIREBASE_ANDROID_API_KEY=%s\n' "$(FIREBASE_ANDROID_API_KEY)"
	@printf 'FIREBASE_ANDROID_APP_ID=%s\n' "$(FIREBASE_ANDROID_APP_ID)"
	@printf 'DART_DEFINES=%s\n' "$(DART_DEFINES)"
print-child-env:
	@bash -c 'source ./infra/_env.sh && load_env_file ./infra/.env && printf "CHILD_PORT=%s\nCHILD_PROJECT=%s\nCHILD_DB=%s\n" "${PORT}" "${GOOGLE_CLOUD_PROJECT}" "${FIRESTORE_DATABASE}"'
EOF
}

extract_kv() {
  local blob="$1"
  local key="$2"
  printf '%s\n' "${blob}" | awk -v k="${key}=" 'index($0, k) == 1 { print substr($0, length(k) + 1); exit }'
}

# --- Test 1: load_env_file parsing & command-injection safety ---
run_test_load_env_parsing() {
  local env_file="${TMP_BASE}/parse.env"
  local pwn_file="${TMP_BASE}/pwned_by_load_env"

  {
    printf '# Full-line comment\n'
    printf '   # Indented comment\n'
    printf '\n'
    printf 'FIRESTORE_DATABASE=(default)\n'
    printf 'DOUBLE_QUOTED="  hello world # keep  "\n'
    printf "SINGLE_QUOTED='single (default) # keep'\n"
    printf 'UNQUOTED_HASH=foo#bar\n'
    printf 'DUP_KEY=first\n'
    printf 'DUP_KEY=second\n'
    printf 'export EXPORTED_KEY="from-export"\n'
    printf 'EMPTY_VAL=\n'
    printf 'EMPTY_QUOTED=""\n'
    printf 'COMMA_LIST=https://a.example.com,https://b.example.com\n'
    printf 'CRLF_KEY=crlf-val\r\n'
    printf 'SUBSHELL_INJECT=$(touch %s)\n' "${pwn_file}"
    printf 'BACKTICK_INJECT=`touch %s`\n' "${pwn_file}"
    printf 'INVALID KEY=should_be_ignored\n'
    printf 'NO_TRAILING_NEWLINE=tail-ok'
  } > "${env_file}"

  local out
  out="$(env -i PATH="${PATH}" bash -euo pipefail -c '
    source "$1"
    load_env_file "$2"
    printf "FIRESTORE_DATABASE=%s\n" "${FIRESTORE_DATABASE}"
    printf "DOUBLE_QUOTED=%s\n" "${DOUBLE_QUOTED}"
    printf "SINGLE_QUOTED=%s\n" "${SINGLE_QUOTED}"
    printf "UNQUOTED_HASH=%s\n" "${UNQUOTED_HASH}"
    printf "DUP_KEY=%s\n" "${DUP_KEY}"
    printf "EXPORTED_KEY=%s\n" "${EXPORTED_KEY}"
    printf "EMPTY_VAL=%s\n" "${EMPTY_VAL}"
    printf "EMPTY_QUOTED=%s\n" "${EMPTY_QUOTED}"
    printf "COMMA_LIST=%s\n" "${COMMA_LIST}"
    printf "CRLF_KEY=%s\n" "${CRLF_KEY}"
    printf "SUBSHELL_INJECT=%s\n" "${SUBSHELL_INJECT}"
    printf "BACKTICK_INJECT=%s\n" "${BACKTICK_INJECT}"
    printf "NO_TRAILING_NEWLINE=%s\n" "${NO_TRAILING_NEWLINE}"
    # Verify export to child process
    bash -c "printf \"CHILD_DB=%s\n\" \"\${FIRESTORE_DATABASE}\""
  ' _ "${ENV_HELPER}" "${env_file}")"

  [[ ! -e "${pwn_file}" ]] || fail "load_env_file executed shell substitution (${pwn_file} was created)"

  assert_eq "$(extract_kv "${out}" "FIRESTORE_DATABASE")" "(default)" "FIRESTORE_DATABASE"
  assert_eq "$(extract_kv "${out}" "DOUBLE_QUOTED")" "  hello world # keep  " "DOUBLE_QUOTED"
  assert_eq "$(extract_kv "${out}" "SINGLE_QUOTED")" "single (default) # keep" "SINGLE_QUOTED"
  assert_eq "$(extract_kv "${out}" "UNQUOTED_HASH")" "foo#bar" "UNQUOTED_HASH"
  assert_eq "$(extract_kv "${out}" "DUP_KEY")" "second" "DUP_KEY last wins"
  assert_eq "$(extract_kv "${out}" "EXPORTED_KEY")" "from-export" "EXPORTED_KEY"
  assert_eq "$(extract_kv "${out}" "EMPTY_VAL")" "" "EMPTY_VAL"
  assert_eq "$(extract_kv "${out}" "EMPTY_QUOTED")" "" "EMPTY_QUOTED"
  assert_eq "$(extract_kv "${out}" "COMMA_LIST")" "https://a.example.com,https://b.example.com" "COMMA_LIST"
  assert_eq "$(extract_kv "${out}" "CRLF_KEY")" "crlf-val" "CRLF_KEY"
  assert_eq "$(extract_kv "${out}" "SUBSHELL_INJECT")" "\$(touch ${pwn_file})" "SUBSHELL_INJECT literal"
  assert_eq "$(extract_kv "${out}" "BACKTICK_INJECT")" "\`touch ${pwn_file}\`" "BACKTICK_INJECT literal"
  assert_eq "$(extract_kv "${out}" "NO_TRAILING_NEWLINE")" "tail-ok" "NO_TRAILING_NEWLINE"
  assert_eq "$(extract_kv "${out}" "CHILD_DB")" "(default)" "exported to child process"

  PASS_COUNT=$((PASS_COUNT + 1))
  echo "PASS: load_env_file parses (default), quotes, comments, and prevents shell execution"
}

# --- Test 2: load_env_file preserves caller environment overrides ---
run_test_load_env_caller_overrides() {
  local env_file="${TMP_BASE}/override.env"
  cat > "${env_file}" <<'EOF'
PORT=8080
GOOGLE_CLOUD_PROJECT=from-dotenv
ALLOWED_ORIGINS=https://dotenv.example.com
FIRESTORE_DATABASE=(default)
EOF

  local out
  out="$(env -i PATH="${PATH}" PORT=9090 GOOGLE_CLOUD_PROJECT=from-caller ALLOWED_ORIGINS="" bash -euo pipefail -c '
    source "$1"
    load_env_file "$2"
    printf "PORT=%s\n" "${PORT}"
    printf "GOOGLE_CLOUD_PROJECT=%s\n" "${GOOGLE_CLOUD_PROJECT}"
    printf "ALLOWED_ORIGINS=%s\n" "${ALLOWED_ORIGINS}"
    printf "FIRESTORE_DATABASE=%s\n" "${FIRESTORE_DATABASE}"
  ' _ "${ENV_HELPER}" "${env_file}")"

  assert_eq "$(extract_kv "${out}" "PORT")" "9090" "caller PORT preserved"
  assert_eq "$(extract_kv "${out}" "GOOGLE_CLOUD_PROJECT")" "from-caller" "caller GOOGLE_CLOUD_PROJECT preserved"
  assert_eq "$(extract_kv "${out}" "ALLOWED_ORIGINS")" "" "caller empty ALLOWED_ORIGINS preserved"
  assert_eq "$(extract_kv "${out}" "FIRESTORE_DATABASE")" "(default)" "unset var loaded from .env"

  # Missing file should fail cleanly with non-zero exit
  local rc=0
  bash -c 'source "$1"; load_env_file "$2"' _ "${ENV_HELPER}" "${TMP_BASE}/does-not-exist.env" || rc=$?
  [[ ${rc} -ne 0 ]] || fail "expected non-zero exit for missing env file"

  PASS_COUNT=$((PASS_COUNT + 1))
  echo "PASS: load_env_file preserves caller env overrides and rejects missing files"
}

# --- Test 3: Makefile precedence (CLI > shell env > infra/.env > defaults) + safety ---
run_test_makefile_precedence() {
  local ws="${TMP_BASE}/mk_precedence"
  local pwn_file="${TMP_BASE}/pwned_by_makefile"
  make_isolated_workspace "${ws}"

  cat > "${ws}/infra/.env" <<EOF
GOOGLE_CLOUD_PROJECT=dotenv-project
FIRESTORE_DATABASE=(default)
PORT=8080
HASH_VAL=abc#def # keep-hash
INJECT_CMD=\$(shell touch ${pwn_file})
EOF

  # 3a. From infra/.env
  local out_dotenv
  out_dotenv="$(env -i PATH="${PATH}" make -s -C "${ws}" -f inspect.mk print-vars)"
  [[ ! -e "${pwn_file}" ]] || fail "Makefile executed subshell from infra/.env (${pwn_file} was created)"
  assert_eq "$(extract_kv "${out_dotenv}" "PORT")" "8080" "Makefile PORT from .env"
  assert_eq "$(extract_kv "${out_dotenv}" "GOOGLE_CLOUD_PROJECT")" "dotenv-project" "Makefile project from .env"
  assert_eq "$(extract_kv "${out_dotenv}" "FIRESTORE_DATABASE")" "(default)" "Makefile (default) from .env"
  assert_eq "$(extract_kv "${out_dotenv}" "HASH_VAL")" "abc#def # keep-hash" "Makefile # value from .env"
  assert_eq "$(extract_kv "${out_dotenv}" "INJECT_CMD")" "\$(shell touch ${pwn_file})" "Makefile literal \$() from .env"

  # 3b. Shell env override (PORT=9090 make ...)
  local out_env
  out_env="$(env -i PATH="${PATH}" PORT=9090 GOOGLE_CLOUD_PROJECT=env-project make -s -C "${ws}" -f inspect.mk print-vars)"
  assert_eq "$(extract_kv "${out_env}" "PORT")" "9090" "PORT=9090 make overrides .env"
  assert_eq "$(extract_kv "${out_env}" "GOOGLE_CLOUD_PROJECT")" "env-project" "env GOOGLE_CLOUD_PROJECT overrides .env"

  # 3c. Make CLI override (make ... PORT=9091)
  local out_cli
  out_cli="$(env -i PATH="${PATH}" make -s -C "${ws}" -f inspect.mk print-vars PORT=9091 GOOGLE_CLOUD_PROJECT=cli-project)"
  assert_eq "$(extract_kv "${out_cli}" "PORT")" "9091" "make PORT=9091 overrides .env"
  assert_eq "$(extract_kv "${out_cli}" "GOOGLE_CLOUD_PROJECT")" "cli-project" "make CLI GOOGLE_CLOUD_PROJECT overrides .env"

  # 3d. Make CLI beats Shell env (PORT=9090 make ... PORT=9092)
  local out_both
  out_both="$(env -i PATH="${PATH}" PORT=9090 make -s -C "${ws}" -f inspect.mk print-vars PORT=9092)"
  assert_eq "$(extract_kv "${out_both}" "PORT")" "9092" "Make CLI beats shell env"

  # 3e. End-to-end propagation into child infra script calling load_env_file
  local out_child
  out_child="$(env -i PATH="${PATH}" PORT=9090 GOOGLE_CLOUD_PROJECT=env-project make -s -C "${ws}" -f inspect.mk print-child-env)"
  assert_eq "$(extract_kv "${out_child}" "CHILD_PORT")" "9090" "child script inherits shell PORT override"
  assert_eq "$(extract_kv "${out_child}" "CHILD_PROJECT")" "env-project" "child script inherits shell project override"
  assert_eq "$(extract_kv "${out_child}" "CHILD_DB")" "(default)" "child script gets (default) DB"

  # 3f. run-local dry-run recipe is valid bash syntax even with FIRESTORE_DATABASE=(default)
  local run_local_cmd
  run_local_cmd="$(env -i PATH="${PATH}" make -s -n -C "${ws}" run-local)"
  assert_contains "${run_local_cmd}" 'FIRESTORE_DATABASE="(default)"' "run-local quotes FIRESTORE_DATABASE"
  printf '%s\n' "${run_local_cmd}" | bash -n || fail "run-local recipe has invalid bash syntax with (default)"

  # 3g. Defaults when infra/.env is absent
  rm -f "${ws}/infra/.env"
  local out_default
  out_default="$(env -i PATH="${PATH}" make -s -C "${ws}" -f inspect.mk print-vars)"
  assert_eq "$(extract_kv "${out_default}" "PORT")" "8080" "default PORT without .env"
  assert_eq "$(extract_kv "${out_default}" "FIRESTORE_DATABASE")" "omi-pixel" "default FIRESTORE_DATABASE without .env"

  PASS_COUNT=$((PASS_COUNT + 1))
  echo "PASS: Makefile enforces CLI > shell env > infra/.env > defaults and handles (default)/# safely"
}

# --- Test 4: DART_DEFINES omits Web keys when Android keys are blank + vendor-lustrous 0.8.0 ---
run_test_makefile_dart_defines_and_lustrous() {
  local ws="${TMP_BASE}/mk_dart"
  make_isolated_workspace "${ws}"

  # 4a. Only Web Firebase keys populated (e.g. after `make setup`)
  cat > "${ws}/infra/.env" <<'EOF'
GOOGLE_CLOUD_PROJECT=my-real-project
FIREBASE_API_KEY=web-only-api-key
FIREBASE_APP_ID=1:111:web:aaa
FIREBASE_ANDROID_API_KEY=
FIREBASE_ANDROID_APP_ID=
FIREBASE_MESSAGING_SENDER_ID=111222333
EOF

  local out_web_only
  out_web_only="$(env -i PATH="${PATH}" make -s -C "${ws}" -f inspect.mk print-vars)"
  assert_eq "$(extract_kv "${out_web_only}" "FIREBASE_API_KEY")" "web-only-api-key" "Web API key preserved"
  assert_eq "$(extract_kv "${out_web_only}" "FIREBASE_ANDROID_API_KEY")" "" "Android API key does not fall back to Web key"
  assert_eq "$(extract_kv "${out_web_only}" "FIREBASE_ANDROID_APP_ID")" "" "Android App ID does not fall back to Web App ID"
  assert_eq "$(extract_kv "${out_web_only}" "DART_DEFINES")" "" "DART_DEFINES empty when Android keys blank"

  # 4b. Partial Android config (API key only, missing App ID) -> still empty
  local out_partial
  out_partial="$(env -i PATH="${PATH}" make -s -C "${ws}" -f inspect.mk print-vars FIREBASE_ANDROID_API_KEY=android-only-key)"
  assert_eq "$(extract_kv "${out_partial}" "DART_DEFINES")" "" "DART_DEFINES empty when Android App ID missing"

  # 4c. Both Android keys populated -> DART_DEFINES uses Android keys, never Web keys
  cat > "${ws}/infra/.env" <<'EOF'
GOOGLE_CLOUD_PROJECT=my-real-project
FIREBASE_API_KEY=web-only-api-key
FIREBASE_APP_ID=1:111:web:aaa
FIREBASE_ANDROID_API_KEY=android-api-key
FIREBASE_ANDROID_APP_ID=1:111:android:bbb
FIREBASE_MESSAGING_SENDER_ID=111222333
EOF

  local out_android
  out_android="$(env -i PATH="${PATH}" make -s -C "${ws}" -f inspect.mk print-vars)"
  local dd
  dd="$(extract_kv "${out_android}" "DART_DEFINES")"
  assert_contains "${dd}" "--dart-define=FIREBASE_API_KEY=android-api-key" "DART_DEFINES Android API key"
  assert_contains "${dd}" "--dart-define=FIREBASE_APP_ID=1:111:android:bbb" "DART_DEFINES Android App ID"
  assert_contains "${dd}" "--dart-define=FIREBASE_PROJECT_ID=my-real-project" "DART_DEFINES project ID"
  assert_contains "${dd}" "--dart-define=FIREBASE_MESSAGING_SENDER_ID=111222333" "DART_DEFINES sender ID"
  assert_not_contains "${dd}" "web-only-api-key" "DART_DEFINES excludes Web API key"
  assert_not_contains "${dd}" "1:111:web:aaa" "DART_DEFINES excludes Web App ID"

  # 4d. vendor-lustrous defaults to 0.8.0
  local lustrous_cmd
  lustrous_cmd="$(env -i PATH="${PATH}" make -s -n -C "${ws}" vendor-lustrous)"
  assert_contains "${lustrous_cmd}" "0.8.0" "vendor-lustrous default version is 0.8.0"
  assert_not_contains "${lustrous_cmd}" "0.3.1" "vendor-lustrous no longer defaults to 0.3.1"

  PASS_COUNT=$((PASS_COUNT + 1))
  echo "PASS: Makefile DART_DEFINES avoids Web key fallback and vendor-lustrous defaults to 0.8.0"
}

# --- Test 5: bash -n syntax check for every infra/*.sh and no raw `source "${ENV_FILE}"` ---
run_test_bash_syntax_and_loader_usage() {
  local count=0
  local script
  for script in "${SCRIPT_DIR}"/*.sh; do
    bash -n "${script}" || fail "bash -n failed for ${script}"
    if grep -Eq '^[[:space:]]*source[[:space:]]+["'\'']?\$\{?ENV_FILE\}?["'\'']?' "${script}"; then
      fail "${script} still sources ENV_FILE directly instead of using load_env_file"
    fi
    count=$((count + 1))
  done
  [[ ${count} -ge 9 ]] || fail "expected at least 9 infra/*.sh scripts, found ${count}"

  PASS_COUNT=$((PASS_COUNT + 1))
  echo "PASS: bash -n passed for all ${count} infra/*.sh scripts and none directly source ENV_FILE"
}

run_test_load_env_parsing
run_test_load_env_caller_overrides
run_test_makefile_precedence
run_test_makefile_dart_defines_and_lustrous
run_test_bash_syntax_and_loader_usage

echo "All ${PASS_COUNT} tests passed."
