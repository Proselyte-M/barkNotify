#!/usr/bin/env bash
set -euo pipefail

./bark-cli \
  --title "Hello" \
  --body "World" \
  --device_key "YOUR_DEVICE_KEY" \
  --server "http://your-bark-server/" \
  --verbose

