#!/usr/bin/env bash

set -euo pipefail

# Build the change detector Go binary

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ACTION_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
OUTPUT_PATH="${1:-$ACTION_DIR/changed-components}"

echo "Building change detector..."
cd "$ACTION_DIR"
go build -o "$OUTPUT_PATH" ./cmd/changed-components
chmod +x "$OUTPUT_PATH"
