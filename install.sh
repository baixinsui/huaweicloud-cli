#!/usr/bin/env bash
# 安装华为云命令行工具。
# Release 标签格式为 vA.B.C。
# 资产名格式为 huaweicloud-cli-<version>-<os>-<arch>.tar.gz，版本号取自 tag（去掉前缀 v）。
set -euo pipefail

export LC_ALL=C

GITHUB_OWNER="huaweicloud"
GITHUB_REPO="huaweicloud-cli"
INSTALL_DIR="${HCLOUD_INSTALL_DIR:-/usr/local/bin}"
BIN_NAME="hcloud"
TAG_PATTERN='^v[0-9]+\.[0-9]+\.[0-9]+$'
CURL_MAX_TIME=900
staged_binary=""
install_as_root=0

say() {
  printf '==> %s\n' "$*"
}

abort() {
  local first=1
  local line
  for line in "$@"; do
    if [[ "$first" -eq 1 ]]; then
      printf 'Error: %s\n' "$line" >&2
      first=0
    else
      printf '%s\n' "$line" >&2
    fi
  done
  exit 1
}

cleanup_install() {
  local status=$?
  # 旧版 bash 会在命令替换的子 shell 里执行 EXIT 陷阱。子 shell 退出时不能删掉主流程的临时目录。
  if [[ "${BASH_SUBSHELL:-0}" -ne 0 ]]; then
    exit "$status"
  fi
  if [[ -n "${workdir:-}" ]]; then
    rm -rf -- "$workdir" || true
  fi
  if [[ -n "${staged_binary:-}" ]]; then
    if [[ "${install_as_root:-0}" -eq 1 ]]; then
      sudo rm -f -- "$staged_binary" 2>/dev/null || true
    else
      rm -f -- "$staged_binary" 2>/dev/null || true
    fi
  fi
  exit "$status"
}

make_temp_dir() {
  mktemp -d "${TMPDIR:-/tmp}/hcloud.XXXXXX"
}

make_temp_file() {
  mktemp "${TMPDIR:-/tmp}/hcloud.XXXXXX"
}

require_cmd() {
  local cmd=$1
  local hint=$2
  if ! command -v "$cmd" >/dev/null 2>&1; then
    abort "$hint"
  fi
}

curl_common() {
  curl -fsSL --connect-timeout 30 --max-time "$CURL_MAX_TIME" --retry 3 --retry-delay 1 "$@" || return $?
}

run_or_abort() {
  local message=$1
  shift
  local err
  if ! err=$("$@" 2>&1); then
    if [[ -n "$err" ]]; then
      abort "$message" "$err"
    fi
    abort "$message"
  fi
}

download() {
  local url=$1
  local dest=$2
  local name err
  name=$(basename -- "$url")
  say "Downloading ${url}"
  if ! err=$(curl_common -o "$dest" "$url" 2>&1); then
    rm -f -- "$dest"
    if [[ -n "$err" ]]; then
      abort "failed to download ${name}." "$err"
    fi
    abort "failed to download ${name}."
  fi
  if [[ ! -s "$dest" ]]; then
    rm -f -- "$dest"
    abort "downloaded file is empty: ${name}."
  fi
}

file_sha256() {
  local path=$1
  local sum
  if command -v sha256sum >/dev/null 2>&1; then
    sum=$(sha256sum "$path" | awk '{ print $1 }') || abort "failed to calculate SHA256 for $(basename -- "$path")."
  elif command -v shasum >/dev/null 2>&1; then
    sum=$(shasum -a 256 "$path" | awk '{ print $1 }') || abort "failed to calculate SHA256 for $(basename -- "$path")."
  else
    abort "sha256sum or shasum is required."
  fi
  printf '%s' "$sum" | tr '[:upper:]' '[:lower:]'
}

resolve_latest_tag() {
  local url effective tag err err_file expected_prefix
  url="https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}/releases/latest"
  err_file=$(make_temp_file) || abort "mktemp is required."
  if ! effective=$(curl_common -o /dev/null -w '%{url_effective}' "$url" 2>"$err_file"); then
    err=$(cat "$err_file" 2>/dev/null || true)
    rm -f -- "$err_file"
    if [[ -n "$err" ]]; then
      abort "failed to query the latest release." "$err"
    fi
    abort "failed to query the latest release."
  fi
  rm -f -- "$err_file"
  # 跟随 /releases/latest 跳转，最终 URL 必须仍是本仓库的 .../releases/tag/vA.B.C。
  effective=${effective%%[\?#]*}
  effective=${effective%/}
  expected_prefix="https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}/releases/tag/"
  case "$effective" in
    "$expected_prefix"*) ;;
    *)
      abort "failed to query the latest release." "unexpected redirect: ${effective:-<empty>}."
      ;;
  esac
  tag=${effective#"$expected_prefix"}
  if [[ "$tag" == */* || ! "$tag" =~ $TAG_PATTERN ]]; then
    abort "invalid latest release tag: ${tag:-<empty>}." "A tag must look like vA.B.C (e.g. v1.0.0)."
  fi
  printf '%s' "$tag"
}

expected_sha256() {
  local path=$1
  local name=$2
  local line hash file
  while IFS= read -r line || [[ -n "$line" ]]; do
    line=${line%$'\r'}
    line=${line#"${line%%[![:space:]]*}"}
    [[ -z "$line" || "$line" == \#* ]] && continue
    hash=$(printf '%s' "$line" | awk '{ print tolower($1) }')
    file=$(printf '%s' "$line" | awk '{ print $2 }')
    file=${file#\*}
    if [[ "$hash" =~ ^[0-9a-f]{64}$ && "$file" == "$name" ]]; then
      printf '%s' "$hash"
      return 0
    fi
  done <"$path"
  return 1
}

verify_archive() {
  local archive_path=$1
  local checksum_path=$2
  local name=$3
  local expected actual
  if ! expected=$(expected_sha256 "$checksum_path" "$name"); then
    abort "${name}.sha256 does not contain a SHA256 for ${name}."
  fi
  actual=$(file_sha256 "$archive_path")
  if [[ "$actual" != "$expected" ]]; then
    abort "SHA256 mismatch for ${name}." "expected: ${expected}" "actual:   ${actual}"
  fi
}

reject_unsafe_paths() {
  local archive_path=$1
  local list=$2
  local err detail entry part rest
  if ! err=$(tar -tzf "$archive_path" 2>&1 >"$list"); then
    detail=$(printf '%s\n' "$err" | sed -n '/[^[:space:]]/p' | head -n 1)
    if [[ -n "$detail" ]]; then
      abort "failed to read $(basename -- "$archive_path")." "$detail"
    fi
    abort "failed to read $(basename -- "$archive_path")."
  fi
  while IFS= read -r entry || [[ -n "$entry" ]]; do
    entry=${entry%$'\r'}
    [[ -z "$entry" ]] && continue
    case "$entry" in
      /*)
        abort "archive contains an unsafe path: ${entry}."
        ;;
    esac
    rest=$entry
    while [[ "$rest" == */* ]]; do
      part=${rest%%/*}
      if [[ "$part" == ".." ]]; then
        abort "archive contains an unsafe path: ${entry}."
      fi
      rest=${rest#*/}
    done
    if [[ "$rest" == ".." ]]; then
      abort "archive contains an unsafe path: ${entry}."
    fi
  done <"$list"
}

run_as() {
  local as_root=$1
  shift
  if [[ "$as_root" -eq 1 ]]; then
    sudo "$@"
  else
    "$@"
  fi
}

path_is_real_dir() {
  local as_root=$1
  local path=$2
  run_as "$as_root" test -d "$path" && ! run_as "$as_root" test -L "$path"
}

path_is_dir_link() {
  local as_root=$1
  local path=$2
  run_as "$as_root" test -L "$path" && run_as "$as_root" test -d "$path"
}

discard_staged_binary() {
  local as_root=$1
  local staged=$2
  run_as "$as_root" rm -f -- "$staged" 2>/dev/null || true
}

run_install_step() {
  local as_root=$1
  local staged=$2
  local message=$3
  shift 3
  local err
  if ! err=$(run_as "$as_root" "$@" 2>&1); then
    discard_staged_binary "$as_root" "$staged"
    if [[ -n "$err" ]]; then
      abort "$message" "$err"
    fi
    abort "$message"
  fi
}

place_binary() {
  local src=$1
  local dest="${INSTALL_DIR}/${BIN_NAME}"
  local staged="${INSTALL_DIR}/.${BIN_NAME}.install-tmp.$$"
  local use_sudo=0
  local probe parent

  probe=$INSTALL_DIR
  while true; do
    if [[ -d "$probe" ]]; then
      if [[ ! -w "$probe" ]]; then
        use_sudo=1
      fi
      break
    fi
    if [[ -e "$probe" ]]; then
      abort "${probe} exists and is not a directory."
    fi
    parent=$(dirname -- "$probe")
    if [[ "$parent" == "$probe" ]]; then
      abort "cannot create ${INSTALL_DIR}."
    fi
    probe=$parent
  done

  if [[ "$use_sudo" -eq 1 ]]; then
    if ! command -v sudo >/dev/null 2>&1; then
      abort "sudo is required to write to ${INSTALL_DIR}."
    fi
    say "sudo is required to write to ${INSTALL_DIR}"
    # 先校验一次凭据，避免后续步骤把密码提示吃进错误输出。
    if ! sudo -v; then
      abort "sudo is required to write to ${INSTALL_DIR}."
    fi
  fi

  # 安装目录对当前用户不可进入时，仍用与写入相同的身份判断目标，避免把文件移进目录符号链接。
  if path_is_real_dir "$use_sudo" "$dest"; then
    abort "${dest} exists and is a directory."
  fi

  say "Installing ${BIN_NAME} to ${dest}"
  if run_as "$use_sudo" test -e "$dest" || run_as "$use_sudo" test -L "$dest"; then
    say "Replacing the existing ${BIN_NAME} executable"
  fi

  # 先写到同目录临时文件再改名，避免覆盖正在运行的二进制，也不跟随已有符号链接写进目标。
  staged_binary=$staged
  install_as_root=$use_sudo
  run_install_step "$use_sudo" "$staged" "failed to create ${INSTALL_DIR}." mkdir -p "$INSTALL_DIR"
  run_install_step "$use_sudo" "$staged" "failed to install ${dest}." cp "$src" "$staged"
  run_install_step "$use_sudo" "$staged" "failed to set permissions on ${dest}." chmod 755 "$staged"
  if path_is_dir_link "$use_sudo" "$dest"; then
    run_install_step "$use_sudo" "$staged" "failed to replace ${dest}." rm -f -- "$dest"
  fi
  run_install_step "$use_sudo" "$staged" "failed to install ${dest}." mv -f "$staged" "$dest"
  staged_binary=""
}

normalize_install_dir() {
  while [[ "$INSTALL_DIR" == */ ]]; do
    INSTALL_DIR=${INSTALL_DIR%/}
  done
  if [[ -z "$INSTALL_DIR" || "$INSTALL_DIR" == "/" ]]; then
    abort "HCLOUD_INSTALL_DIR must be a directory other than /."
  fi
}

if [[ $# -ne 0 ]]; then
  abort "this script installs the latest release and accepts no arguments."
fi

normalize_install_dir

case "$(uname -s)" in
  Linux) OS="linux" ;;
  Darwin) OS="darwin" ;;
  MINGW*|MSYS*|CYGWIN*)
    abort "On Windows, download huaweicloud-cli-<version>-windows-amd64.zip and huaweicloud-cli-<version>-windows-amd64.zip.sha256 from the release."
    ;;
  *)
    abort "this script supports Linux and macOS only."
    ;;
esac

machine=$(uname -m)
case "$machine" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) abort "only amd64 and arm64 are supported, found: ${machine}." ;;
esac

require_cmd curl "curl is required."
require_cmd tar "tar is required."

workdir=$(make_temp_dir) || abort "mktemp is required."
trap cleanup_install EXIT

say "Resolving latest release"
TAG_NAME=$(resolve_latest_tag) || exit 1
VERSION=${TAG_NAME#v}

archive="huaweicloud-cli-${VERSION}-${OS}-${ARCH}.tar.gz"
release_root="https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}/releases/download/${TAG_NAME}"

say "Installing Huawei Cloud CLI ${VERSION} (${OS}/${ARCH})"

download "${release_root}/${archive}" "${workdir}/${archive}"
download "${release_root}/${archive}.sha256" "${workdir}/${archive}.sha256"

say "Verifying checksum"
verify_archive "${workdir}/${archive}" "${workdir}/${archive}.sha256" "$archive"

say "Extracting ${archive}"
reject_unsafe_paths "${workdir}/${archive}" "${workdir}/archive-files"
extract_dir="${workdir}/extract"
run_or_abort "failed to create ${extract_dir}." mkdir -p -- "$extract_dir"
run_or_abort "failed to extract ${archive}." tar -xzf "${workdir}/${archive}" -C "$extract_dir" "$BIN_NAME"
if [[ -L "${extract_dir}/${BIN_NAME}" ]]; then
  abort "archive contains an unsafe path: ${BIN_NAME}."
fi
if [[ ! -f "${extract_dir}/${BIN_NAME}" || ! -s "${extract_dir}/${BIN_NAME}" ]]; then
  abort "archive has no top-level ${BIN_NAME} executable."
fi

place_binary "${extract_dir}/${BIN_NAME}"
say "Successfully installed Huawei Cloud CLI ${VERSION} to ${INSTALL_DIR}/${BIN_NAME}"
