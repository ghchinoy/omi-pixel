#!/usr/bin/env bash
set -euo pipefail

# omi-pixel Cloud Run deployment script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVICE_DIR="$(cd "${SCRIPT_DIR}/../service" && pwd)"
ENV_FILE="${SCRIPT_DIR}/.env"

# shellcheck source=infra/_env.sh
source "${SCRIPT_DIR}/_env.sh"

if [[ -f "${ENV_FILE}" ]]; then
  load_env_file "${ENV_FILE}"
else
  echo "Error: ${ENV_FILE} not found. Please create it from .env.template and run setup.sh first."
  exit 1
fi

PROJECT_ID="${GOOGLE_CLOUD_PROJECT:-}"
REGION="${GCP_REGION:-us-central1}"
SERVICE="${SERVICE_NAME:-omi-pixel-service}"
DATABASE="${FIRESTORE_DATABASE:-omi-pixel}"
LOCATION="${GOOGLE_CLOUD_LOCATION:-global}"
if [[ -z "${GCS_BUCKET:-}" || "${GCS_BUCKET}" == *"your-gcp-project-id"* ]]; then
  BUCKET="${PROJECT_ID}-omi-pixel-audio"
else
  BUCKET="${GCS_BUCKET}"
fi
AUTH_DISABLED="${AUTH_DISABLED:-false}"
ALLOWED_ORIGINS="${ALLOWED_ORIGINS:-}"
FIREBASE_API_KEY="${FIREBASE_API_KEY:-}"
FIREBASE_APP_ID="${FIREBASE_APP_ID:-}"
FIREBASE_MESSAGING_SENDER_ID="${FIREBASE_MESSAGING_SENDER_ID:-}"
GEMINI_MODEL="${GEMINI_MODEL:-gemini-transcribe-1}"
GEMINI_LIVE_MODEL="${GEMINI_LIVE_MODEL:-gemini-transcribe-live-1}"
TRANSCRIBE_LOCATION="${TRANSCRIBE_LOCATION:-us}"
TITLE_MODEL="${TITLE_MODEL:-gemini-helium}"
SUMMARY_MODEL="${SUMMARY_MODEL:-gemini-helium}"
MAX_ASYNC_JOBS="${MAX_ASYNC_JOBS:-4}"
MAX_LIVE_SESSIONS="${MAX_LIVE_SESSIONS:-6}"
MAX_RESOLVE_DUPLICATE_IDS="${MAX_RESOLVE_DUPLICATE_IDS:-50}"
MCP_ENABLED="${MCP_ENABLED:-false}"
TRUSTED_PROXY_HOPS="${TRUSTED_PROXY_HOPS:-1}"
SA_NAME="${SERVICE_ACCOUNT_NAME:-sa-omi-pixel}"
SA_EMAIL="${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"

if [[ -z "${PROJECT_ID}" || "${PROJECT_ID}" == "your-gcp-project-id" ]]; then
  echo "Error: GOOGLE_CLOUD_PROJECT must be set in ${ENV_FILE}"
  exit 1
fi

IMAGE_REPO="${REGION}-docker.pkg.dev/${PROJECT_ID}/omi-pixel/${SERVICE}"
IMAGE_TAG="${IMAGE_TAG:-$(date -u +%Y%m%d-%H%M%S)}"
IMAGE_URI="${IMAGE_REPO}:${IMAGE_TAG}"

echo "==> Building container image ${IMAGE_URI} from ${SERVICE_DIR}/Dockerfile via Cloud Build..."
gcloud builds submit "${SERVICE_DIR}" \
  --project="${PROJECT_ID}" \
  --tag="${IMAGE_URI}"

echo "==> Deploying ${SERVICE} to Cloud Run in ${REGION} (Project: ${PROJECT_ID}, Image: ${IMAGE_URI}, SA: ${SA_EMAIL}, GCS: gs://${BUCKET}, Vertex: ${LOCATION}, Summary: ${SUMMARY_MODEL})..."

gcloud run deploy "${SERVICE}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --service-account="${SA_EMAIL}" \
  --image="${IMAGE_URI}" \
  --set-env-vars="^@^GOOGLE_CLOUD_PROJECT=${PROJECT_ID}@FIRESTORE_DATABASE=${DATABASE}@GOOGLE_CLOUD_LOCATION=${LOCATION}@TRANSCRIBE_LOCATION=${TRANSCRIBE_LOCATION}@GCS_BUCKET=${BUCKET}@AUTH_DISABLED=${AUTH_DISABLED}@ALLOWED_ORIGINS=${ALLOWED_ORIGINS}@FIREBASE_API_KEY=${FIREBASE_API_KEY}@FIREBASE_APP_ID=${FIREBASE_APP_ID}@FIREBASE_MESSAGING_SENDER_ID=${FIREBASE_MESSAGING_SENDER_ID}@GEMINI_MODEL=${GEMINI_MODEL}@GEMINI_LIVE_MODEL=${GEMINI_LIVE_MODEL}@TITLE_MODEL=${TITLE_MODEL}@SUMMARY_MODEL=${SUMMARY_MODEL}@MAX_ASYNC_JOBS=${MAX_ASYNC_JOBS}@MAX_LIVE_SESSIONS=${MAX_LIVE_SESSIONS}@MAX_RESOLVE_DUPLICATE_IDS=${MAX_RESOLVE_DUPLICATE_IDS}@MCP_ENABLED=${MCP_ENABLED}@TRUSTED_PROXY_HOPS=${TRUSTED_PROXY_HOPS}" \
  --allow-unauthenticated \
  --min-instances=0 \
  --max-instances=5 \
  --memory=512Mi \
  --cpu=1 \
  --timeout=3600

SERVICE_URL=$(gcloud run services describe "${SERVICE}" --project="${PROJECT_ID}" --region="${REGION}" --format='value(status.url)')
SERVICE_HOST="${SERVICE_URL#https://}"
SERVICE_HOST="${SERVICE_HOST#http://}"
SERVICE_HOST="${SERVICE_HOST%%/*}"
echo "==> Successfully deployed to Cloud Run!"
echo "==> Service URL: ${SERVICE_URL}"
echo "==> Web Review UI: ${SERVICE_URL}/"
echo "==> API Endpoint: ${SERVICE_URL}/api/sessions"
if [[ "${MCP_ENABLED}" == "true" ]]; then
  echo "==> MCP Endpoint: ${SERVICE_URL}/mcp (Streamable HTTP, read-only)"
fi
echo ""

# Ensure Cloud Run hostname is present in Firebase Authorized Domains
IDENTITY_TOOLKIT_API_BASE="${IDENTITY_TOOLKIT_API_BASE:-https://identitytoolkit.googleapis.com/admin/v2}"
AUTH_SETTINGS_URL="https://console.firebase.google.com/project/${PROJECT_ID}/authentication/settings"

echo "==> Checking Firebase Authorized Domains for '${SERVICE_HOST}'..."
ACCESS_TOKEN="$(gcloud auth print-access-token 2>/dev/null || true)"
if [[ -z "${ACCESS_TOKEN}" ]]; then
  echo "Warning: Could not obtain gcloud access token to check Firebase Authorized Domains."
  echo "  Please add '${SERVICE_HOST}' manually in Firebase Console > Authentication > Settings > Authorized domains:"
  echo "  ${AUTH_SETTINGS_URL}"
else
  TMP_RESP="$(mktemp)"
  CONFIG_URL="${IDENTITY_TOOLKIT_API_BASE}/projects/${PROJECT_ID}/config"
  GET_CODE="$(curl -sS -o "${TMP_RESP}" -w "%{http_code}" "${CONFIG_URL}" \
    -H "Authorization: Bearer ${ACCESS_TOKEN}" \
    -H "X-Goog-User-Project: ${PROJECT_ID}" 2>/dev/null || echo "000")"
  CONFIG_BODY="$(cat "${TMP_RESP}" 2>/dev/null || true)"
  rm -f "${TMP_RESP}"

  if [[ "${GET_CODE}" == "200" ]]; then
    CURRENT_DOMAINS="$(printf '%s' "${CONFIG_BODY}" | awk '
      { buf = buf $0 " " }
      END {
        pos = index(buf, "\"authorizedDomains\"")
        if (pos == 0) exit 0
        rest = substr(buf, pos + length("\"authorizedDomains\""))
        lb = index(rest, "[")
        if (lb == 0) exit 0
        rest = substr(rest, lb + 1)
        rb = index(rest, "]")
        if (rb == 0) exit 0
        arr = substr(rest, 1, rb - 1)
        while (match(arr, /"[^"]*"/)) {
          dom = substr(arr, RSTART + 1, RLENGTH - 2)
          if (dom != "") print dom
          arr = substr(arr, RSTART + RLENGTH)
        }
      }
    ')"

    if printf '%s\n' "${CURRENT_DOMAINS}" | grep -Fxq "${SERVICE_HOST}"; then
      echo "✓ Firebase Authorized Domains already includes '${SERVICE_HOST}'."
    else
      DOMAINS_JSON=""
      if [[ -n "${CURRENT_DOMAINS}" ]]; then
        while IFS= read -r dom; do
          [[ -z "${dom}" ]] && continue
          if [[ -n "${DOMAINS_JSON}" ]]; then
            DOMAINS_JSON="${DOMAINS_JSON},\"${dom}\""
          else
            DOMAINS_JSON="\"${dom}\""
          fi
        done <<< "${CURRENT_DOMAINS}"
      else
        DOMAINS_JSON="\"localhost\",\"${PROJECT_ID}.firebaseapp.com\",\"${PROJECT_ID}.web.app\""
      fi
      DOMAINS_JSON="${DOMAINS_JSON},\"${SERVICE_HOST}\""
      PATCH_BODY="{\"authorizedDomains\":[${DOMAINS_JSON}]}"

      TMP_PATCH="$(mktemp)"
      PATCH_CODE="$(curl -sS -o "${TMP_PATCH}" -w "%{http_code}" -X PATCH \
        "${CONFIG_URL}?updateMask=authorizedDomains" \
        -H "Authorization: Bearer ${ACCESS_TOKEN}" \
        -H "X-Goog-User-Project: ${PROJECT_ID}" \
        -H "Content-Type: application/json" \
        -d "${PATCH_BODY}" 2>/dev/null || echo "000")"
      rm -f "${TMP_PATCH}"

      if [[ "${PATCH_CODE}" == "200" ]]; then
        echo "✓ Added '${SERVICE_HOST}' to Firebase Authorized Domains."
      else
        echo "Warning: Could not automatically add '${SERVICE_HOST}' to Firebase Authorized Domains (HTTP ${PATCH_CODE})."
        echo "  Please add '${SERVICE_HOST}' manually in Firebase Console > Authentication > Settings > Authorized domains:"
        echo "  ${AUTH_SETTINGS_URL}"
      fi
    fi
  else
    echo "Warning: Could not read Firebase Authorized Domains (HTTP ${GET_CODE}; IAM permissions may be restricted or Firebase Auth may not be initialized yet)."
    echo "  Please ensure '${SERVICE_HOST}' is listed under Firebase Console > Authentication > Settings > Authorized domains:"
    echo "  ${AUTH_SETTINGS_URL}"
  fi
fi

echo ""
echo "Next: run ./postflight.sh (or 'make postflight') to verify service health and Firestore connectivity."
