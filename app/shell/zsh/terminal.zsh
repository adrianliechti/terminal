# Tells Terminal about the directory, the prompts and the commands.
autoload -Uz add-zsh-hook

_terminal_precmd() {
  local code=$?
  if [[ -n "$_terminal_running" ]]; then
    print -rn -- $'\e]133;D;'"$code"$'\a'
    unset _terminal_running
  fi
  # The directory, with what is not allowed in an address encoded.
  local LC_ALL=C path="" c i
  for (( i = 1; i <= ${#PWD}; i++ )); do
    c="${PWD[i]}"
    if [[ "$c" == [A-Za-z0-9/._~-] ]]; then
      path+="$c"
    else
      printf -v c '%%%02X' $(( #c & 255 ))
      path+="$c"
    fi
  done
  print -rn -- $'\e]7;file://'"$HOST$path"$'\a'
  if (( ! ${+DISABLE_AUTO_TITLE} )); then
    print -rn -- $'\e]2;'"${(%):-%~}"$'\a'
  fi
  # Prompts can be set at any time, so the marks go in again.
  if [[ "$PS1" != *$'\e]133;A'* ]]; then
    PS1=$'%{\e]133;A\a%}'"$PS1"$'%{\e]133;B\a%}'
  fi
}

_terminal_preexec() {
  _terminal_running=1
  print -rn -- $'\e]133;C\a'
  if (( ! ${+DISABLE_AUTO_TITLE} )); then
    local first="${1%%$'\n'*}"
    print -rn -- $'\e]2;'"${(V)first}"$'\a'
  fi
}

# The hooks go last, after the user's files changed the prompt.
_terminal_setup() {
  add-zsh-hook -d precmd _terminal_setup
  add-zsh-hook precmd _terminal_precmd
  add-zsh-hook preexec _terminal_preexec
  _terminal_precmd
}
add-zsh-hook precmd _terminal_setup
