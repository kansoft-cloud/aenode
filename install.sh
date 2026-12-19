#!/bin/sh
set -eu

REPO="${AE_REPO:-kansoft-cloud/aenode}"
VERSION="${AE_VERSION:-latest}"
FORCE="${AE_FORCE:-0}"
INSTALL_DIR=""
IS_UPDATE=0
RESOLVED_VERSION="${VERSION}"
TMP_DIR=""
STAGED_BIN=""
SHA256_WARNED=0
DOWNLOADER=""
ASSET_NAME=""
TARGET_OS=""
TARGET_ARCH=""

cleanup() {
	if [ -n "${STAGED_BIN:-}" ] && [ -e "${STAGED_BIN}" ]; then
		rm -f "${STAGED_BIN}"
	fi
	if [ -n "${TMP_DIR:-}" ] && [ -d "${TMP_DIR}" ]; then
		rm -rf "${TMP_DIR}"
	fi
}

run_privileged() {
	if [ "$(id -u)" -eq 0 ]; then
		"$@"
	elif command -v sudo >/dev/null 2>&1 && [ -r /dev/tty ]; then
		sudo "$@" </dev/tty
	elif command -v doas >/dev/null 2>&1 && [ -r /dev/tty ]; then
		doas "$@" </dev/tty
	else
		return 1
	fi
}

ensure_alpine_ca_certs() {
	if [ -f /etc/alpine-release ] && [ ! -f /etc/ssl/certs/ca-certificates.crt ]; then
		if command -v apk >/dev/null 2>&1; then
			echo "==> Phát hiện Alpine Linux thiếu ca-certificates, đang cài đặt..."
			if ! run_privileged apk add --no-cache ca-certificates; then
				echo "Thiếu ca-certificates để tải qua HTTPS. Vui lòng chạy: apk add --no-cache ca-certificates" >&2
				exit 1
			fi
		fi
	fi
}

detect_downloader() {
	if command -v curl >/dev/null 2>&1; then
		DOWNLOADER="curl"
	elif command -v wget >/dev/null 2>&1; then
		DOWNLOADER="wget"
	else
		echo "Thiếu curl hoặc wget. Vui lòng cài curl hoặc wget trước." >&2
		exit 1
	fi
}

get_installed_version() {
	_giv_bin="$1"
	if [ ! -x "${_giv_bin}" ]; then
		return 0
	fi
	_giv_out="$("${_giv_bin}" version 2>/dev/null || true)"
	printf '%s\n' "${_giv_out}" | awk 'NR==1 && $1=="aenode" && $2!="" { print $2 }'
}

resolve_path() {
	_rp_target="$1"
	_rp_hops=0

	while [ -L "${_rp_target}" ]; do
		if [ "${_rp_hops}" -ge 20 ]; then
			return 1
		fi
		_rp_link="$(readlink "${_rp_target}")" || return 1
		case "${_rp_link}" in
			/*)
				_rp_target="${_rp_link}"
				;;
			*)
				_rp_dir="$(dirname -- "${_rp_target}")"
				_rp_target="${_rp_dir}/${_rp_link}"
				;;
		esac
		_rp_hops=$((_rp_hops + 1))
	done

	_rp_dir="$(cd -P -- "$(dirname -- "${_rp_target}")" 2>/dev/null && pwd -P)" || return 1
	printf '%s/%s\n' "${_rp_dir}" "$(basename -- "${_rp_target}")"
}

resolve_install_dir() {
	_rid_resolved=""
	_rid_cmd_path=""

	if [ -n "${AE_INSTALL_DIR:-}" ]; then
		INSTALL_DIR="${AE_INSTALL_DIR%/}"
		[ -z "${INSTALL_DIR}" ] && INSTALL_DIR="/"
	elif [ -f "$(pwd)/aenode" ] && [ -x "$(pwd)/aenode" ]; then
		INSTALL_DIR="$(pwd)"
	elif [ -L "/usr/local/bin/aenode" ] || [ -f "/usr/local/bin/aenode" ]; then
		if _rid_resolved="$(resolve_path "/usr/local/bin/aenode" 2>/dev/null)" && [ -f "${_rid_resolved}" ] && [ -x "${_rid_resolved}" ]; then
			INSTALL_DIR="$(dirname -- "${_rid_resolved}")"
		fi
	fi

	if [ -z "${INSTALL_DIR}" ]; then
		_rid_cmd_path="$(command -v aenode 2>/dev/null || true)"
		if [ -n "${_rid_cmd_path}" ] && _rid_resolved="$(resolve_path "${_rid_cmd_path}" 2>/dev/null)" && [ -f "${_rid_resolved}" ] && [ -x "${_rid_resolved}" ]; then
			INSTALL_DIR="$(dirname -- "${_rid_resolved}")"
		fi
	fi

	if [ -z "${INSTALL_DIR}" ]; then
		INSTALL_DIR="$(pwd)/aenode"
	fi

	if [ -f "${INSTALL_DIR}/aenode" ]; then
		IS_UPDATE=1
	fi

	if { [ -d "${INSTALL_DIR}" ] && [ ! -w "${INSTALL_DIR}" ]; } || { [ -e "${INSTALL_DIR}/aenode" ] && [ ! -w "${INSTALL_DIR}/aenode" ]; }; then
		echo "Không có quyền ghi vào ${INSTALL_DIR}. Vui lòng chạy với quyền phù hợp hoặc chỉ định AE_INSTALL_DIR khác." >&2
		exit 1
	fi

	if [ "${IS_UPDATE}" -eq 1 ]; then
		echo "==> Phát hiện bản cài sẵn tại: ${INSTALL_DIR} (tự động cập nhật)"
	fi
}

detect_platform() {
	_dp_os="$(uname -s)"
	_dp_arch="$(uname -m)"

	case "${_dp_os}" in
		Darwin) _dp_os="darwin" ;;
		Linux)  _dp_os="linux" ;;
		*)
			echo "Hệ điều hành không hỗ trợ: ${_dp_os}" >&2
			exit 1
			;;
	esac

	case "${_dp_arch}" in
		x86_64|amd64)  _dp_arch="amd64" ;;
		arm64|aarch64) _dp_arch="arm64" ;;
		armv7l|armv6l) _dp_arch="arm" ;;
		*)
			echo "Kiến trúc CPU không hỗ trợ: ${_dp_arch}" >&2
			exit 1
			;;
	esac

	TARGET_OS="${_dp_os}"
	TARGET_ARCH="${_dp_arch}"
}

resolve_asset_name() {
	_ran_tmp_dir="$1"

	if [ "${RESOLVED_VERSION}" != "latest" ]; then
		ASSET_NAME="aenode-${RESOLVED_VERSION}-${TARGET_OS}-${TARGET_ARCH}"
		return 0
	fi

	ASSET_NAME="$(awk -v os="${TARGET_OS}" -v arch="${TARGET_ARCH}" '$2 ~ ("^aenode-.*-" os "-" arch "$") { print $2; exit }' "${_ran_tmp_dir}/checksums.txt")"
	if [ -z "${ASSET_NAME}" ]; then
		echo "Không tìm thấy asset phù hợp cho ${TARGET_OS}/${TARGET_ARCH} trong checksums.txt" >&2
		exit 1
	fi
}

download_url_for() {
	_duf_file="$1"
	if [ "${VERSION}" = "latest" ]; then
		echo "https://github.com/${REPO}/releases/latest/download/${_duf_file}"
	else
		echo "https://github.com/${REPO}/releases/download/${VERSION}/${_duf_file}"
	fi
}

fetch_checksums_and_resolve_version() {
	_fcrv_url="$1"
	_fcrv_dest="$2"
	_fcrv_tag=""

	if [ "${DOWNLOADER}" = "curl" ]; then
		_fcrv_effective="$(curl -fsSL -w '%{url_effective}' "${_fcrv_url}" -o "${_fcrv_dest}")"
		if [ "${VERSION}" = "latest" ]; then
			_fcrv_tag="$(printf '%s\n' "${_fcrv_effective}" | sed -n 's|.*/releases/download/\([^/]*\)/checksums\.txt$|\1|p')"
			if [ -n "${_fcrv_tag}" ]; then
				RESOLVED_VERSION="${_fcrv_tag}"
				VERSION="${RESOLVED_VERSION}"
			fi
		fi
	else
		_fcrv_headers="${TMP_DIR}/wget_headers.txt"
		if ! wget -S -O "${_fcrv_dest}" "${_fcrv_url}" 2>"${_fcrv_headers}"; then
			rm -f "${_fcrv_headers}"
			wget -q -O "${_fcrv_dest}" "${_fcrv_url}"
		else
			if [ "${VERSION}" = "latest" ] && [ -f "${_fcrv_headers}" ]; then
				_fcrv_tag="$(sed -n 's|.*[Ll]ocation:.*releases/download/\([^/[:space:]]*\)/checksums\.txt.*|\1|p' "${_fcrv_headers}" | tail -n 1)"
				if [ -n "${_fcrv_tag}" ]; then
					RESOLVED_VERSION="${_fcrv_tag}"
					VERSION="${RESOLVED_VERSION}"
				fi
			fi
			rm -f "${_fcrv_headers}"
		fi
	fi
}

download_file() {
	_df_url="$1"
	_df_dest="$2"
	_df_progress="${3:-0}"

	if [ "${DOWNLOADER}" = "curl" ]; then
		if [ "${_df_progress}" -eq 1 ]; then
			curl -fL --progress-bar -o "${_df_dest}" "${_df_url}"
		else
			curl -fsSL -o "${_df_dest}" "${_df_url}"
		fi
	else
		if [ "${_df_progress}" -eq 1 ]; then
			wget -O "${_df_dest}" "${_df_url}"
		else
			wget -q -O "${_df_dest}" "${_df_url}"
		fi
	fi
}

sha256_file() {
	_sf_file="$1"
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "${_sf_file}" | awk '{ print $1 }'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "${_sf_file}" | awk '{ print $1 }'
	else
		return 1
	fi
}

expected_checksum() {
	_ec_tmp_dir="$1"
	_ec_file="$2"
	_ec_expected=""

	_ec_expected="$(awk -v name="${_ec_file}" '$2 == name { print $1 }' "${_ec_tmp_dir}/checksums.txt")"
	if [ -z "${_ec_expected}" ]; then
		echo "Không tìm thấy checksum cho ${_ec_file}" >&2
		exit 1
	fi
	printf '%s\n' "${_ec_expected}"
}

verify_checksum() {
	_vc_tmp_dir="$1"
	_vc_file="$2"
	_vc_expected=""
	_vc_actual=""

	_vc_expected="$(expected_checksum "${_vc_tmp_dir}" "${_vc_file}")"

	if ! _vc_actual="$(sha256_file "${_vc_tmp_dir}/${_vc_file}")"; then
		if [ "${SHA256_WARNED}" -eq 0 ]; then
			echo "Cảnh báo: không có sha256sum/shasum, bỏ qua kiểm tra checksum."
			SHA256_WARNED=1
		fi
		return 0
	fi

	if [ "${_vc_expected}" != "${_vc_actual}" ]; then
		echo "Checksum không khớp cho ${_vc_file}!" >&2
		exit 1
	fi
}

detect_running_service() {
	_drs_install_dir="$1"
	_drs_bin_real=""
	_drs_unit_file=""
	_drs_openrc_file="/etc/init.d/aenode"
	_drs_pid_file=""
	_drs_pid=""
	_drs_plist_file=""
	_drs_uid=""

	_drs_bin_real="$(resolve_path "${_drs_install_dir}/aenode" 2>/dev/null || echo "${_drs_install_dir}/aenode")"

	if [ "${TARGET_OS}" = "linux" ]; then
		_drs_unit_file="${HOME}/.config/systemd/user/aenode.service"
		if command -v systemctl >/dev/null 2>&1 && systemctl --user is-active --quiet aenode.service 2>/dev/null; then
			if [ -f "${_drs_unit_file}" ] && { grep -qF "ExecStart=${_drs_bin_real}" "${_drs_unit_file}" 2>/dev/null || grep -qF "ExecStart=${_drs_install_dir}/aenode" "${_drs_unit_file}" 2>/dev/null; }; then
				echo "systemd"
				return 0
			fi
		fi

		if command -v rc-service >/dev/null 2>&1 && [ -f "${_drs_openrc_file}" ] && rc-service aenode status >/dev/null 2>&1; then
			if grep -qF "command=\"${_drs_bin_real}\"" "${_drs_openrc_file}" 2>/dev/null || grep -qF "command=\"${_drs_install_dir}/aenode\"" "${_drs_openrc_file}" 2>/dev/null; then
				echo "openrc"
				return 0
			fi
		fi

		_drs_pid_file="${_drs_install_dir}/data/aenode.pid"
		if [ -f "${_drs_pid_file}" ]; then
			_drs_pid="$(tr -d '[:space:]' < "${_drs_pid_file}" 2>/dev/null || true)"
			case "${_drs_pid}" in
				''|*[!0-9]*) ;;
				*)
					if kill -0 "${_drs_pid}" 2>/dev/null; then
						echo "pidfile"
						return 0
					fi
					;;
			esac
		fi
	elif [ "${TARGET_OS}" = "darwin" ]; then
		_drs_uid="$(id -u)"
		_drs_plist_file="${HOME}/Library/LaunchAgents/cloud.kansoft.aenode.plist"
		if command -v launchctl >/dev/null 2>&1 && launchctl print "gui/${_drs_uid}/cloud.kansoft.aenode" >/dev/null 2>&1; then
			if [ -f "${_drs_plist_file}" ] && { grep -qF "<string>${_drs_bin_real}</string>" "${_drs_plist_file}" 2>/dev/null || grep -qF "<string>${_drs_install_dir}/aenode</string>" "${_drs_plist_file}" 2>/dev/null; }; then
				echo "launchd"
				return 0
			fi
		fi
	fi

	echo "none"
}

wait_pid_exit() {
	_wpe_pid="$1"
	_wpe_i=0

	while [ "${_wpe_i}" -lt 10 ]; do
		if ! kill -0 "${_wpe_pid}" 2>/dev/null; then
			return 0
		fi
		sleep 1
		_wpe_i=$((_wpe_i + 1))
	done

	echo "Cảnh báo: tiến trình cũ (PID ${_wpe_pid}) chưa thoát sau 10s, tiếp tục thay binary." >&2
	return 0
}

sync_env_files() {
	_sef_tmp_dir="$1"
	_sef_install_dir="$2"

	cp -f "${_sef_tmp_dir}/env.example" "${_sef_install_dir}/env.example"
	if [ ! -f "${_sef_install_dir}/.env" ]; then
		cp "${_sef_install_dir}/env.example" "${_sef_install_dir}/.env"
		echo "==> Đã tạo ${_sef_install_dir}/.env từ env.example"
	else
		echo "==> Giữ nguyên ${_sef_install_dir}/.env hiện có"
	fi
}

main() {
	ensure_alpine_ca_certs
	detect_downloader
	detect_platform
	resolve_install_dir

	TMP_DIR="$(mktemp -d)"
	tmp_dir="${TMP_DIR}"
	trap cleanup EXIT

	fetch_checksums_and_resolve_version "$(download_url_for "checksums.txt")" "${tmp_dir}/checksums.txt"
	resolve_asset_name "${tmp_dir}"

	if [ "${IS_UPDATE}" -eq 1 ] && [ "${FORCE}" != "1" ]; then
		expected_bin="$(expected_checksum "${tmp_dir}" "${ASSET_NAME}")"
		if current_bin="$(sha256_file "${INSTALL_DIR}/aenode")"; then
			if [ "${current_bin}" = "${expected_bin}" ]; then
				echo "==> aenode tại ${INSTALL_DIR} đã ở bản mới nhất (${RESOLVED_VERSION})."
				exit 0
			fi
		else
			echo "Cảnh báo: không có sha256sum/shasum, không thể kiểm tra bản hiện tại, tiếp tục tải và ghi đè."
			SHA256_WARNED=1
		fi
	fi

	echo "==> Tải ${ASSET_NAME} (${RESOLVED_VERSION}) từ ${REPO}..."
	download_file "$(download_url_for "${ASSET_NAME}")" "${tmp_dir}/${ASSET_NAME}" 1
	download_file "$(download_url_for "env.example")" "${tmp_dir}/env.example" 0

	verify_checksum "${tmp_dir}" "${ASSET_NAME}"
	verify_checksum "${tmp_dir}" "env.example"

	mkdir -p "${INSTALL_DIR}"
	STAGED_BIN="${INSTALL_DIR}/.aenode.new.$$"
	cp "${tmp_dir}/${ASSET_NAME}" "${STAGED_BIN}"
	chmod +x "${STAGED_BIN}"

	if [ "${TARGET_OS}" = "darwin" ] && command -v xattr >/dev/null 2>&1; then
		xattr -d com.apple.quarantine "${STAGED_BIN}" >/dev/null 2>&1 || true
	fi

	service_mode="none"
	old_pid=""
	old_version=""
	backup_bin=""
	if [ "${IS_UPDATE}" -eq 1 ]; then
		old_version="$(get_installed_version "${INSTALL_DIR}/aenode")"
		service_mode="$(detect_running_service "${INSTALL_DIR}")"
	fi

	if [ "${service_mode}" != "none" ]; then
		echo "==> Dừng service aenode (${service_mode}) để cập nhật..."
		if [ "${service_mode}" = "pidfile" ]; then
			old_pid="$(tr -d '[:space:]' < "${INSTALL_DIR}/data/aenode.pid" 2>/dev/null || true)"
		fi
		"${INSTALL_DIR}/aenode" stop || true
		if [ "${service_mode}" = "pidfile" ] && [ -n "${old_pid}" ]; then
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

	linked=0
	target_real=""
	current_link_real=""
	if [ -L "/usr/local/bin/aenode" ]; then
		target_real="$(resolve_path "${INSTALL_DIR}/aenode" 2>/dev/null || true)"
		current_link_real="$(resolve_path "/usr/local/bin/aenode" 2>/dev/null || true)"
		if [ -n "${target_real}" ] && [ "${target_real}" = "${current_link_real}" ]; then
			linked=1
		fi
	fi

	if [ "${linked}" -eq 0 ]; then
		if [ -d "/usr/local/bin" ] && [ -w "/usr/local/bin" ]; then
			ln -sf "${INSTALL_DIR}/aenode" "/usr/local/bin/aenode"
			linked=1
		elif [ -d "/usr/local/bin" ] && { command -v sudo >/dev/null 2>&1 || command -v doas >/dev/null 2>&1; } && [ -r /dev/tty ]; then
			echo "==> Tạo symlink /usr/local/bin/aenode (cần quyền quản trị)..."
			if run_privileged ln -sf "${INSTALL_DIR}/aenode" "/usr/local/bin/aenode"; then
				linked=1
			fi
		fi
	fi

	if [ "${linked}" -eq 0 ] && [ -n "${HOME:-}" ]; then
		profile=""
		if [ -f "${HOME}/.zshrc" ]; then
			profile="${HOME}/.zshrc"
		else
			case "${SHELL:-}" in
				*zsh*) profile="${HOME}/.zshrc" ;;
				*)
					if [ -f "${HOME}/.bashrc" ]; then
						profile="${HOME}/.bashrc"
					else
						profile="${HOME}/.profile"
					fi
					;;
			esac
		fi
		if [ -n "${profile}" ] && ! grep -qF "export PATH=\"${INSTALL_DIR}:\$PATH\"" "${profile}" 2>/dev/null; then
			{
				echo ""
				echo "# aenode"
				echo "export PATH=\"${INSTALL_DIR}:\$PATH\""
			} >> "${profile}"
			echo "==> Đã thêm ${INSTALL_DIR} vào ${profile}"
		fi
	fi

	echo ""
	if [ "${IS_UPDATE}" -eq 1 ]; then
		if [ -n "${old_version}" ] && [ "${old_version}" != "${RESOLVED_VERSION}" ]; then
			echo "Cập nhật hoàn tất (${old_version} -> ${RESOLVED_VERSION}) tại: ${INSTALL_DIR}"
		else
			echo "Cập nhật hoàn tất (${RESOLVED_VERSION}) tại: ${INSTALL_DIR}"
		fi
		if [ "${service_mode}" != "none" ]; then
			echo "Service aenode đã được khởi động lại."
		else
			echo "Service hiện không chạy. Nếu đang chạy aenode trực tiếp trên terminal, hãy khởi động lại để áp dụng bản mới."
		fi
	else
		echo "Cài đặt hoàn tất (${RESOLVED_VERSION}) tại: ${INSTALL_DIR}"
		if [ "${linked}" -eq 1 ]; then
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
