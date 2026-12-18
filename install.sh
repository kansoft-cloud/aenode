#!/usr/bin/env bash
set -euo pipefail

REPO="${AE_REPO:-kansoft-cloud/aenode}"
VERSION="${AE_VERSION:-latest}"
FORCE="${AE_FORCE:-0}"
INSTALL_DIR=""
IS_UPDATE=0
RESOLVED_VERSION="${VERSION}"
TMP_DIR=""
STAGED_BIN=""
SHA256_WARNED=0

cleanup() {
	if [[ -n "${STAGED_BIN:-}" && -e "${STAGED_BIN}" ]]; then
		rm -f "${STAGED_BIN}"
	fi
	if [[ -n "${TMP_DIR:-}" && -d "${TMP_DIR}" ]]; then
		rm -rf "${TMP_DIR}"
	fi
}

resolve_path() {
	local target="$1"
	local link dir hops=0

	while [[ -L "${target}" ]]; do
		if [[ "${hops}" -ge 20 ]]; then
			return 1
		fi
		link="$(readlink "${target}")" || return 1
		if [[ "${link}" != /* ]]; then
			dir="$(dirname -- "${target}")"
			target="${dir}/${link}"
		else
			target="${link}"
		fi
		hops=$((hops + 1))
	done

	dir="$(cd -P -- "$(dirname -- "${target}")" 2>/dev/null && pwd -P)" || return 1
	printf '%s/%s\n' "${dir}" "$(basename -- "${target}")"
}

resolve_install_dir() {
	local resolved cmd_path

	if [[ -n "${AE_INSTALL_DIR:-}" ]]; then
		INSTALL_DIR="${AE_INSTALL_DIR%/}"
		[[ -z "${INSTALL_DIR}" ]] && INSTALL_DIR="/"
	elif [[ -f "$(pwd)/aenode" && -x "$(pwd)/aenode" ]]; then
		INSTALL_DIR="$(pwd)"
	elif [[ -L "/usr/local/bin/aenode" || -f "/usr/local/bin/aenode" ]]; then
		if resolved="$(resolve_path "/usr/local/bin/aenode" 2>/dev/null)" && [[ -f "${resolved}" && -x "${resolved}" ]]; then
			INSTALL_DIR="$(dirname -- "${resolved}")"
		fi
	fi

	if [[ -z "${INSTALL_DIR}" ]]; then
		cmd_path="$(command -v aenode 2>/dev/null || true)"
		if [[ -n "${cmd_path}" ]] && resolved="$(resolve_path "${cmd_path}" 2>/dev/null)" && [[ -f "${resolved}" && -x "${resolved}" ]]; then
			INSTALL_DIR="$(dirname -- "${resolved}")"
		fi
	fi

	if [[ -z "${INSTALL_DIR}" ]]; then
		INSTALL_DIR="$(pwd)/aenode"
	fi

	if [[ -f "${INSTALL_DIR}/aenode" ]]; then
		IS_UPDATE=1
	fi

	if [[ -d "${INSTALL_DIR}" && ! -w "${INSTALL_DIR}" ]] || [[ -e "${INSTALL_DIR}/aenode" && ! -w "${INSTALL_DIR}/aenode" ]]; then
		echo "Không có quyền ghi vào ${INSTALL_DIR}. Vui lòng chạy với quyền phù hợp hoặc chỉ định AE_INSTALL_DIR khác." >&2
		exit 1
	fi

	if [[ "${IS_UPDATE}" -eq 1 ]]; then
		echo "==> Phát hiện bản cài sẵn tại: ${INSTALL_DIR} (tự động cập nhật)"
	fi
}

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

sha256_file() {
	local file="$1"
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "${file}" | awk '{ print $1 }'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "${file}" | awk '{ print $1 }'
	else
		return 1
	fi
}

expected_checksum() {
	local tmp_dir="$1"
	local file="$2"
	local expected

	expected="$(awk -v name="${file}" '$2 == name { print $1 }' "${tmp_dir}/checksums.txt")"
	if [[ -z "${expected}" ]]; then
		echo "Không tìm thấy checksum cho ${file}" >&2
		exit 1
	fi
	printf '%s\n' "${expected}"
}

verify_checksum() {
	local tmp_dir="$1"
	local file="$2"
	local expected actual

	expected="$(expected_checksum "${tmp_dir}" "${file}")"

	if ! actual="$(sha256_file "${tmp_dir}/${file}")"; then
		if [[ "${SHA256_WARNED}" -eq 0 ]]; then
			echo "Cảnh báo: không có sha256sum/shasum, bỏ qua kiểm tra checksum."
			SHA256_WARNED=1
		fi
		return 0
	fi

	if [[ "${expected}" != "${actual}" ]]; then
		echo "Checksum không khớp cho ${file}!" >&2
		exit 1
	fi
}

detect_running_service() {
	local install_dir="$1"
	local bin_real unit_file pid_file pid plist_file uid

	bin_real="$(resolve_path "${install_dir}/aenode" 2>/dev/null || echo "${install_dir}/aenode")"

	if [[ "${TARGET_OS}" == "linux" ]]; then
		unit_file="${HOME}/.config/systemd/user/aenode.service"
		if command -v systemctl >/dev/null 2>&1 && systemctl --user is-active --quiet aenode.service 2>/dev/null; then
			if [[ -f "${unit_file}" ]] && { grep -qF "ExecStart=${bin_real}" "${unit_file}" 2>/dev/null || grep -qF "ExecStart=${install_dir}/aenode" "${unit_file}" 2>/dev/null; }; then
				echo "systemd"
				return 0
			fi
		fi

		pid_file="${install_dir}/data/aenode.pid"
		if [[ -f "${pid_file}" ]]; then
			pid="$(tr -d '[:space:]' < "${pid_file}" 2>/dev/null || true)"
			if [[ "${pid}" =~ ^[0-9]+$ ]] && kill -0 "${pid}" 2>/dev/null; then
				echo "pidfile"
				return 0
			fi
		fi
	elif [[ "${TARGET_OS}" == "darwin" ]]; then
		uid="$(id -u)"
		plist_file="${HOME}/Library/LaunchAgents/cloud.kansoft.aenode.plist"
		if command -v launchctl >/dev/null 2>&1 && launchctl print "gui/${uid}/cloud.kansoft.aenode" >/dev/null 2>&1; then
			if [[ -f "${plist_file}" ]] && { grep -qF "<string>${bin_real}</string>" "${plist_file}" 2>/dev/null || grep -qF "<string>${install_dir}/aenode</string>" "${plist_file}" 2>/dev/null; }; then
				echo "launchd"
				return 0
			fi
		fi
	fi

	echo "none"
}

wait_pid_exit() {
	local pid="$1"
	local i=0

	while [[ "${i}" -lt 10 ]]; do
		if ! kill -0 "${pid}" 2>/dev/null; then
			return 0
		fi
		sleep 1
		i=$((i + 1))
	done

	echo "Cảnh báo: tiến trình cũ (PID ${pid}) chưa thoát sau 10s, tiếp tục thay binary." >&2
	return 0
}

sync_env_files() {
	local tmp_dir="$1"
	local install_dir="$2"

	cp -f "${tmp_dir}/env.example" "${install_dir}/env.example"
	if [[ ! -f "${install_dir}/.env" ]]; then
		cp "${install_dir}/env.example" "${install_dir}/.env"
		echo "==> Đã tạo ${install_dir}/.env từ env.example"
	else
		echo "==> Giữ nguyên ${install_dir}/.env hiện có"
	fi
}

main() {
	if ! command -v curl >/dev/null 2>&1; then
		echo "Thiếu curl. Vui lòng cài curl trước." >&2
		exit 1
	fi

	detect_platform
	resolve_install_dir

	local tmp_dir effective_url expected_bin current_bin
	TMP_DIR="$(mktemp -d)"
	tmp_dir="${TMP_DIR}"
	trap cleanup EXIT

	effective_url="$(curl -fsSL -w '%{url_effective}' "$(download_url_for "checksums.txt")" -o "${tmp_dir}/checksums.txt")"
	if [[ "${VERSION}" == "latest" ]] && [[ "${effective_url}" =~ /releases/download/([^/]+)/checksums\.txt$ ]]; then
		RESOLVED_VERSION="${BASH_REMATCH[1]}"
		VERSION="${RESOLVED_VERSION}"
	fi

	if [[ "${IS_UPDATE}" -eq 1 && "${FORCE}" != "1" ]]; then
		expected_bin="$(expected_checksum "${tmp_dir}" "${ASSET_NAME}")"
		if current_bin="$(sha256_file "${INSTALL_DIR}/aenode")"; then
			if [[ "${current_bin}" == "${expected_bin}" ]]; then
				echo "==> aenode tại ${INSTALL_DIR} đã ở bản mới nhất (${RESOLVED_VERSION})."
				exit 0
			fi
		else
			echo "Cảnh báo: không có sha256sum/shasum, không thể kiểm tra bản hiện tại, tiếp tục tải và ghi đè."
			SHA256_WARNED=1
		fi
	fi

	echo "==> Tải ${ASSET_NAME} (${RESOLVED_VERSION}) từ ${REPO}..."
	curl -fL --progress-bar "$(download_url_for "${ASSET_NAME}")" -o "${tmp_dir}/${ASSET_NAME}"
	curl -fsSL "$(download_url_for "env.example")" -o "${tmp_dir}/env.example"

	verify_checksum "${tmp_dir}" "${ASSET_NAME}"
	verify_checksum "${tmp_dir}" "env.example"

	mkdir -p "${INSTALL_DIR}"
	STAGED_BIN="${INSTALL_DIR}/.aenode.new.$$"
	cp "${tmp_dir}/${ASSET_NAME}" "${STAGED_BIN}"
	chmod +x "${STAGED_BIN}"

	if [[ "${TARGET_OS}" == "darwin" ]] && command -v xattr >/dev/null 2>&1; then
		xattr -d com.apple.quarantine "${STAGED_BIN}" >/dev/null 2>&1 || true
	fi

	local service_mode="none" old_pid="" backup_bin=""
	if [[ "${IS_UPDATE}" -eq 1 ]]; then
		service_mode="$(detect_running_service "${INSTALL_DIR}")"
	fi

	if [[ "${service_mode}" != "none" ]]; then
		echo "==> Dừng service aenode (${service_mode}) để cập nhật..."
		if [[ "${service_mode}" == "pidfile" ]]; then
			old_pid="$(tr -d '[:space:]' < "${INSTALL_DIR}/data/aenode.pid" 2>/dev/null || true)"
		fi
		"${INSTALL_DIR}/aenode" stop || true
		if [[ "${service_mode}" == "pidfile" && -n "${old_pid}" ]]; then
			wait_pid_exit "${old_pid}"
		fi

		backup_bin="${INSTALL_DIR}/aenode.bak"
		cp -p "${INSTALL_DIR}/aenode" "${backup_bin}"
		mv -f "${STAGED_BIN}" "${INSTALL_DIR}/aenode"
		STAGED_BIN=""
		sync_env_files "${tmp_dir}" "${INSTALL_DIR}"

		echo "==> Khởi động lại service aenode..."
		if "${INSTALL_DIR}/aenode" start; then
			rm -f "${backup_bin}"
		else
			echo "Lỗi: khởi động lại bản mới thất bại, đang khôi phục bản cũ..." >&2
			mv -f "${backup_bin}" "${INSTALL_DIR}/aenode"
			"${INSTALL_DIR}/aenode" start || true
			echo "Đã khôi phục binary cũ tại ${INSTALL_DIR}/aenode. Vui lòng kiểm tra log tại ${INSTALL_DIR}/data/logs." >&2
			exit 1
		fi
	else
		mv -f "${STAGED_BIN}" "${INSTALL_DIR}/aenode"
		STAGED_BIN=""
		sync_env_files "${tmp_dir}" "${INSTALL_DIR}"
	fi

	local linked=0 target_real="" current_link_real=""
	if [[ -L "/usr/local/bin/aenode" ]]; then
		target_real="$(resolve_path "${INSTALL_DIR}/aenode" 2>/dev/null || true)"
		current_link_real="$(resolve_path "/usr/local/bin/aenode" 2>/dev/null || true)"
		if [[ -n "${target_real}" && "${target_real}" == "${current_link_real}" ]]; then
			linked=1
		fi
	fi

	if [[ "${linked}" -eq 0 ]]; then
		if [[ -d "/usr/local/bin" && -w "/usr/local/bin" ]]; then
			ln -sf "${INSTALL_DIR}/aenode" "/usr/local/bin/aenode"
			linked=1
		elif command -v sudo >/dev/null 2>&1 && [[ -r /dev/tty ]]; then
			echo "==> Tạo symlink /usr/local/bin/aenode (cần quyền sudo)..."
			if sudo -p "Nhập mật khẩu để tạo /usr/local/bin/aenode: " ln -sf "${INSTALL_DIR}/aenode" "/usr/local/bin/aenode" </dev/tty; then
				linked=1
			fi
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
	if [[ "${IS_UPDATE}" -eq 1 ]]; then
		echo "Cập nhật hoàn tất (${RESOLVED_VERSION}) tại: ${INSTALL_DIR}"
		if [[ "${service_mode}" != "none" ]]; then
			echo "Service aenode đã được khởi động lại."
		else
			echo "Service hiện không chạy. Nếu đang chạy aenode trực tiếp trên terminal, hãy khởi động lại để áp dụng bản mới."
		fi
	else
		echo "Cài đặt hoàn tất (${RESOLVED_VERSION}) tại: ${INSTALL_DIR}"
		if [[ "${linked}" -eq 1 ]]; then
			echo "Chạy trực tiếp: aenode"
			echo "Chạy service:   aenode start | stop | restart | status | uninstall"
		else
			echo "Chạy trực tiếp: ${INSTALL_DIR}/aenode (hoặc mở terminal mới rồi gõ: aenode)"
			echo "Chạy service:   ${INSTALL_DIR}/aenode start"
		fi
		echo "Truy cập giao diện tại: http://ae.local:8080"
	fi
}

main "$@"
