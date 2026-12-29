# Terminal starts bash with this file. First comes what a login shell reads.
if [ -r /etc/profile ]; then . /etc/profile; fi
if [ -r ~/.bash_profile ]; then . ~/.bash_profile
elif [ -r ~/.bash_login ]; then . ~/.bash_login
elif [ -r ~/.profile ]; then . ~/.profile
elif [ -r ~/.bashrc ]; then . ~/.bashrc
fi

# Then, bash tells Terminal about the directory, the prompts and the commands.
_terminal_prompt() {
  local code=$?
  if [ -n "$_terminal_running" ]; then
    printf '\e]133;D;%s\a' "$code"
  fi
  _terminal_running=
  local LC_ALL=C path= c i
  for ((i = 0; i < ${#PWD}; i++)); do
    c="${PWD:i:1}"
    case "$c" in
      [A-Za-z0-9/._~-]) path+="$c" ;;
      *) printf -v c '%d' "'$c"; printf -v c '%%%02X' "$((c & 255))"; path+="$c" ;;
    esac
  done
  printf '\e]7;file://%s%s\a' "$HOSTNAME" "$path"
  printf '\e]2;%s\a' "${PWD/#"$HOME"/\~}"
  case "$PS1" in
    *'\e]133;A'*) ;;
    *) PS1='\[\e]133;A\a\]'"$PS1"'\[\e]133;B\a\]' ;;
  esac
  case "$PS0" in
    *'\e]133;C'*) ;;
    *) PS0="${PS0}"'\e]133;C\a${_terminal_running:0:$((_terminal_running=1,0))}' ;;
  esac
  return "$code"
}
if [[ "$(declare -p PROMPT_COMMAND 2>/dev/null)" == "declare -a"* ]]; then
  PROMPT_COMMAND+=(_terminal_prompt)
else
  PROMPT_COMMAND="${PROMPT_COMMAND:+${PROMPT_COMMAND%;}; }_terminal_prompt"
fi
