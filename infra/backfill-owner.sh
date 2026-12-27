#!/usr/bin/env bash
set -euo pipefail

# omi-pixel legacy session owner_uid backfill script
# Stamps owner_uid (and optional owner_email) onto existing omi_sessions documents
# in Firestore that do not yet have an owner_uid field.
#
# Pre-rollout requirement:
#   FirestoreStore.ListSessions uses indexed queries including Where("owner_uid", "==", "")
#   for admin legacy visibility, which does NOT match documents that omit the owner_uid field
#   (due to `firestore:"owner_uid,omitempty"`). Run this script before deploying to environments
#   that still contain unmigrated legacy documents.
#
# Usage:
#   ./backfill-owner.sh --owner-uid <firebase-uid> [--owner-email <email>] [--dry-run]

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/.env"

# shellcheck source=infra/_env.sh
source "${SCRIPT_DIR}/_env.sh"

if [[ -f "${ENV_FILE}" ]]; then
  load_env_file "${ENV_FILE}"
fi

PROJECT="${GOOGLE_CLOUD_PROJECT:-}"
DATABASE="${FIRESTORE_DATABASE:-omi-pixel}"
OWNER_UID=""
OWNER_EMAIL=""
DRY_RUN=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --owner-uid)
      OWNER_UID="${2:-}"
      shift 2
      ;;
    --owner-email)
      OWNER_EMAIL="${2:-}"
      shift 2
      ;;
    --dry-run)
      DRY_RUN=true
      shift
      ;;
    -h|--help)
      echo "Usage: ./backfill-owner.sh --owner-uid <firebase-uid> [--owner-email <email>] [--dry-run]"
      exit 0
      ;;
    *)
      echo "Unknown argument: $1"
      echo "Usage: ./backfill-owner.sh --owner-uid <firebase-uid> [--owner-email <email>] [--dry-run]"
      exit 1
      ;;
  esac
done

if [[ -z "${PROJECT}" || "${PROJECT}" == "your-gcp-project-id" ]]; then
  echo "Error: GOOGLE_CLOUD_PROJECT must be set in ${ENV_FILE} or environment."
  exit 1
fi

if [[ -z "${OWNER_UID}" ]]; then
  echo "Error: --owner-uid is required."
  echo "Usage: ./backfill-owner.sh --owner-uid <firebase-uid> [--owner-email <email>] [--dry-run]"
  exit 1
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "Error: python3 is required to parse Firestore REST API responses."
  exit 1
fi

OWNER_EMAIL_LC="$(echo "${OWNER_EMAIL}" | tr '[:upper:]' '[:lower:]' | xargs)"

echo "==> Fetching Google Cloud authentication token..."
TOKEN="$(gcloud auth print-access-token 2>/dev/null || true)"
if [[ -z "${TOKEN}" ]]; then
  echo "Error: Failed to obtain gcloud access token. Run: gcloud auth login"
  exit 1
fi

BASE_URL="https://firestore.googleapis.com/v1/projects/${PROJECT}/databases/${DATABASE}/documents"
PAGE_TOKEN=""
TOTAL_SCANNED=0
TOTAL_NEEDS_BACKFILL=0
TOTAL_UPDATED=0

echo "==> Scanning 'omi_sessions' in project '${PROJECT}' (database: '${DATABASE}')..."
if [[ "${DRY_RUN}" == true ]]; then
  echo "    (DRY RUN — no documents will be modified)"
fi

while true; do
  LIST_URL="${BASE_URL}/omi_sessions?pageSize=200"
  if [[ -n "${PAGE_TOKEN}" ]]; then
    LIST_URL="${LIST_URL}&pageToken=${PAGE_TOKEN}"
  fi

  RESP="$(curl -sf "${LIST_URL}" -H "Authorization: Bearer ${TOKEN}")"

  PARSED="$(python3 -c '
import json, sys
data = json.load(sys.stdin)
docs = data.get("documents", [])
next_token = data.get("nextPageToken", "")
missing = []
for doc in docs:
    name = doc.get("name", "")
    fields = doc.get("fields", {})
    owner_uid = fields.get("owner_uid", {}).get("stringValue", "").strip()
    if not owner_uid and name:
        missing.append(name)
print(len(docs))
print(next_token)
for name in missing:
    print(name)
' <<< "${RESP}")"

  COUNT="$(sed -n '1p' <<< "${PARSED}")"
  PAGE_TOKEN="$(sed -n '2p' <<< "${PARSED}")"
  TOTAL_SCANNED=$((TOTAL_SCANNED + COUNT))

  while IFS= read -r doc_name; do
    [[ -z "${doc_name}" ]] && continue
    TOTAL_NEEDS_BACKFILL=$((TOTAL_NEEDS_BACKFILL + 1))
    doc_id="${doc_name##*/}"

    if [[ "${DRY_RUN}" == true ]]; then
      echo "  [dry-run] would backfill session '${doc_id}' -> owner_uid='${OWNER_UID}'"
      continue
    fi

    if [[ -n "${OWNER_EMAIL_LC}" ]]; then
      PATCH_URL="https://firestore.googleapis.com/v1/${doc_name}?updateMask.fieldPaths=owner_uid&updateMask.fieldPaths=owner_email"
      PAYLOAD=$(python3 -c 'import json, sys; print(json.dumps({"fields": {"owner_uid": {"stringValue": sys.argv[1]}, "owner_email": {"stringValue": sys.argv[2]}}}))' "${OWNER_UID}" "${OWNER_EMAIL_LC}")
    else
      PATCH_URL="https://firestore.googleapis.com/v1/${doc_name}?updateMask.fieldPaths=owner_uid"
      PAYLOAD=$(python3 -c 'import json, sys; print(json.dumps({"fields": {"owner_uid": {"stringValue": sys.argv[1]}}}))' "${OWNER_UID}")
    fi

    HTTP_CODE="$(curl -s -o /dev/null -w "%{http_code}" -X PATCH "${PATCH_URL}" \
      -H "Authorization: Bearer ${TOKEN}" \
      -H "Content-Type: application/json" \
      -d "${PAYLOAD}")"

    if [[ "${HTTP_CODE}" == "200" ]]; then
      TOTAL_UPDATED=$((TOTAL_UPDATED + 1))
      echo "  ✓ backfilled session '${doc_id}' -> owner_uid='${OWNER_UID}'"
    else
      echo "  ✗ failed to backfill session '${doc_id}' (HTTP ${HTTP_CODE})"
      exit 1
    fi
  done <<< "$(tail -n +3 <<< "${PARSED}")"

  if [[ -z "${PAGE_TOKEN}" ]]; then
    break
  fi
done

echo "==> Backfill complete: scanned=${TOTAL_SCANNED}, legacy_without_owner=${TOTAL_NEEDS_BACKFILL}, updated=${TOTAL_UPDATED}."
