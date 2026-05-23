#!/usr/bin/env bash
#
# Builds mdr and installs it to a directory on your PATH.
#
# Usage:
#   ./install.sh                 # install to /usr/local/bin (default)
#   ./install.sh ~/.local/bin    # install to a directory of your choice
#   INSTALL_DIR=~/bin ./install.sh
#
set -euo pipefail

cd "$(dirname "$0")"

BINARY="mdr"
INSTALL_DIR="${1:-${INSTALL_DIR:-/usr/local/bin}}"

echo "Building ${BINARY}..."
# -s -w strip the symbol table and DWARF info to keep the binary smaller.
go build -ldflags="-s -w" -o "${BINARY}" .

dest="${INSTALL_DIR%/}/${BINARY}"

# Use sudo only when the target directory exists but isn't writable by us.
sudo=""
if [ -d "${INSTALL_DIR}" ] && [ ! -w "${INSTALL_DIR}" ]; then
	sudo="sudo"
	echo "${INSTALL_DIR} is not writable; using sudo."
fi

echo "Installing to ${dest}..."
${sudo} install -d "${INSTALL_DIR}"
${sudo} install -m 0755 "${BINARY}" "${dest}"

echo "Installed ${BINARY} to ${dest}"

# Warn if the install directory isn't actually on PATH.
case ":${PATH}:" in
	*":${INSTALL_DIR%/}:"*) ;;
	*)
		echo
		echo "Note: ${INSTALL_DIR} is not on your PATH."
		echo "Add this to your shell profile to use ${BINARY} directly:"
		echo "    export PATH=\"${INSTALL_DIR%/}:\$PATH\""
		;;
esac
