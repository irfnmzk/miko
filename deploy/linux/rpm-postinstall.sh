#!/bin/sh
if [ -d /etc/zypp/repos.d ]; then
	cat > /etc/zypp/repos.d/miko.repo <<'REPO'
[miko]
name=miko
baseurl=https://irfnmzk.github.io/miko/rpm
type=rpm-md
enabled=1
autorefresh=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=file:///usr/share/miko-desktop/miko-archive-keyring.asc
REPO
fi
exit 0
