#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT_DIR="${ROOT_DIR}/build"

TARGETS=(
	"darwin/arm64"
	"darwin/amd64"
	"linux/amd64"
	"linux/arm64"
	"linux/arm"
	"windows/amd64"
)

usage() {
	cat <<EOF
Usage: $(basename "$0") [target|all]

Targets:
  darwin/arm64   macOS Apple Silicon
  darwin/amd64   macOS Intel
  linux/amd64    Linux x86_64
  linux/arm64    Linux ARM64 (Raspberry Pi 4/5)
  linux/arm      Linux ARMv7 (GOARM=7)
  windows/amd64  Windows x86_64 (.exe)
  all            Build all targets

Run without arguments for interactive selection.
EOF
}

build_target() {
	local target="$1"
	local os="${target%/*}"
	local arch="${target#*/}"
	local out_name="aenode-${os}-${arch}"
	local goarm=""

	if [[ "${os}" == "windows" ]]; then
		out_name="${out_name}.exe"
	fi
	if [[ "${arch}" == "arm" ]]; then
		goarm="7"
	fi

	mkdir -p "${OUT_DIR}"
	cp "${ROOT_DIR}/.env.example" "${OUT_DIR}/.env.example"
	echo "Building ${target} -> build/${out_name}"

	(
		cd "${ROOT_DIR}"
		CGO_ENABLED=0 GOOS="${os}" GOARCH="${arch}" GOARM="${goarm}" \
			go build -trimpath -ldflags="-s -w" -o "${OUT_DIR}/${out_name}" ./cmd/server
	)
}

build_web() {
	echo "Building web..."
	(
		cd "${ROOT_DIR}/web"
		npm ci --no-audit --no-fund
		npm run build
	)
}

build_all() {
	build_web
	for target in "${TARGETS[@]}"; do
		build_target "${target}"
	done
	echo "Done. Outputs in ${OUT_DIR}:"
	ls -lh "${OUT_DIR}"
}

is_valid_target() {
	local candidate="$1"
	for target in "${TARGETS[@]}"; do
		if [[ "${target}" == "${candidate}" ]]; then
			return 0
		fi
	done
	return 1
}

select_interactive() {
	echo "Chọn kiến trúc cần build cho aenode:"
	echo "  1) darwin/arm64   (macOS Apple Silicon)"
	echo "  2) darwin/amd64   (macOS Intel)"
	echo "  3) linux/amd64    (Linux x86_64)"
	echo "  4) linux/arm64    (Linux ARM64)"
	echo "  5) linux/arm      (Linux ARMv7)"
	echo "  6) windows/amd64  (Windows x86_64)"
	echo "  7) all            (Tất cả)"

	local choice
	read -r -p "Nhập số [1-7]: " choice

	case "${choice}" in
		1) build_web && build_target "darwin/arm64" ;;
		2) build_web && build_target "darwin/amd64" ;;
		3) build_web && build_target "linux/amd64" ;;
		4) build_web && build_target "linux/arm64" ;;
		5) build_web && build_target "linux/arm" ;;
		6) build_web && build_target "windows/amd64" ;;
		7) build_all ;;
		*)
			echo "Lựa chọn không hợp lệ: ${choice}" >&2
			exit 1
			;;
	esac
}

main() {
	if [[ $# -eq 0 ]]; then
		select_interactive
		exit 0
	fi

	case "$1" in
		-h|--help)
			usage
			;;
		all)
			build_all
			;;
		*)
			if is_valid_target "$1"; then
				build_web
				build_target "$1"
			else
				echo "Target không hỗ trợ: $1" >&2
				usage >&2
				exit 1
			fi
			;;
	esac
}

main "$@"
