#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT_DIR="${ROOT_DIR}/build"
VERSION_FILE="${ROOT_DIR}/VERSION"
WEB_DEPS_INSTALLED=0

resolve_version() {
	if [[ -n "${VERSION:-}" ]]; then
		printf '%s\n' "${VERSION}"
		return
	fi
	if [[ -f "${VERSION_FILE}" ]]; then
		local v
		v="$(tr -d '[:space:]' < "${VERSION_FILE}")"
		if [[ -n "${v}" ]]; then
			printf '%s\n' "${v}"
			return
		fi
	fi
	printf '%s\n' "dev"
}

VERSION="$(resolve_version)"
COMMIT="${COMMIT:-$(git -C "${ROOT_DIR}" rev-parse --short HEAD 2>/dev/null || true)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +"%Y-%m-%dT%H:%M:%SZ")}"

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
Usage: $(basename "$0") [check | target... | 1..7... | all]

Commands:
  check          Run Go (vet, test) and Web (lint, typecheck) checks

Targets (names or numbers, space-separated, e.g. '1', '2 3', 'all'):
  1 | darwin/arm64   macOS Apple Silicon
  2 | darwin/amd64   macOS Intel
  3 | linux/amd64    Linux x86_64
  4 | linux/arm64    Linux ARM64 (Raspberry Pi 4/5)
  5 | linux/arm      Linux ARMv7 (GOARM=7)
  6 | windows/amd64  Windows x86_64 (.exe)
  7 | all            Build all targets

Run without arguments for interactive selection.
EOF
}

build_target() {
	local target="$1"
	local os="${target%/*}"
	local arch="${target#*/}"
	local ext=""
	local out_name=""
	local goarm=""

	if [[ "${os}" == "windows" ]]; then
		ext=".exe"
	fi
	out_name="aenode-${VERSION}-${os}-${arch}${ext}"
	if [[ "${arch}" == "arm" ]]; then
		goarm="7"
	fi

	mkdir -p "${OUT_DIR}"
	rm -f "${OUT_DIR}/aenode-${os}-${arch}${ext}" "${OUT_DIR}/aenode-"*"-${os}-${arch}${ext}"
	cp "${ROOT_DIR}/.env.example" "${OUT_DIR}/.env.example"
	echo "Building ${target} -> build/${out_name}"

	(
		cd "${ROOT_DIR}"
		local ldflags="-s -w -X github.com/kansoft-cloud/aenode/internal/version.Version=${VERSION} -X github.com/kansoft-cloud/aenode/internal/version.Commit=${COMMIT} -X github.com/kansoft-cloud/aenode/internal/version.BuildDate=${BUILD_DATE}"
		CGO_ENABLED=0 GOOS="${os}" GOARCH="${arch}" GOARM="${goarm}" \
			go build -trimpath -ldflags="${ldflags}" -o "${OUT_DIR}/${out_name}" ./cmd/server
	)
}

install_web_deps() {
	if [[ "${WEB_DEPS_INSTALLED}" -eq 0 ]]; then
		echo "Installing web dependencies..."
		(
			cd "${ROOT_DIR}/web"
			npm ci --no-audit --no-fund
		)
		WEB_DEPS_INSTALLED=1
	fi
}

check_go() {
	echo "Checking Go..."
	(
		cd "${ROOT_DIR}"
		go vet ./...
		go test ./...
	)
}

check_web() {
	install_web_deps
	echo "Checking web..."
	(
		cd "${ROOT_DIR}/web"
		npm run lint
		npm run typecheck
	)
}

run_checks() {
	check_go
	check_web
}

build_web() {
	install_web_deps
	echo "Building web..."
	(
		cd "${ROOT_DIR}/web"
		npm run build
	)
}

prepare_build() {
	run_checks
	build_web
}

resolve_target() {
	case "$1" in
		1) printf '%s\n' "darwin/arm64" ;;
		2) printf '%s\n' "darwin/amd64" ;;
		3) printf '%s\n' "linux/amd64" ;;
		4) printf '%s\n' "linux/arm64" ;;
		5) printf '%s\n' "linux/arm" ;;
		6) printf '%s\n' "windows/amd64" ;;
		7|all) printf '%s\n' "${TARGETS[@]}" ;;
		*)
			local target
			for target in "${TARGETS[@]}"; do
				if [[ "${target}" == "$1" ]]; then
					printf '%s\n' "${target}"
					return 0
				fi
			done
			return 1
			;;
	esac
}

build_targets() {
	local selected=()
	local arg resolved item existing dup

	for arg in "$@"; do
		if ! resolved="$(resolve_target "${arg}")"; then
			echo "Target không hỗ trợ: ${arg}" >&2
			usage >&2
			exit 1
		fi
		while IFS= read -r item; do
			dup=0
			for existing in "${selected[@]+"${selected[@]}"}"; do
				if [[ "${existing}" == "${item}" ]]; then
					dup=1
					break
				fi
			done
			if [[ "${dup}" -eq 0 ]]; then
				selected+=("${item}")
			fi
		done <<< "${resolved}"
	done

	prepare_build
	for item in "${selected[@]}"; do
		build_target "${item}"
	done
	echo "Done. Outputs in ${OUT_DIR}:"
	ls -lh "${OUT_DIR}"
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
	read -r -p "Nhập số [1-7] (có thể nhập nhiều số, vd: 2 3): " choice
	if [[ -z "${choice}" ]]; then
		echo "Lựa chọn không hợp lệ: ${choice}" >&2
		exit 1
	fi

	local choices=()
	read -r -a choices <<< "${choice}"
	build_targets "${choices[@]}"
}

main() {
	if [[ $# -eq 0 ]]; then
		select_interactive
		exit 0
	fi

	if [[ $# -eq 1 ]]; then
		case "$1" in
			-h|--help)
				usage
				exit 0
				;;
			check)
				run_checks
				exit 0
				;;
		esac
	fi

	build_targets "$@"
}

main "$@"
