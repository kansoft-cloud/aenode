#!/usr/bin/env bash
set -euo pipefail

REPO="${AE_REPO:-kansoft-cloud/aenode}"
INSTALL_DIR="${AE_INSTALL_DIR:-$(pwd)/aenode}"
VERSION="${AE_VERSION:-latest}"

detect_platform() {
	local os arch
	os="$(uname -s)"
	arch="$(uname -m)"

	case "${os}" in
		Darwin) os="darwin" ;;
		Linux)  os="linux" ;;
		*)
			echo "Hệ điều hành không hỗ trợ: ${os}" >&2
			exit 1
			;;
	esac

	case "${arch}" in
		x86_64|amd64)  arch="amd64" ;;
		arm64|aarch64) arch="arm64" ;;
		armv7l|armv6l) arch="arm" ;;
		*)
			echo "Kiến trúc CPU không hỗ trợ: ${arch}" >&2
			exit 1
			;;
	esac

	ASSET_NAME="aenode-${os}-${arch}"
	TARGET_OS="${os}"
}

download_url_for() {
	local file="$1"
	if [[ "${VERSION}" == "latest" ]]; then
		echo "https://github.com/${REPO}/releases/latest/download/${file}"
	else
		echo "https://github.com/${REPO}/releases/download/${VERSION}/${file}"
	fi
}

verify_checksum() {
	local tmp_dir="$1"
	local file="$2"
	local expected actual

	expected="$(awk -v name="${file}" '$2 == name { print $1 }' "${tmp_dir}/checksums.txt")"
	if [[ -z "${expected}" ]]; then
		echo "Không tìm thấy checksum cho ${file}" >&2
		exit 1
	fi

	if command -v sha256sum >/dev/null 2>&1; then
		actual="$(sha256sum "${tmp_dir}/${file}" | awk '{ print $1 }')"
	elif command -v shasum >/dev/null 2>&1; then
		actual="$(shasum -a 256 "${tmp_dir}/${file}" | awk '{ print $1 }')"
	else
		echo "Cảnh báo: không có sha256sum/shasum, bỏ qua kiểm tra checksum."
		return 0
	fi

	if [[ "${expected}" != "${actual}" ]]; then
		echo "Checksum không khớp cho ${file}!" >&2
		exit 1
	fi
}

main() {
	if ! command -v curl >/dev/null 2>&1; then
		echo "Thiếu curl. Vui lòng cài curl trước." >&2
		exit 1
	fi

	detect_platform

	local tmp_dir
	TMP_DIR="$(mktemp -d)"
	tmp_dir="${TMP_DIR}"
	trap '[[ -n "${TMP_DIR:-}" ]] && rm -rf "${TMP_DIR}"' EXIT

	echo "==> Tải ${ASSET_NAME} (${VERSION}) từ ${REPO}..."
	curl -fL --progress-bar "$(download_url_for "${ASSET_NAME}")" -o "${tmp_dir}/${ASSET_NAME}"
	curl -fsSL "$(download_url_for "env.example")" -o "${tmp_dir}/env.example"
	curl -fsSL "$(download_url_for "checksums.txt")" -o "${tmp_dir}/checksums.txt"

	verify_checksum "${tmp_dir}" "${ASSET_NAME}"
	verify_checksum "${tmp_dir}" "env.example"

	mkdir -p "${INSTALL_DIR}"
	mv "${tmp_dir}/${ASSET_NAME}" "${INSTALL_DIR}/aenode"
	chmod +x "${INSTALL_DIR}/aenode"

	if [[ "${TARGET_OS}" == "darwin" ]] && command -v xattr >/dev/null 2>&1; then
		xattr -d com.apple.quarantine "${INSTALL_DIR}/aenode" >/dev/null 2>&1 || true
	fi

	cp "${tmp_dir}/env.example" "${INSTALL_DIR}/env.example"
	if [[ ! -f "${INSTALL_DIR}/.env" ]]; then
		cp "${INSTALL_DIR}/env.example" "${INSTALL_DIR}/.env"
		echo "==> Đã tạo ${INSTALL_DIR}/.env từ env.example"
	else
		echo "==> Giữ nguyên ${INSTALL_DIR}/.env hiện có"
	fi

	local linked=0
	if [[ -d "/usr/local/bin" && -w "/usr/local/bin" ]]; then
		ln -sf "${INSTALL_DIR}/aenode" "/usr/local/bin/aenode"
		linked=1
	elif command -v sudo >/dev/null 2>&1 && [[ -r /dev/tty ]]; then
		echo "==> Tạo symlink /usr/local/bin/aenode (cần quyền sudo)..."
		if sudo -p "Nhập mật khẩu để tạo /usr/local/bin/aenode: " ln -sf "${INSTALL_DIR}/aenode" "/usr/local/bin/aenode" </dev/tty; then
			linked=1
		fi
	fi

	if [[ "${linked}" -eq 0 ]]; then
		local profile=""
		if [[ -f "$HOME/.zshrc" || "${SHELL:-}" == *"zsh"* ]]; then
			profile="$HOME/.zshrc"
		elif [[ -f "$HOME/.bashrc" ]]; then
			profile="$HOME/.bashrc"
		elif [[ -f "$HOME/.profile" ]]; then
			profile="$HOME/.profile"
		fi
		if [[ -n "${profile}" ]] && ! grep -qF "export PATH=\"${INSTALL_DIR}:\$PATH\"" "${profile}" 2>/dev/null; then
			{
				echo ""
				echo "# aenode"
				echo "export PATH=\"${INSTALL_DIR}:\$PATH\""
			} >> "${profile}"
			echo "==> Đã thêm ${INSTALL_DIR} vào ${profile}"
		fi
	fi

	echo ""
	echo "Cài đặt hoàn tất tại: ${INSTALL_DIR}"
	if [[ "${linked}" -eq 1 ]]; then
		echo "Chạy trực tiếp: aenode"
		echo "Chạy service:   aenode start | stop | restart | status | uninstall"
	else
		echo "Chạy trực tiếp: ${INSTALL_DIR}/aenode (hoặc mở terminal mới rồi gõ: aenode)"
		echo "Chạy service:   ${INSTALL_DIR}/aenode start"
	fi
	echo "Truy cập giao diện tại: http://ae.local:8080"
}

main "$@"
