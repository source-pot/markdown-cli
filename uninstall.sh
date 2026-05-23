#!/usr/bin/env bash
#
# Removes mdr from a PATH directory it was installed to.
#
# Usage:
#   ./uninstall.sh                 # remove from /usr/local/bin (default)
#   ./uninstall.sh ~/.local/bin    # remove from a directory of your choice
#   INSTALL_DIR=~/bin ./uninstall.sh
#
set -euo pipefail

BINARY="mdr"
INSTALL_DIR="${1:-${INSTALL_DIR:-/usr/local/bin}}"
dest="${INSTALL_DIR%/}/${BINARY}"

if [ ! -e "${dest}" ]; then
	echo "Nothing to do: ${dest} does not exist."
	exit 0
fi

# Use sudo only when the file exists but its directory isn't writable by us.
sudo=""
if [ ! -w "${INSTALL_DIR}" ]; then
	sudo="sudo"
	echo "${INSTALL_DIR} is not writable; using sudo."
fi

echo "Removing ${dest}..."
${sudo} rm -f "${dest}"

echo "Removed ${BINARY} from ${dest}"
