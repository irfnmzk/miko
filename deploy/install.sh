#!/usr/bin/env bash
set -euo pipefail

repository="irfnmzk/miko"
install_folder="$HOME/.local/bin"
unit_folder="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
unit_name="miko.service"
download_folder=""

say() {
	printf '%s\n' "$*"
}

fail() {
	printf 'miko install: %s\n' "$*" >&2
	exit 1
}

require_linux() {
	if [ "$(uname -s)" != "Linux" ]; then
		fail "this installer is for Linux; on Windows use install.ps1, on other systems download miko from https://github.com/$repository/releases"
	fi
}

require_command() {
	command -v "$1" > /dev/null 2>&1 || fail "$1 is needed but not installed"
}

machine_architecture() {
	case "$(uname -m)" in
		x86_64 | amd64) echo "amd64" ;;
		aarch64 | arm64) echo "arm64" ;;
		*) fail "no miko build for $(uname -m)" ;;
	esac
}

release_version() {
	if [ -n "${MIKO_VERSION:-}" ]; then
		echo "$MIKO_VERSION"
		return
	fi
	local latest_page
	latest_page="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$repository/releases/latest")" ||
		fail "could not reach GitHub to find the latest release"
	local version="${latest_page##*/tag/}"
	if [ "$version" = "$latest_page" ] || [ -z "$version" ]; then
		fail "no miko release found on https://github.com/$repository/releases"
	fi
	echo "$version"
}

file_sha256() {
	if command -v sha256sum > /dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
		return
	fi
	shasum -a 256 "$1" | cut -d ' ' -f 1
}

expected_sha256() {
	local checksums="$1"
	local asset="$2"
	awk -v asset="$asset" '$2 == asset || $2 == "*" asset { print $1 }' "$checksums"
}

download_and_verify() {
	local version="$1"
	local asset="$2"
	local folder="$3"
	local base="https://github.com/$repository/releases/download/$version"
	curl -fsSL -o "$folder/$asset" "$base/$asset" ||
		fail "could not download $asset for $version; it may not be built for this machine"
	curl -fsSL -o "$folder/checksums.txt" "$base/checksums.txt" ||
		fail "could not download the checksums of $version"
	local expected
	expected="$(expected_sha256 "$folder/checksums.txt" "$asset")"
	[ -n "$expected" ] || fail "$asset is not in the checksums of $version"
	local actual
	actual="$(file_sha256 "$folder/$asset")"
	[ "$expected" = "$actual" ] || fail "checksum of $asset does not match; nothing was installed"
}

install_binary() {
	local folder="$1"
	local asset="$2"
	tar -xzf "$folder/$asset" -C "$folder" miko
	mkdir -p "$install_folder"
	install -m 0755 "$folder/miko" "$install_folder/.miko.new"
	mv -f "$install_folder/.miko.new" "$install_folder/miko"
}

container_flags() {
	if command -v docker > /dev/null 2>&1; then
		echo "--local-machine"
		return
	fi
	if command -v podman > /dev/null 2>&1; then
		echo "--local-machine --container podman"
	fi
}

service_path() {
	local path="$install_folder:$PATH"
	echo "${path//%/%%}"
}

write_unit() {
	local flags
	flags="$(container_flags)"
	mkdir -p "$unit_folder"
	cat > "$unit_folder/$unit_name" <<-UNIT
		[Unit]
		Description=miko
		After=network-online.target
		Wants=network-online.target

		[Service]
		ExecStart=$install_folder/miko $flags
		Environment="PATH=$(service_path)"
		Restart=on-failure
		RestartSec=5

		[Install]
		WantedBy=default.target
	UNIT
}

user_systemd_available() {
	command -v systemctl > /dev/null 2>&1 && systemctl --user show-environment > /dev/null 2>&1
}

start_service() {
	systemctl --user daemon-reload
	systemctl --user enable "$unit_name" > /dev/null
	systemctl --user restart "$unit_name"
}

print_next_steps() {
	local service_started="$1"
	say ""
	if [ "$service_started" = "yes" ]; then
		say "miko is running as a systemd user service ($unit_name)."
		say "Get the first sign-in link with:"
		say ""
		say "  $install_folder/miko pair"
		say ""
		say "To keep miko running after you log out:"
		say ""
		say "  loginctl enable-linger $USER"
		say ""
		say "Logs: journalctl --user -u miko -f"
	else
		say "systemd user services are not available here, so miko was not started."
		say "Start it yourself with: $install_folder/miko $(container_flags)"
	fi
	if [ -z "$(container_flags)" ]; then
		say ""
		say "Docker or Podman was not found, so this machine won't run bots' computers."
		say "Install one and run this installer again to turn that on."
	fi
	case ":$PATH:" in
		*":$install_folder:"*) ;;
		*) say "" && say "Add $install_folder to your PATH to run miko by name." ;;
	esac
}

main() {
	require_linux
	require_command curl
	require_command tar
	local architecture
	architecture="$(machine_architecture)"
	local version
	version="$(release_version)"
	local asset="miko-linux-$architecture.tar.gz"
	download_folder="$(mktemp -d)"
	trap 'rm -rf "$download_folder"' EXIT
	say "Installing miko $version for linux/$architecture into $install_folder"
	download_and_verify "$version" "$asset" "$download_folder"
	install_binary "$download_folder" "$asset"
	write_unit
	local service_started="no"
	if user_systemd_available; then
		start_service
		service_started="yes"
	fi
	print_next_steps "$service_started"
}

main "$@"
