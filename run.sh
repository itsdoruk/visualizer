#!/bin/zsh
set -euo pipefail
cd "$(dirname "$0")"
export PATH="/usr/local/opt/go/bin:/usr/local/bin:$PATH"
go build -o ascii-raycast .
exec ./ascii-raycast
