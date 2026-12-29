# Terminal reads this instead of the user's file, which comes right after.
if [[ -n "$TERMINAL_ZDOTDIR" ]]; then
  export ZDOTDIR="$TERMINAL_ZDOTDIR"
else
  unset ZDOTDIR
fi
typeset -g _terminal_dir="${${(%):-%x}:A:h}"
unset TERMINAL_ZDOTDIR
if [[ -r "${ZDOTDIR:-$HOME}/.zshenv" ]]; then
  source "${ZDOTDIR:-$HOME}/.zshenv"
fi
if [[ -o interactive ]]; then
  source "$_terminal_dir/terminal.zsh"
fi
unset _terminal_dir
