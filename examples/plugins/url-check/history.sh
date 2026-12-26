#!/bin/sh
# Prints the last ten checks, newest first, as a "table" widget.
touch "$PLUGIN_DATA/history"
tail -n 10 "$PLUGIN_DATA/history" | awk -F '\t' '
	{ row[NR] = "[\"" $1 "\",\"" $2 "\",\"" $3 " ms\"]"; status[NR] = "\"" $4 "\"" }
	END {
		for (i = NR; i > 0; i--) { rows = rows sep row[i]; all = all sep status[i]; sep = "," }
		printf "{\"columns\":[\"Time\",\"Result\",\"Took\"],\"rows\":[%s],\"status\":[%s]}\n", rows, all
	}'
