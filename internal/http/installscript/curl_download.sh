download_redirect_allowed() {
  local original="$1" current="$2" next="$3" original_parts current_parts next_parts
  local original_host current_scheme current_port next_scheme next_host next_port
  original_parts="$(http_url_parts "$original")" || return 1
  current_parts="$(http_url_parts "$current")" || return 1
  next_parts="$(http_url_parts "$next")" || return 1
  IFS='|' read -r _ original_host _ _ <<<"$original_parts"
  IFS='|' read -r current_scheme _ current_port _ <<<"$current_parts"
  IFS='|' read -r next_scheme next_host next_port _ <<<"$next_parts"
  [[ "$next_host" == "$original_host" ]] || return 1
  if [[ "$next_scheme" == "$current_scheme" ]]; then
    [[ "$next_port" == "$current_port" ]]
    return
  fi
  [[ "$current_scheme" == "http" && "$next_scheme" == "https" ]]
}

download_with_curl() {
  local original="$1" current="$1" out="$2" secret="$3" meta status next redirects=0
  while true; do
    if ! meta="$(curl --proto "=http,https" --tlsv1.2 -f --retry 3 --connect-timeout 10 --max-time 300 \
      -H "X-Node-Secret: ${secret}" -o "$out" -w $'%{http_code}\n%{redirect_url}' "$current")"; then
      return 1
    fi
    status="${meta%%$'\n'*}"
    next="${meta#*$'\n'}"
    [[ "$status" =~ ^2[0-9][0-9]$ ]] && return 0
    case "$status" in
      301|302|303|307|308) ;;
      *) return 1 ;;
    esac
    if ((redirects >= 5)); then
      msg redirect_limit >&2
      return 1
    fi
    if ! download_redirect_allowed "$original" "$current" "$next"; then
      msg unsafe_redirect "$next" >&2
      return 1
    fi
    current="$next"
    redirects=$((redirects + 1))
  done
}
