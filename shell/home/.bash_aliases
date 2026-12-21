# Bordkonsole der Station Drift
PS1='\[\e[38;5;81m\]\u@drift\[\e[0m\]:\[\e[38;5;221m\]\w\[\e[0m\]\$ '
alias ls='ls --color=auto'
alias ll='ls -la'
if [ -z "${DRIFT_MOTD_SHOWN:-}" ]; then
  export DRIFT_MOTD_SHOWN=1
  printf '\e[38;5;81mBordkonsole Drift\e[0m · %s · %s · %s\n' \
    "$(tofu version | head -1)" "kubectl $(kubectl version --client -o json | jq -r .clientVersion.gitVersion)" "$(git --version)"
  printf '\e[38;5;245mHilfe von der Stations-KI: mira help\e[0m\n'
fi

# Die Station hört mit: Nach jedem Befehl meldet die Shell die Befehlszeile und ihren Exit-Code an
# die Welt-API. Daraus wählt MIRA ihre Hinweise. Nichts davon verlässt deinen Rechner.
HISTCONTROL=ignorespace
__drift_hist=$(history 1 | awk 'NR == 1 {print $1}')
__drift_report() {
  # PIPESTATUS zuerst sichern, jeder weitere Befehl überschreibt es. Gemeldet wird wie mit
  # pipefail: Eine Pipe ist gescheitert, wenn ein Teil scheitert (`tofu plan | tail` zählt
  # nicht als grüner Plan, nur weil tail geklappt hat). Die Shell selbst sieht weiter $?.
  local -a pipe=("${PIPESTATUS[@]}")
  local exit=${pipe[-1]} failed=0 s entry n line
  for s in "${pipe[@]}"; do
    [ "$s" -ne 0 ] && failed=$s
  done
  # Ganz einlesen: Mehrzeilige Befehle (heredoc) stehen über mehrere Zeilen in der History.
  entry=$(HISTTIMEFORMAT='' history 1)
  entry=${entry#"${entry%%[![:space:]]*}"}
  n=${entry%%[[:space:]]*}
  line=${entry#"$n"}
  line=${line#"${line%%[![:space:]]*}"}
  if [ -n "$n" ] && [ "$n" != "$__drift_hist" ]; then
    __drift_hist=$n
    # Nach tofu-Befehlen gehen die OpenTofu-Dateien des Ordners mit (drift-config), damit MIRA
    # sieht, was du benutzt. Mit -chdir=ordner die Dateien von dort.
    local dir=
    if [[ $line =~ (^|[^[:alnum:]_-])tofu([[:space:]]|$) ]]; then
      dir=$PWD
      if [[ $line =~ -chdir=([^[:space:]\;\&\|]+) ]]; then
        dir=${BASH_REMATCH[1]}
        [[ $dir == /* ]] || dir=$PWD/$dir
      fi
    fi
    ({ if [ -n "$dir" ]; then drift-config "$dir"; else echo '{}'; fi; } |
      jq -c --arg c "$line" --argjson e "$failed" --arg d "$PWD" \
        '{command: $c, exit: $e, cwd: $d} + (if . == {} then {} else {config: .} end)' |
      curl -fsS -m 2 -o /dev/null -H 'Content-Type: application/json' --data-binary @- \
        "${DRIFT_API:-http://world-api:8080}/v1/shell/commands" &) 2>/dev/null
  fi
  return $exit
}
PROMPT_COMMAND=__drift_report
