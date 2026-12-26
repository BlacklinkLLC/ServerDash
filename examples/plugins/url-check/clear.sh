#!/bin/sh
# An action: whatever it prints is shown under the button. Exit with a
# non-zero status to report a failure.
rm -f "$PLUGIN_DATA/history"
echo "History cleared."
