#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT_DIR="${ROOT_DIR}/build"
VERSION_FILE="${ROOT_DIR}/VERSION"
RELEASE_REPO="${RELEASE_REPO:-}"

usage() {
	cat <<EOF
Usage: $(basename "$0") [tag] [--force]

Example:
  $(basename "$0")
  $(basename "$0") v1.0.0
  $(basename "$0") v1.0.0 --force

Options:
  --force        Build lại và ghi đè assets nếu release đã tồn tại

Environment:
  RELEASE_REPO   Target GitHub repo (mặc định tự đọc từ repo hiện tại)
EOF
}

TAG=""
FORCE=0
while [[ $# -gt 0 ]]; do
	case "$1" in
		-h|--help)
			usage
			exit 0
			;;
		--force)
			FORCE=1
			shift
			;;
		-*)
			echo "Tham số không hợp lệ: $1" >&2
			usage >&2
			exit 1
			;;
		*)
			if [[ -n "${TAG}" ]]; then
				echo "Thừa tham số: $1" >&2
				usage >&2
				exit 1
			fi
			TAG="$1"
			shift
			;;
	esac
done

FILE_VERSION=""
if [[ -f "${VERSION_FILE}" ]]; then
	FILE_VERSION="$(tr -d '[:space:]' < "${VERSION_FILE}")"
fi

if [[ -z "${TAG}" ]]; then
	if [[ -z "${FILE_VERSION}" ]]; then
		echo "Không tìm thấy phiên bản trong ${VERSION_FILE} và chưa truyền <tag>." >&2
		usage >&2
		exit 1
	fi
	TAG="${FILE_VERSION}"
elif [[ -n "${FILE_VERSION}" && "${TAG}" != "${FILE_VERSION}" ]]; then
	echo "TAG (${TAG}) khác file VERSION (${FILE_VERSION}). Vui lòng đồng bộ trước khi release." >&2
	exit 1
fi

for cmd in git gh; do
	if ! command -v "${cmd}" >/dev/null 2>&1; then
		echo "Thiếu ${cmd}. Vui lòng cài đặt trước khi release." >&2
		exit 1
	fi
done

if ! gh auth status >/dev/null 2>&1; then
	echo "Chưa đăng nhập GitHub CLI. Chạy: gh auth login" >&2
	exit 1
fi

if [[ -z "${RELEASE_REPO}" ]]; then
	RELEASE_REPO="$(gh repo view --json nameWithOwner -q .nameWithOwner 2>/dev/null || true)"
fi
if [[ -z "${RELEASE_REPO}" ]]; then
	echo "Không xác định được GitHub repo hiện tại. Truyền RELEASE_REPO=owner/repo." >&2
	exit 1
fi

if ! git -C "${ROOT_DIR}" rev-parse --verify HEAD >/dev/null 2>&1; then
	echo "Repo chưa có commit nào. Hãy commit và push trước khi release." >&2
	exit 1
fi

if [[ -n "$(git -C "${ROOT_DIR}" status --porcelain)" ]]; then
	echo "Working tree đang có thay đổi chưa commit. Hãy commit hoặc stash trước khi release." >&2
	exit 1
fi

if ! git -C "${ROOT_DIR}" rev-parse --abbrev-ref --symbolic-full-name @{u} >/dev/null 2>&1; then
	echo "Branch hiện tại chưa có upstream remote. Hãy push với -u trước khi release." >&2
	exit 1
fi

git -C "${ROOT_DIR}" fetch --quiet
LOCAL_HEAD="$(git -C "${ROOT_DIR}" rev-parse HEAD)"
REMOTE_HEAD="$(git -C "${ROOT_DIR}" rev-parse @{u})"
if [[ "${LOCAL_HEAD}" != "${REMOTE_HEAD}" ]]; then
	echo "Local HEAD chưa đồng bộ với upstream remote. Hãy pull/push trước khi release." >&2
	exit 1
fi

RELEASE_EXISTS=0
if gh release view "${TAG}" --repo "${RELEASE_REPO}" >/dev/null 2>&1; then
	RELEASE_EXISTS=1
fi

if [[ "${RELEASE_EXISTS}" -eq 1 && "${FORCE}" -eq 0 ]]; then
	echo "==> Release ${TAG} đã tồn tại trên ${RELEASE_REPO}, bỏ qua (dùng --force để ghi đè)."
	exit 0
fi

if [[ "${RELEASE_EXISTS}" -eq 1 && "${FORCE}" -eq 1 ]]; then
	echo "==> Release ${TAG} đã tồn tại trên ${RELEASE_REPO}, đang chạy với --force nên sẽ build lại và ghi đè assets."
fi

echo "==> Kiểm tra Go (go vet & go test)..."
(cd "${ROOT_DIR}" && go vet ./... && go test ./...)

echo "==> Kiểm tra Web (lint & typecheck)..."
(
	cd "${ROOT_DIR}/web"
	if [[ ! -d node_modules ]]; then
		npm ci --no-audit --no-fund
	fi
	npm run lint && npm run typecheck
)

echo "==> Dọn thư mục build/ và build tất cả kiến trúc..."
rm -f "${OUT_DIR}"/aenode-* "${OUT_DIR}/checksums.txt"
VERSION="${TAG}" "${ROOT_DIR}/build.sh" all

echo "==> Tạo checksums.txt..."
cp "${OUT_DIR}/.env.example" "${OUT_DIR}/env.example"
(
	cd "${OUT_DIR}"
	shasum -a 256 aenode-* env.example > checksums.txt
)

ASSETS=(
	"${OUT_DIR}"/aenode-*
	"${OUT_DIR}/env.example"
	"${OUT_DIR}/checksums.txt"
)

if [[ "${RELEASE_EXISTS}" -eq 1 ]]; then
	echo "==> Cập nhật assets cho release ${TAG} trên ${RELEASE_REPO}..."
	gh release upload "${TAG}" "${ASSETS[@]}" --repo "${RELEASE_REPO}" --clobber
else
	echo "==> Tạo release ${TAG} trên ${RELEASE_REPO}..."
	gh release create "${TAG}" "${ASSETS[@]}" \
		--repo "${RELEASE_REPO}" \
		--title "${TAG}" \
		--generate-notes \
		--target "${LOCAL_HEAD}"
fi

echo "==> Hoàn tất release ${TAG}: https://github.com/${RELEASE_REPO}/releases/tag/${TAG}"
