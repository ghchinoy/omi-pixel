#!/usr/bin/env bash
set -euo pipefail

# omi-pixel infrastructure setup script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/.env"

CLEAR_AUDIO_LIFECYCLE=false
while [[ $# -gt 0 ]]; do
  case "$1" in
    --clear-audio-lifecycle)
      CLEAR_AUDIO_LIFECYCLE=true
      shift
      ;;
    -h|--help)
      cat <<'USAGE'
Usage: ./infra/setup.sh [OPTIONS]

Provision GCP APIs, Service Account, Firestore DB, GCS audio bucket,
Artifact Registry repository, and Firebase Web App config from infra/.env.

Options:
  --clear-audio-lifecycle  When AUDIO_RETENTION_DAYS=0, explicitly clear
                           existing lifecycle rules on the GCS audio bucket.
                           Without this flag, AUDIO_RETENTION_DAYS=0 leaves
                           existing bucket lifecycle rules untouched.
  -h, --help               Show this help message and exit.
USAGE
      exit 0
      ;;
    *)
      echo "Error: unknown option '$1' (run with --help for usage)" >&2
      exit 1
      ;;
  esac
done

GCS_LIFECYCLE_FILE=""
AR_POLICY_FILE=""
cleanup_temp_files() {
  if [[ -n "${GCS_LIFECYCLE_FILE:-}" ]]; then
    rm -f "${GCS_LIFECYCLE_FILE}"
  fi
  if [[ -n "${AR_POLICY_FILE:-}" ]]; then
    rm -f "${AR_POLICY_FILE}"
  fi
}
trap cleanup_temp_files EXIT

# shellcheck source=infra/_env.sh
source "${SCRIPT_DIR}/_env.sh"

if [[ -f "${ENV_FILE}" ]]; then
  load_env_file "${ENV_FILE}"
else
  echo "No .env found at ${ENV_FILE}. Copying from .env.template..."
  cp "${SCRIPT_DIR}/.env.template" "${ENV_FILE}"
  echo "Please edit ${ENV_FILE} with your GOOGLE_CLOUD_PROJECT and FIRESTORE_DATABASE, then re-run setup.sh."
  exit 1
fi

if [[ -z "${GOOGLE_CLOUD_PROJECT:-}" || "${GOOGLE_CLOUD_PROJECT}" == "your-gcp-project-id" ]]; then
  echo "Error: GOOGLE_CLOUD_PROJECT must be set in ${ENV_FILE}"
  exit 1
fi

REGION="${GCP_REGION:-us-central1}"
DATABASE="${FIRESTORE_DATABASE:-omi-pixel}"
if [[ -z "${GCS_BUCKET:-}" || "${GCS_BUCKET}" == *"your-gcp-project-id"* ]]; then
  BUCKET="${GOOGLE_CLOUD_PROJECT}-omi-pixel-audio"
else
  BUCKET="${GCS_BUCKET}"
fi

SA_NAME="${SERVICE_ACCOUNT_NAME:-sa-omi-pixel}"
SA_EMAIL="${SA_NAME}@${GOOGLE_CLOUD_PROJECT}.iam.gserviceaccount.com"
RETENTION_DAYS="${AUDIO_RETENTION_DAYS:-0}"
KEEP_COUNT="${IMAGE_KEEP_COUNT:-3}"

if ! [[ "${RETENTION_DAYS}" =~ ^[0-9]+$ ]]; then
  echo "Error: AUDIO_RETENTION_DAYS must be a non-negative integer (got '${RETENTION_DAYS}')"
  exit 1
fi

if [[ "${CLEAR_AUDIO_LIFECYCLE}" == "true" && "${RETENTION_DAYS}" -gt 0 ]]; then
  echo "Error: --clear-audio-lifecycle cannot be combined with AUDIO_RETENTION_DAYS=${RETENTION_DAYS} (set AUDIO_RETENTION_DAYS=0 to clear lifecycle rules)" >&2
  exit 1
fi

if ! [[ "${KEEP_COUNT}" =~ ^[1-9][0-9]*$ ]]; then
  echo "Error: IMAGE_KEEP_COUNT must be a positive integer (got '${KEEP_COUNT}')"
  exit 1
fi

echo "==> Configuring gcloud project: ${GOOGLE_CLOUD_PROJECT}"
gcloud config set project "${GOOGLE_CLOUD_PROJECT}"

echo "==> Enabling required GCP APIs..."
gcloud services enable \
  run.googleapis.com \
  artifactregistry.googleapis.com \
  firestore.googleapis.com \
  storage.googleapis.com \
  identitytoolkit.googleapis.com \
  firebase.googleapis.com \
  aiplatform.googleapis.com \
  cloudbuild.googleapis.com

echo "==> Checking Cloud Run Service Account '${SA_NAME}'..."
if ! gcloud iam service-accounts describe "${SA_EMAIL}" --project="${GOOGLE_CLOUD_PROJECT}" >/dev/null 2>&1; then
  echo "==> Creating Service Account '${SA_NAME}'..."
  gcloud iam service-accounts create "${SA_NAME}" \
    --project="${GOOGLE_CLOUD_PROJECT}" \
    --display-name="Omi Pixel Cloud Run Service Account"
else
  echo "==> Service Account '${SA_NAME}' already exists."
fi

echo "==> Granting IAM roles to '${SA_EMAIL}'..."
ROLES=(
  roles/aiplatform.user
  roles/datastore.user
  roles/firebaseauth.viewer
)

for role in "${ROLES[@]}"; do
  gcloud projects add-iam-policy-binding "${GOOGLE_CLOUD_PROJECT}" \
    --member="serviceAccount:${SA_EMAIL}" \
    --role="${role}" \
    --condition=None >/dev/null 2>&1 || true
done

echo "==> Checking Firestore Database '${DATABASE}' in Native mode..."
if ! gcloud firestore databases describe --database="${DATABASE}" --project="${GOOGLE_CLOUD_PROJECT}" >/dev/null 2>&1; then
  echo "==> Creating Firestore Database '${DATABASE}' in region ${REGION} (Native Mode)..."
  if [[ "${DATABASE}" == "(default)" ]]; then
    gcloud firestore databases create --location="${REGION}" --type=firestore-native --project="${GOOGLE_CLOUD_PROJECT}" || true
  else
    gcloud firestore databases create --database="${DATABASE}" --location="${REGION}" --type=firestore-native --project="${GOOGLE_CLOUD_PROJECT}" || true
  fi
else
  echo "==> Firestore database '${DATABASE}' already exists."
fi

echo "==> Ensuring Firestore composite index on 'omi_sessions' (owner_uid ASC, created_at DESC)..."
gcloud firestore indexes composite create \
  --database="${DATABASE}" \
  --project="${GOOGLE_CLOUD_PROJECT}" \
  --collection-group=omi_sessions \
  --field-config=field-path=owner_uid,order=ascending \
  --field-config=field-path=created_at,order=descending \
  --quiet 2>/dev/null || echo "==> Firestore composite index on 'omi_sessions' (owner_uid, created_at) already exists or is building."

echo "==> Ensuring Firestore composite index on 'omi_sessions' (shared_with CONTAINS, created_at DESC)..."
gcloud firestore indexes composite create \
  --database="${DATABASE}" \
  --project="${GOOGLE_CLOUD_PROJECT}" \
  --collection-group=omi_sessions \
  --field-config=field-path=shared_with,array-config=contains \
  --field-config=field-path=created_at,order=descending \
  --quiet 2>/dev/null || echo "==> Firestore composite index on 'omi_sessions' (shared_with, created_at) already exists or is building."

echo "==> Checking Google Cloud Storage bucket '${BUCKET}'..."
if ! gcloud storage buckets describe "gs://${BUCKET}" --project="${GOOGLE_CLOUD_PROJECT}" >/dev/null 2>&1; then
  echo "==> Creating Cloud Storage Bucket 'gs://${BUCKET}' in ${REGION}..."
  gcloud storage buckets create "gs://${BUCKET}" \
    --project="${GOOGLE_CLOUD_PROJECT}" \
    --location="${REGION}" \
    --uniform-bucket-level-access || true
else
  echo "==> Cloud Storage bucket 'gs://${BUCKET}' already exists."
fi

echo "==> Granting bucket-scoped IAM role 'roles/storage.objectUser' on 'gs://${BUCKET}' to '${SA_EMAIL}'..."
gcloud storage buckets add-iam-policy-binding "gs://${BUCKET}" \
  --project="${GOOGLE_CLOUD_PROJECT}" \
  --member="serviceAccount:${SA_EMAIL}" \
  --role="roles/storage.objectUser" >/dev/null

# Revoke legacy project-level roles/storage.objectAdmin if present from older setup.sh runs
if gcloud projects get-iam-policy "${GOOGLE_CLOUD_PROJECT}" \
  --flatten="bindings[].members" \
  --filter="bindings.members:serviceAccount:${SA_EMAIL}" \
  --format="value(bindings.role)" 2>/dev/null | grep -Fxq "roles/storage.objectAdmin"; then
  echo "==> Revoking legacy project-level 'roles/storage.objectAdmin' from '${SA_EMAIL}'..."
  gcloud projects remove-iam-policy-binding "${GOOGLE_CLOUD_PROJECT}" \
    --member="serviceAccount:${SA_EMAIL}" \
    --role="roles/storage.objectAdmin" \
    --condition=None \
    --quiet >/dev/null 2>&1 || true
fi

if [[ "${RETENTION_DAYS}" -gt 0 ]]; then
  echo "==> Applying GCS lifecycle rule on 'gs://${BUCKET}' (delete sessions/*.wav after ${RETENTION_DAYS} days; Firestore transcripts remain intact)..."
  GCS_LIFECYCLE_FILE="$(mktemp)"
  cat > "${GCS_LIFECYCLE_FILE}" <<EOF
{
  "lifecycle": {
    "rule": [
      {
        "action": {
          "type": "Delete"
        },
        "condition": {
          "age": ${RETENTION_DAYS},
          "matchesPrefix": ["sessions/"],
          "matchesSuffix": [".wav"]
        }
      }
    ]
  }
}
EOF
  gcloud storage buckets update "gs://${BUCKET}" \
    --project="${GOOGLE_CLOUD_PROJECT}" \
    --lifecycle-file="${GCS_LIFECYCLE_FILE}"
  rm -f "${GCS_LIFECYCLE_FILE}"
  GCS_LIFECYCLE_FILE=""
elif [[ "${CLEAR_AUDIO_LIFECYCLE}" == "true" ]]; then
  echo "==> AUDIO_RETENTION_DAYS=0 with --clear-audio-lifecycle: clearing GCS lifecycle rules on 'gs://${BUCKET}'..."
  gcloud storage buckets update "gs://${BUCKET}" \
    --project="${GOOGLE_CLOUD_PROJECT}" \
    --clear-lifecycle
else
  echo "==> AUDIO_RETENTION_DAYS=0: leaving existing GCS lifecycle rules on 'gs://${BUCKET}' untouched (set AUDIO_RETENTION_DAYS>0 to opt in, or pass --clear-audio-lifecycle to clear)."
fi

echo "==> Setting up Artifact Registry repository 'omi-pixel' in ${REGION}..."
if ! gcloud artifacts repositories describe omi-pixel --location="${REGION}" --project="${GOOGLE_CLOUD_PROJECT}" >/dev/null 2>&1; then
  gcloud artifacts repositories create omi-pixel \
    --project="${GOOGLE_CLOUD_PROJECT}" \
    --repository-format=docker \
    --location="${REGION}" \
    --description="Docker repository for omi-pixel Cloud Run service"
else
  echo "==> Artifact repository 'omi-pixel' already exists."
fi

echo "==> Applying Artifact Registry cleanup policy on 'omi-pixel' (keep latest ${KEEP_COUNT} image version(s))..."
AR_POLICY_FILE="$(mktemp)"
cat > "${AR_POLICY_FILE}" <<EOF
[
  {
    "name": "delete-old-versions",
    "action": {
      "type": "Delete"
    },
    "condition": {
      "tagState": "any"
    }
  },
  {
    "name": "keep-recent-versions",
    "action": {
      "type": "Keep"
    },
    "mostRecentVersions": {
      "keepCount": ${KEEP_COUNT}
    }
  }
]
EOF
gcloud artifacts repositories set-cleanup-policies omi-pixel \
  --project="${GOOGLE_CLOUD_PROJECT}" \
  --location="${REGION}" \
  --policy="${AR_POLICY_FILE}" \
  --no-dry-run
rm -f "${AR_POLICY_FILE}"
AR_POLICY_FILE=""

# Provision Firebase on the project, locate/create a Web App, and sync SDK config to infra/.env
FIREBASE_API_BASE="${FIREBASE_API_BASE:-https://firebase.googleapis.com/v1beta1}"
FIREBASE_POLL_INTERVAL="${FIREBASE_POLL_INTERVAL:-2}"
FIREBASE_POLL_MAX="${FIREBASE_POLL_MAX:-20}"

upsert_env() {
  local key="$1"
  local val="$2"
  [[ -z "${val}" ]] && return 0
  if grep -q "^${key}=" "${ENV_FILE}"; then
    awk -v k="${key}" -v v="${val}" '
      index($0, k "=") == 1 { print k "=" v; next }
      { print }
    ' "${ENV_FILE}" > "${ENV_FILE}.tmp" && mv "${ENV_FILE}.tmp" "${ENV_FILE}"
  else
    printf "\n%s=%s\n" "${key}" "${val}" >> "${ENV_FILE}"
  fi
}

json_get_string() {
  local json="$1"
  local key="$2"
  printf '%s' "${json}" | awk -v k="${key}" '
    { buf = buf $0 " " }
    END {
      pat = "\"" k "\"[[:space:]]*:[[:space:]]*\"[^\"]*\""
      if (match(buf, pat)) {
        m = substr(buf, RSTART, RLENGTH)
        sub(/^"[^"]*"[[:space:]]*:[[:space:]]*"/, "", m)
        sub(/"$/, "", m)
        print m
      }
    }
  '
}

json_get_all_strings() {
  local json="$1"
  local key="$2"
  printf '%s' "${json}" | awk -v k="${key}" '
    { buf = buf $0 " " }
    END {
      pat = "\"" k "\"[[:space:]]*:[[:space:]]*\"[^\"]*\""
      rest = buf
      while (match(rest, pat)) {
        m = substr(rest, RSTART, RLENGTH)
        sub(/^"[^"]*"[[:space:]]*:[[:space:]]*"/, "", m)
        sub(/"$/, "", m)
        print m
        rest = substr(rest, RSTART + RLENGTH)
      }
    }
  '
}

json_is_done() {
  printf '%s' "$1" | grep -Eq '"done"[[:space:]]*:[[:space:]]*true'
}

json_has_error() {
  printf '%s' "$1" | grep -Eq '"error"[[:space:]]*:[[:space:]]*\{'
}

firebase_request() {
  local method="$1"
  local url="$2"
  local body="${3:-}"
  local tmp_file
  tmp_file="$(mktemp)"

  if [[ -n "${body}" ]]; then
    LAST_HTTP_CODE="$(curl -sS -o "${tmp_file}" -w "%{http_code}" -X "${method}" "${url}" \
      -H "Authorization: Bearer ${FIREBASE_TOKEN}" \
      -H "X-Goog-User-Project: ${GOOGLE_CLOUD_PROJECT}" \
      -H "Content-Type: application/json" \
      -d "${body}" 2>/dev/null || echo "000")"
  else
    LAST_HTTP_CODE="$(curl -sS -o "${tmp_file}" -w "%{http_code}" -X "${method}" "${url}" \
      -H "Authorization: Bearer ${FIREBASE_TOKEN}" \
      -H "X-Goog-User-Project: ${GOOGLE_CLOUD_PROJECT}" 2>/dev/null || echo "000")"
  fi
  LAST_HTTP_BODY="$(cat "${tmp_file}" 2>/dev/null || true)"
  rm -f "${tmp_file}"
}

poll_firebase_operation() {
  local op_body="$1"
  LAST_OP_BODY="${op_body}"
  if json_is_done "${LAST_OP_BODY}"; then
    return 0
  fi

  local op_name
  op_name="$(json_get_string "${op_body}" "name")"
  if [[ -z "${op_name}" ]]; then
    return 1
  fi

  local attempt=0
  while [[ ${attempt} -lt ${FIREBASE_POLL_MAX} ]]; do
    attempt=$((attempt + 1))
    if [[ "${FIREBASE_POLL_INTERVAL}" != "0" ]]; then
      sleep "${FIREBASE_POLL_INTERVAL}"
    fi
    firebase_request "GET" "${FIREBASE_API_BASE}/${op_name}"
    if [[ "${LAST_HTTP_CODE}" != "200" ]]; then
      return 1
    fi
    LAST_OP_BODY="${LAST_HTTP_BODY}"
    if json_is_done "${LAST_OP_BODY}"; then
      return 0
    fi
  done
  return 1
}

FIREBASE_WEB_CONFIGURED=false
bootstrap_firebase_web_app() {
  echo "==> Bootstrapping Firebase project & Web App configuration..."
  FIREBASE_TOKEN="$(gcloud auth print-access-token 2>/dev/null || true)"
  if [[ -z "${FIREBASE_TOKEN}" ]]; then
    echo "Warning: Could not obtain gcloud access token; skipping automatic Firebase Web App setup."
    return 0
  fi

  # 1. Attach Firebase to the GCP project (idempotent)
  firebase_request "GET" "${FIREBASE_API_BASE}/projects/${GOOGLE_CLOUD_PROJECT}"
  if [[ "${LAST_HTTP_CODE}" == "200" ]]; then
    echo "==> Firebase is already enabled on project '${GOOGLE_CLOUD_PROJECT}'."
  elif [[ "${LAST_HTTP_CODE}" == "404" ]]; then
    echo "==> Attaching Firebase to project '${GOOGLE_CLOUD_PROJECT}'..."
    firebase_request "POST" "${FIREBASE_API_BASE}/projects/${GOOGLE_CLOUD_PROJECT}:addFirebase" "{}"
    if [[ "${LAST_HTTP_CODE}" == "200" ]]; then
      if ! poll_firebase_operation "${LAST_HTTP_BODY}" || json_has_error "${LAST_OP_BODY}"; then
        echo "Warning: Firebase project attachment operation did not complete cleanly."
        return 0
      fi
      echo "✓ Firebase attached to project '${GOOGLE_CLOUD_PROJECT}'."
    elif [[ "${LAST_HTTP_CODE}" == "409" ]]; then
      echo "==> Firebase is already attached to project '${GOOGLE_CLOUD_PROJECT}'."
    else
      echo "Warning: Could not attach Firebase to project '${GOOGLE_CLOUD_PROJECT}' (HTTP ${LAST_HTTP_CODE})."
      return 0
    fi
  else
    echo "Warning: Could not query Firebase project status (HTTP ${LAST_HTTP_CODE}); skipping automatic Firebase Web App setup."
    return 0
  fi

  # 2. Locate an existing Firebase Web App or create one
  local web_app_id=""
  firebase_request "GET" "${FIREBASE_API_BASE}/projects/${GOOGLE_CLOUD_PROJECT}/webApps"
  if [[ "${LAST_HTTP_CODE}" != "200" ]]; then
    echo "Warning: Could not list Firebase Web Apps (HTTP ${LAST_HTTP_CODE})."
    return 0
  fi

  local existing_app_ids
  existing_app_ids="$(json_get_all_strings "${LAST_HTTP_BODY}" "appId")"
  if [[ -n "${existing_app_ids}" ]]; then
    if [[ -n "${FIREBASE_APP_ID:-}" ]] && printf '%s\n' "${existing_app_ids}" | grep -Fxq "${FIREBASE_APP_ID}"; then
      web_app_id="${FIREBASE_APP_ID}"
    else
      web_app_id="$(printf '%s\n' "${existing_app_ids}" | head -n 1)"
    fi
    echo "==> Found existing Firebase Web App (${web_app_id})."
  else
    echo "==> Creating Firebase Web App 'Omi-Pixel Web'..."
    firebase_request "POST" "${FIREBASE_API_BASE}/projects/${GOOGLE_CLOUD_PROJECT}/webApps" '{"displayName":"Omi-Pixel Web"}'
    if [[ "${LAST_HTTP_CODE}" != "200" ]]; then
      echo "Warning: Could not create Firebase Web App (HTTP ${LAST_HTTP_CODE})."
      return 0
    fi
    if ! poll_firebase_operation "${LAST_HTTP_BODY}" || json_has_error "${LAST_OP_BODY}"; then
      echo "Warning: Firebase Web App creation operation did not complete cleanly."
      return 0
    fi
    web_app_id="$(json_get_string "${LAST_OP_BODY}" "appId")"
    if [[ -z "${web_app_id}" ]]; then
      firebase_request "GET" "${FIREBASE_API_BASE}/projects/${GOOGLE_CLOUD_PROJECT}/webApps"
      if [[ "${LAST_HTTP_CODE}" == "200" ]]; then
        web_app_id="$(json_get_all_strings "${LAST_HTTP_BODY}" "appId" | head -n 1)"
      fi
    fi
    if [[ -z "${web_app_id}" ]]; then
      echo "Warning: Firebase Web App created, but could not determine its appId."
      return 0
    fi
    echo "✓ Created Firebase Web App (${web_app_id})."
  fi

  # 3. Fetch public Web App SDK config and write into infra/.env
  firebase_request "GET" "${FIREBASE_API_BASE}/projects/${GOOGLE_CLOUD_PROJECT}/webApps/${web_app_id}/config"
  if [[ "${LAST_HTTP_CODE}" != "200" ]]; then
    echo "Warning: Could not fetch Firebase Web App config (HTTP ${LAST_HTTP_CODE})."
    return 0
  fi

  local fb_api_key fb_app_id fb_sender_id
  fb_api_key="$(json_get_string "${LAST_HTTP_BODY}" "apiKey")"
  fb_app_id="$(json_get_string "${LAST_HTTP_BODY}" "appId")"
  fb_app_id="${fb_app_id:-${web_app_id}}"
  fb_sender_id="$(json_get_string "${LAST_HTTP_BODY}" "messagingSenderId")"

  if [[ -n "${fb_api_key}" && -n "${fb_app_id}" && -n "${fb_sender_id}" ]]; then
    upsert_env "FIREBASE_API_KEY" "${fb_api_key}"
    upsert_env "FIREBASE_APP_ID" "${fb_app_id}"
    upsert_env "FIREBASE_MESSAGING_SENDER_ID" "${fb_sender_id}"
    FIREBASE_WEB_CONFIGURED=true
    echo "✓ Updated infra/.env with Firebase Web SDK config (FIREBASE_API_KEY, FIREBASE_APP_ID, FIREBASE_MESSAGING_SENDER_ID)."
  else
    echo "Warning: Firebase Web App config response was missing expected fields; infra/.env was not updated."
  fi
}

bootstrap_firebase_web_app

# Seed current active gcloud user into authorized_users
ACTIVE_USER="$(gcloud auth list --filter=status:ACTIVE --format='value(account)' 2>/dev/null | head -1 || true)"
if [[ -n "${ACTIVE_USER}" ]]; then
  echo "==> Seeding authorized_users in Firestore database '${DATABASE}' for '${ACTIVE_USER}'..."
  "${SCRIPT_DIR}/authorize-user.sh" "${ACTIVE_USER}" --admin
fi

echo "==> Infrastructure setup complete for project ${GOOGLE_CLOUD_PROJECT} (Firestore DB: ${DATABASE}, Bucket: gs://${BUCKET})!"
echo ""
echo "Next steps:"
echo "  1. Enable Google Sign-In in Firebase Console: https://console.firebase.google.com/project/${GOOGLE_CLOUD_PROJECT}/authentication/providers"
echo "  2. Deploy backend + Web SPA to Cloud Run:     make release"
if [[ "${FIREBASE_WEB_CONFIGURED}" != "true" ]]; then
  echo "  Note: Firebase Web keys were not auto-populated in infra/.env. Re-run 'make setup' after granting Firebase permissions or populate FIREBASE_* manually."
fi
echo "  (Optional — only needed for local Flutter APK builds: make configure-firebase)"
