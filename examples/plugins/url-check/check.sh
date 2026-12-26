#!/bin/sh
# Prints one "stats" widget, and adds the result to a file in PLUGIN_DATA.
# Settings arrive as SETTING_<KEY>.

# Escapes text for use inside a JSON string.
js() { printf '%s' "$1" | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g' | tr -d '\000-\037'; }

# "--" keeps an address that starts with a dash from being read as an option.
out=$(curl -sS -o /dev/null -w '%{http_code} %{time_total}' --max-time 10 -- "$SETTING_URL" 2>/dev/null) || out="000 0"
code=${out%% *}
ms=$(printf '%s' "${out#* }" | awk '{ printf "%d", $1 * 1000 }')

if [ "$code" = 000 ]; then
	status=crit answer="No answer"
elif [ "$code" -ge 400 ]; then
	status=crit answer="Error $code"
elif [ "$ms" -gt "${SETTING_SLOW_MS:-1000}" ]; then
	status=warn answer="Slow"
else
	status=ok answer="Up"
fi

printf '%s\t%s\t%s\t%s\n' "$(date '+%H:%M:%S')" "$answer" "$ms" "$status" >>"$PLUGIN_DATA/history"

printf '{"items":[{"label":"%s","value":"%s","hint":"%s ms","status":"%s"}]}\n' "$(js "$SETTING_URL")" "$answer" "$ms" "$status"
