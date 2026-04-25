#!/usr/bin/env bash
# Wrapper para usar o Go local do projeto (em .tools/go/bin/).
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export PATH="$SCRIPT_DIR/.tools/go/bin:$PATH"
exec "$@"
