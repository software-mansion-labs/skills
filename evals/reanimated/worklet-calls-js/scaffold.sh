#!/usr/bin/env bash
set -euo pipefail

CASE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

bash "$CASE_DIR/../fixture/scaffold.sh" reanimated-4.8.0
cp -R "$CASE_DIR/files/." .
