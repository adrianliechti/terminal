# Tells Terminal about the directory, the prompts and the commands.
if set -q TERMINAL_DATA_DIR
    set -l rest (string match -v -- $TERMINAL_DATA_DIR (string split : -- $XDG_DATA_DIRS))
    set -gx XDG_DATA_DIRS (string join : -- $rest)
    set -e TERMINAL_DATA_DIR
end

status is-interactive; or exit

function _terminal_pwd --on-variable PWD
    printf '\e]7;file://%s%s\a' $hostname (string escape --style=url -- $PWD)
end

function _terminal_prompt --on-event fish_prompt
    set -q _terminal_started; or _terminal_pwd
    set -g _terminal_started 1
    printf '\e]133;A\a'
end

function _terminal_preexec --on-event fish_preexec
    printf '\e]133;C\a'
end

function _terminal_postexec --on-event fish_postexec
    printf '\e]133;D;%s\a' $status
end
