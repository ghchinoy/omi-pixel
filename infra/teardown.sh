#!/usr/bin/env bash
set -euo pipefail

# omi-pixel GCP teardown script
# Defaults to a read-only dry-run preview of all Omi-Pixel resources in GOOGLE_CLOUD_PROJECT.
# Preserves Firestore database and GCS audio bucket by default unless --delete-data is passed.
# Leaves shared GCP APIs enabled so other workloads in the same project are unaffected.
#
# Usage:
#   ./teardown.sh                                            # Dry-run preview (read-only)
#   ./teardown.sh --execute                                  # Interactive confirmation, delete compute/AR/IAM/SA
#   ./teardown.sh --execute --delete-data                    # Also delete named Firestore DB and GCS bucket
#   ./teardown.sh --execute --confirm-project <project-id>   # Non-interactive confirmation

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/.env"

EXECUTE=false
DELETE_DATA=false
CONFIRM_PROJECT=""

usage() {
  cat <<'EOF'
Usage: ./infra/teardown.sh [OPTIONS]

Preview or delete Omi-Pixel Google Cloud resources configured in infra/.env.
Defaults to a read-only dry-run preview without modifying the project.

Options:
  --execute                      Perform deletion after project ID confirmation
  --delete-data                  Also delete the named Firestore database and GCS audio bucket
                                 (preserved by default; '(default)' Firestore DB is never deleted)
  --confirm-project <project-id> Non-interactive confirmation matching GOOGLE_CLOUD_PROJECT
  -h, --help                     Show this help message

Examples:
  ./infra/teardown.sh
  ./infra/teardown.sh --execute
  ./infra/teardown.sh --execute --delete-data
  ./infra/teardown.sh --execute --confirm-project my-gcp-project
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --execute)
      EXECUTE=true
      shift
      ;;
    --delete-data)
      DELETE_DATA=true
      shift
      ;;
    --confirm-project)
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        echo "Error: --confirm-project requires a project ID argument."
        exit 2
      fi
      CONFIRM_PROJECT="$2"
      shift 2
      ;;
    --confirm-project=*)
      CONFIRM_PROJECT="${1#--confirm-project=}"
      if [[ -z "${CONFIRM_PROJECT}" ]]; then
        echo "Error: --confirm-project requires a project ID argument."
        exit 2
      fi
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Error: Unknown argument: $1"
      usage
      exit 2
      ;;
  esac
done

if ! command -v gcloud >/dev/null 2>&1; then
  echo "Error: gcloud CLI not found. Install the Google Cloud SDK."
  exit 1
fi

if [[ -f "${ENV_FILE}" ]]; then
  # shellcheck disable=SC1090
  source "${ENV_FILE}"
else
  echo "Error: ${ENV_FILE} not found. Please create it from .env.template first."
  exit 1
fi

PROJECT_ID="${GOOGLE_CLOUD_PROJECT:-}"
REGION="${GCP_REGION:-us-central1}"
SERVICE="${SERVICE_NAME:-omi-pixel-service}"
if declare -p FIRESTORE_DATABASE 2>/dev/null | grep -q 'declare -a' && [[ "${FIRESTORE_DATABASE[0]:-}" == "default" ]]; then
  DATABASE="(default)"
else
  DATABASE="${FIRESTORE_DATABASE:-omi-pixel}"
fi
if [[ -z "${GCS_BUCKET:-}" || "${GCS_BUCKET}" == *"your-gcp-project-id"* ]]; then
  BUCKET="${PROJECT_ID}-omi-pixel-audio"
else
  BUCKET="${GCS_BUCKET}"
fi
SA_NAME="${SERVICE_ACCOUNT_NAME:-sa-omi-pixel}"
SA_EMAIL="${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"
AR_REPO="omi-pixel"
LEGACY_AR_REPO="cloud-run-source-deploy"

if [[ -z "${PROJECT_ID}" || "${PROJECT_ID}" == "your-gcp-project-id" ]]; then
  echo "Error: GOOGLE_CLOUD_PROJECT must be set in ${ENV_FILE}"
  exit 1
fi

ROLES=(
  roles/aiplatform.user
  roles/datastore.user
  roles/storage.objectAdmin
  roles/firebaseauth.viewer
)

echo "======================================"
if [[ "${EXECUTE}" == true ]]; then
  echo " Omi-Pixel GCP Teardown (EXECUTE)"
else
  echo " Omi-Pixel GCP Teardown (DRY-RUN)"
fi
echo "======================================"
echo " Project:          ${PROJECT_ID}"
echo " Region:           ${REGION}"
echo " Cloud Run:        ${SERVICE}"
echo " Artifact Repo:    ${AR_REPO}"
echo " Service Account:  ${SA_EMAIL}"
echo " Firestore DB:     ${DATABASE}"
echo " GCS Audio Bucket: gs://${BUCKET}"
echo " Delete Data:      ${DELETE_DATA}"
echo ""
echo "==> Discovering Omi-Pixel resources in project '${PROJECT_ID}'..."

HAS_CLOUD_RUN=false
HAS_AR_REPO=false
HAS_LEGACY_IMAGES=false
FOUND_ROLES=()
HAS_SA=false
HAS_FIRESTORE=false
HAS_BUCKET=false
TARGET_DELETE_COUNT=0

# 1. Cloud Run service
if gcloud run services describe "${SERVICE}" --project="${PROJECT_ID}" --region="${REGION}" >/dev/null 2>&1; then
  HAS_CLOUD_RUN=true
  TARGET_DELETE_COUNT=$((TARGET_DELETE_COUNT + 1))
  echo "  [DELETE]   Cloud Run service: ${SERVICE} (${REGION})"
else
  echo "  [ABSENT]   Cloud Run service: ${SERVICE} (${REGION})"
fi

# 2. Artifact Registry repository 'omi-pixel'
if gcloud artifacts repositories describe "${AR_REPO}" --location="${REGION}" --project="${PROJECT_ID}" >/dev/null 2>&1; then
  HAS_AR_REPO=true
  TARGET_DELETE_COUNT=$((TARGET_DELETE_COUNT + 1))
  echo "  [DELETE]   Artifact Registry repository: ${AR_REPO} (${REGION})"
else
  echo "  [ABSENT]   Artifact Registry repository: ${AR_REPO} (${REGION})"
fi

# 3. Legacy Omi-Pixel images in cloud-run-source-deploy
if gcloud artifacts packages describe "${SERVICE}" --repository="${LEGACY_AR_REPO}" --location="${REGION}" --project="${PROJECT_ID}" >/dev/null 2>&1; then
  HAS_LEGACY_IMAGES=true
  TARGET_DELETE_COUNT=$((TARGET_DELETE_COUNT + 1))
  echo "  [DELETE]   Legacy Artifact Registry images: ${REGION}-docker.pkg.dev/${PROJECT_ID}/${LEGACY_AR_REPO}/${SERVICE}"
else
  echo "  [ABSENT]   Legacy Artifact Registry images: ${REGION}-docker.pkg.dev/${PROJECT_ID}/${LEGACY_AR_REPO}/${SERVICE}"
fi

# 4. Project IAM bindings for sa-omi-pixel
CURRENT_ROLES="$(gcloud projects get-iam-policy "${PROJECT_ID}" \
  --flatten="bindings[].members" \
  --filter="bindings.members:serviceAccount:${SA_EMAIL}" \
  --format="value(bindings.role)" 2>/dev/null || true)"

for role in "${ROLES[@]}"; do
  if printf '%s\n' "${CURRENT_ROLES}" | grep -Fxq "${role}"; then
    FOUND_ROLES+=("${role}")
    TARGET_DELETE_COUNT=$((TARGET_DELETE_COUNT + 1))
    echo "  [DELETE]   Project IAM binding: ${role} -> serviceAccount:${SA_EMAIL}"
  else
    echo "  [ABSENT]   Project IAM binding: ${role} -> serviceAccount:${SA_EMAIL}"
  fi
done

# 5. Service Account
if gcloud iam service-accounts describe "${SA_EMAIL}" --project="${PROJECT_ID}" >/dev/null 2>&1; then
  HAS_SA=true
  TARGET_DELETE_COUNT=$((TARGET_DELETE_COUNT + 1))
  echo "  [DELETE]   Service Account: ${SA_EMAIL}"
else
  echo "  [ABSENT]   Service Account: ${SA_EMAIL}"
fi

# 6. Data resources (Firestore & GCS)
echo ""
echo "-- Data Resources (preserved unless --delete-data is passed) --"
if gcloud firestore databases describe --database="${DATABASE}" --project="${PROJECT_ID}" >/dev/null 2>&1; then
  HAS_FIRESTORE=true
  if [[ "${DATABASE}" == "(default)" ]]; then
    echo "  [PROTECTED] Firestore database: (default) (never deleted automatically)"
  elif [[ "${DELETE_DATA}" == true ]]; then
    TARGET_DELETE_COUNT=$((TARGET_DELETE_COUNT + 1))
    echo "  [DELETE]   Firestore database: ${DATABASE}"
  else
    echo "  [KEEP]     Firestore database: ${DATABASE} (pass --delete-data to delete)"
  fi
else
  echo "  [ABSENT]   Firestore database: ${DATABASE}"
fi

if gcloud storage buckets describe "gs://${BUCKET}" --project="${PROJECT_ID}" >/dev/null 2>&1; then
  HAS_BUCKET=true
  if [[ "${DELETE_DATA}" == true ]]; then
    TARGET_DELETE_COUNT=$((TARGET_DELETE_COUNT + 1))
    echo "  [DELETE]   GCS audio bucket: gs://${BUCKET}"
  else
    echo "  [KEEP]     GCS audio bucket: gs://${BUCKET} (pass --delete-data to delete)"
  fi
else
  echo "  [ABSENT]   GCS audio bucket: gs://${BUCKET}"
fi

echo ""
echo "-- Shared Project Resources (always preserved) --"
echo "  [KEEP]     Enabled GCP APIs (run, artifactregistry, firestore, storage, identitytoolkit, firebase, aiplatform, cloudbuild)"

if [[ "${EXECUTE}" != true ]]; then
  echo ""
  echo "Dry-run complete. No resources were modified."
  if [[ ${TARGET_DELETE_COUNT} -gt 0 ]]; then
    echo ""
    echo "To delete compute, Artifact Registry images, IAM bindings, and service account:"
    echo "  make teardown EXECUTE=true"
    echo "  (or: ./infra/teardown.sh --execute)"
    echo ""
    echo "To also delete Firestore database '${DATABASE}' and GCS bucket 'gs://${BUCKET}':"
    echo "  make teardown EXECUTE=true DELETE_DATA=true"
    echo "  (or: ./infra/teardown.sh --execute --delete-data)"
  fi
  exit 0
fi

if [[ ${TARGET_DELETE_COUNT} -eq 0 ]]; then
  echo ""
  echo "Nothing to delete. All target Omi-Pixel resources are already absent."
  exit 0
fi

echo ""
if [[ -n "${CONFIRM_PROJECT}" ]]; then
  if [[ "${CONFIRM_PROJECT}" != "${PROJECT_ID}" ]]; then
    echo "Error: --confirm-project '${CONFIRM_PROJECT}' does not match GOOGLE_CLOUD_PROJECT '${PROJECT_ID}'. Aborting — no resources were deleted."
    exit 1
  fi
  echo "==> Confirmed project '${PROJECT_ID}' via --confirm-project."
else
  if [[ ! -t 0 ]]; then
    echo "Error: Non-interactive shell detected. Pass --confirm-project '${PROJECT_ID}' (or run interactively) to confirm deletion."
    exit 1
  fi
  read -r -p "Type the project ID (${PROJECT_ID}) to confirm deletion: " INPUT_PROJECT
  if [[ "${INPUT_PROJECT}" != "${PROJECT_ID}" ]]; then
    echo "Confirmation did not match '${PROJECT_ID}'. Aborting — no resources were deleted."
    exit 1
  fi
fi

echo ""
echo "==> Deleting target Omi-Pixel resources in project '${PROJECT_ID}'..."

if [[ "${HAS_CLOUD_RUN}" == true ]]; then
  echo "==> Deleting Cloud Run service '${SERVICE}' in ${REGION}..."
  gcloud run services delete "${SERVICE}" \
    --project="${PROJECT_ID}" \
    --region="${REGION}" \
    --quiet
fi

if [[ "${HAS_AR_REPO}" == true ]]; then
  echo "==> Deleting Artifact Registry repository '${AR_REPO}' in ${REGION}..."
  gcloud artifacts repositories delete "${AR_REPO}" \
    --location="${REGION}" \
    --project="${PROJECT_ID}" \
    --quiet
fi

if [[ "${HAS_LEGACY_IMAGES}" == true ]]; then
  echo "==> Deleting legacy Omi-Pixel images from '${LEGACY_AR_REPO}/${SERVICE}' in ${REGION}..."
  gcloud artifacts packages delete "${SERVICE}" \
    --repository="${LEGACY_AR_REPO}" \
    --location="${REGION}" \
    --project="${PROJECT_ID}" \
    --quiet
fi

if [[ ${#FOUND_ROLES[@]} -gt 0 ]]; then
  for role in "${FOUND_ROLES[@]}"; do
    echo "==> Removing IAM binding '${role}' from 'serviceAccount:${SA_EMAIL}'..."
    gcloud projects remove-iam-policy-binding "${PROJECT_ID}" \
      --member="serviceAccount:${SA_EMAIL}" \
      --role="${role}" \
      --quiet >/dev/null
  done
fi

if [[ "${HAS_SA}" == true ]]; then
  echo "==> Deleting Service Account '${SA_EMAIL}'..."
  gcloud iam service-accounts delete "${SA_EMAIL}" \
    --project="${PROJECT_ID}" \
    --quiet
fi

if [[ "${DELETE_DATA}" == true ]]; then
  if [[ "${HAS_FIRESTORE}" == true ]]; then
    if [[ "${DATABASE}" == "(default)" ]]; then
      echo "Warning: Refusing to delete the '(default)' Firestore database automatically."
    else
      echo "==> Deleting Firestore database '${DATABASE}'..."
      gcloud firestore databases delete \
        --database="${DATABASE}" \
        --project="${PROJECT_ID}" \
        --quiet
    fi
  fi

  if [[ "${HAS_BUCKET}" == true ]]; then
    echo "==> Deleting GCS audio bucket 'gs://${BUCKET}' and its contents..."
    gcloud storage rm --recursive "gs://${BUCKET}" --project="${PROJECT_ID}"
  fi
else
  if [[ "${HAS_FIRESTORE}" == true || "${HAS_BUCKET}" == true ]]; then
    echo "==> Preserved Firestore database '${DATABASE}' and GCS bucket 'gs://${BUCKET}' (pass --delete-data to remove them)."
  fi
fi

echo ""
echo "==> Teardown complete for project '${PROJECT_ID}'. Shared GCP APIs were left enabled."
