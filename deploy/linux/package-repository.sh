#!/usr/bin/env bash
set -euo pipefail

release_folder="$1"
site_folder="$2"
public_key="deploy/linux/miko-archive-keyring.asc"
signing_key="${MIKO_SIGNING_KEY_FILE:?MIKO_SIGNING_KEY_FILE must name the private signing key}"

GNUPGHOME="$(mktemp -d)"
export GNUPGHOME
trap 'rm -rf "$GNUPGHOME"' EXIT

gpg --batch --quiet --import "$signing_key"
key_id="$(gpg --batch --list-secret-keys --with-colons | awk -F: '/^sec/ { print $5; exit }')"

fingerprint_of_secret="$(gpg --batch --list-secret-keys --with-colons | awk -F: '/^fpr/ { print $10; exit }')"
fingerprint_of_public="$(gpg --batch --with-colons --import-options show-only --import "$public_key" | awk -F: '/^fpr/ { print $10; exit }')"
if [ "$fingerprint_of_secret" != "$fingerprint_of_public" ]; then
	echo "the signing key does not match $public_key; apt and dnf would reject the repository" >&2
	exit 1
fi

sign_detached() {
	gpg --batch --yes --local-user "$key_id" --armor --detach-sign --output "$1.$2" "$1"
}

build_apt() {
	local folder="$site_folder/apt"
	mkdir -p "$folder"
	cp "$release_folder"/*.deb "$folder/"
	(
		cd "$folder"
		apt-ftparchive packages . > Packages
		gzip --keep --best Packages
		apt-ftparchive -o APT::FTPArchive::Release::Origin=miko -o APT::FTPArchive::Release::Label=miko release . > Release
	)
	gpg --batch --yes --local-user "$key_id" --clearsign --output "$folder/InRelease" "$folder/Release"
	sign_detached "$folder/Release" gpg
}

build_rpm() {
	local folder="$site_folder/rpm"
	mkdir -p "$folder"
	cp "$release_folder"/*.rpm "$folder/"
	createrepo_c --quiet "$folder"
	sign_detached "$folder/repodata/repomd.xml" asc
}

rm -rf "$site_folder"
mkdir -p "$site_folder"
build_apt
build_rpm
cp "$public_key" "$site_folder/miko-archive-keyring.asc"
touch "$site_folder/.nojekyll"
