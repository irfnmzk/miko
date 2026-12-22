#!/bin/sh
if [ "$1" = "0" ]; then
	rm -f /etc/zypp/repos.d/miko.repo
fi
exit 0
