#!/bin/bash
# SCP - Secure copy wrapper
# Copy files over SSH

SRC="$2"
DST="$3"

usage() {
    cat << 'EOF'
SCP - Secure Copy
Usage: scp <source> <dest>

Examples:
  scp file.txt user@host:/path/
  scp user@host:/path/file.txt ./
  scp -r folder user@host:/path/
EOF
}

[ -z "$SRC" ] || [ -z "$DST" ] && { usage; exit 1; }

echo "Copying $SRC -> $DST..."
scp -r "$SRC" "$DST"
echo "Done!"
