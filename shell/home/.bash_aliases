# Bordkonsole der Station Drift
PS1='\[\e[38;5;81m\]\u@drift\[\e[0m\]:\[\e[38;5;221m\]\w\[\e[0m\]\$ '
alias ls='ls --color=auto'
alias ll='ls -la'
if [ -z "${DRIFT_MOTD_SHOWN:-}" ]; then
  export DRIFT_MOTD_SHOWN=1
  printf '\e[38;5;81mBordkonsole Drift\e[0m · %s · %s · %s\n' \
    "$(tofu version | head -1)" "kubectl $(kubectl version --client -o json | jq -r .clientVersion.gitVersion)" "$(git --version)"
fi
