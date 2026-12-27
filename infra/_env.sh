#!/usr/bin/env bash
# Shared safe .env loader for omi-pixel infra scripts and Makefile.
#
# Usage (sourced by infra/*.sh):
#   source "${SCRIPT_DIR}/_env.sh"
#   load_env_file "${ENV_FILE}"
#
# Usage (invoked by Makefile):
#   bash infra/_env.sh --make <env-file>
#
# Parses KEY=VALUE lines without executing bash `source` or `eval`:
#   - Handles unquoted special characters such as FIRESTORE_DATABASE=(default) and `#` in values
#   - Prevents command substitution ($(...), backticks) from ever executing
#   - Strips matching surrounding single or double quotes
#   - Skips blank lines and `#` comment lines (and optional leading `export `)
#   - Preserves already-set caller environment variables while letting later
#     lines in the same .env file override earlier lines in that file

_omi_env_parse_line() {
  local _omi_line="${1%$'\r'}"
  local _omi_trimmed="${_omi_line#"${_omi_line%%[![:blank:]]*}"}"

  _OMI_PARSED_KEY=""
  _OMI_PARSED_VAL=""

  if [[ -z "${_omi_trimmed}" || "${_omi_trimmed}" == \#* ]]; then
    return 1
  fi

  if [[ "${_omi_trimmed}" == export[[:blank:]]* ]]; then
    _omi_trimmed="${_omi_trimmed#export}"
    _omi_trimmed="${_omi_trimmed#"${_omi_trimmed%%[![:blank:]]*}"}"
  fi

  if [[ "${_omi_trimmed}" != *=* ]]; then
    return 1
  fi

  local _omi_key="${_omi_trimmed%%=*}"
  local _omi_val="${_omi_trimmed#*=}"

  _omi_key="${_omi_key%"${_omi_key##*[![:blank:]]}"}"
  if [[ ! "${_omi_key}" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]]; then
    return 1
  fi

  _omi_val="${_omi_val#"${_omi_val%%[![:blank:]]*}"}"
  _omi_val="${_omi_val%"${_omi_val##*[![:blank:]]}"}"

  if [[ ${#_omi_val} -ge 2 ]]; then
    local _omi_first="${_omi_val:0:1}"
    local _omi_last="${_omi_val:${#_omi_val}-1:1}"
    if [[ ( "${_omi_first}" == '"' && "${_omi_last}" == '"' ) || ( "${_omi_first}" == "'" && "${_omi_last}" == "'" ) ]]; then
      _omi_val="${_omi_val:1:${#_omi_val}-2}"
    fi
  fi

  _OMI_PARSED_KEY="${_omi_key}"
  _OMI_PARSED_VAL="${_omi_val}"
  return 0
}

load_env_file() {
  local _omi_env_file="${1:-}"
  if [[ -z "${_omi_env_file}" || ! -f "${_omi_env_file}" ]]; then
    return 1
  fi

  local _omi_env_line=""
  local _omi_env_loaded=" "
  local _OMI_PARSED_KEY=""
  local _OMI_PARSED_VAL=""

  while IFS= read -r _omi_env_line || [[ -n "${_omi_env_line}" ]]; do
    if ! _omi_env_parse_line "${_omi_env_line}"; then
      continue
    fi

    # Preserve caller-provided environment variables, while allowing later
    # lines in the same .env file to override earlier lines in that file.
    if [[ -n "${!_OMI_PARSED_KEY+x}" && "${_omi_env_loaded}" != *" ${_OMI_PARSED_KEY} "* ]]; then
      continue
    fi

    export "${_OMI_PARSED_KEY}=${_OMI_PARSED_VAL}"
    _omi_env_loaded="${_omi_env_loaded}${_OMI_PARSED_KEY} "
  done < "${_omi_env_file}"

  return 0
}

_omi_env_emit_make() {
  local _omi_env_file="${1:-}"
  if [[ -z "${_omi_env_file}" || ! -f "${_omi_env_file}" ]]; then
    return 0
  fi

  local _omi_env_line=""
  local _OMI_PARSED_KEY=""
  local _OMI_PARSED_VAL=""
  local _omi_keys=()
  local _omi_vals=()
  local _omi_i=0
  local _omi_found=0

  while IFS= read -r _omi_env_line || [[ -n "${_omi_env_line}" ]]; do
    if ! _omi_env_parse_line "${_omi_env_line}"; then
      continue
    fi

    _omi_found=0
    _omi_i=0
    while [[ ${_omi_i} -lt ${#_omi_keys[@]} ]]; do
      if [[ "${_omi_keys[_omi_i]}" == "${_OMI_PARSED_KEY}" ]]; then
        _omi_vals[_omi_i]="${_OMI_PARSED_VAL}"
        _omi_found=1
        break
      fi
      _omi_i=$((_omi_i + 1))
    done

    if [[ ${_omi_found} -eq 0 ]]; then
      _omi_keys[${#_omi_keys[@]}]="${_OMI_PARSED_KEY}"
      _omi_vals[${#_omi_vals[@]}]="${_OMI_PARSED_VAL}"
    fi
  done < "${_omi_env_file}"

  local _omi_dollar='$'
  local _omi_ddollar='$$'
  local _omi_hash='#'
  # shellcheck disable=SC2016
  local _omi_mhash='$(_OMI_HASH)'
  local _omi_k=""
  local _omi_v=""

  _omi_i=0
  while [[ ${_omi_i} -lt ${#_omi_keys[@]} ]]; do
    _omi_k="${_omi_keys[_omi_i]}"
    _omi_v="${_omi_vals[_omi_i]}"
    _omi_v="${_omi_v//"${_omi_dollar}"/${_omi_ddollar}}"
    _omi_v="${_omi_v//"${_omi_hash}"/${_omi_mhash}}"
    # shellcheck disable=SC2016
    printf 'ifeq ($(origin %s),undefined)\036%s := $(_OMI_EMPTY)%s$(_OMI_EMPTY)\036endif\036' \
      "${_omi_k}" "${_omi_k}" "${_omi_v}"
    _omi_i=$((_omi_i + 1))
  done

  return 0
}

if [[ "${BASH_SOURCE[0]:-}" == "${0:-}" ]]; then
  set -euo pipefail
  if [[ "${1:-}" == "--make" && $# -eq 2 ]]; then
    _omi_env_emit_make "$2"
  else
    echo "Usage: $0 --make <env-file>" >&2
    exit 2
  fi
fi
