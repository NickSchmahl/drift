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
__drift_hist=$(history 1 | awk '{print $1}')
__drift_report() {
  local exit=$? n line
  read -r n line < <(history 1)
  if [ -n "$n" ] && [ "$n" != "$__drift_hist" ]; then
    __drift_hist=$n
    (jq -nc --arg c "$line" --argjson e "$exit" --arg d "$PWD" '{command: $c, exit: $e, cwd: $d}' |
      curl -fsS -m 2 -o /dev/null -H 'Content-Type: application/json' --data-binary @- \
        "${DRIFT_API:-http://world-api:8080}/v1/shell/commands" &) 2>/dev/null
  fi
  return $exit
}
PROMPT_COMMAND=__drift_report
