http_url_parts() {
  local url="$1" scheme rest authority host port
  [[ "$url" != *$'\r'* && "$url" != *$'\n'* ]] || return 1
  if [[ "$url" =~ ^([Hh][Tt][Tt][Pp][Ss]?)://(.*)$ ]]; then
    scheme="$(printf '%s' "${BASH_REMATCH[1]}" | tr '[:upper:]' '[:lower:]')"
    rest="${BASH_REMATCH[2]}"
  else
    return 1
  fi
  authority="${rest%%[/?#]*}"
  [[ -n "$authority" && "$authority" != *"@"* ]] || return 1
  if [[ "$authority" =~ ^(\[[^]]+\])(:([0-9]+))?$ ]]; then
    host="${BASH_REMATCH[1]}"
    port="${BASH_REMATCH[3]}"
  elif [[ "$authority" =~ ^([^:]+)(:([0-9]+))?$ ]]; then
    host="${BASH_REMATCH[1]}"
    port="${BASH_REMATCH[3]}"
  else
    return 1
  fi
  host="$(printf '%s' "$host" | tr '[:upper:]' '[:lower:]')"
  [[ -n "$host" ]] || return 1
  if [[ -n "$port" ]]; then
    [[ ${#port} -le 5 ]] && ((10#$port >= 1 && 10#$port <= 65535)) || return 1
  elif [[ "$scheme" == "https" ]]; then
    port="443"
  else
    port="80"
  fi
  printf '%s|%s|%s|%s\n' "$scheme" "$host" "$port" "$authority"
}
