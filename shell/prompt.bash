# Source once in Git Bash or Bash. Preserve the original prompt outside a workspace.
if [[ -z ${_singularity_installed-} ]]; then
    _singularity_installed=1
    _singularity_original=$PS1
    _singularity_refresh() {
        local previous=$?
        _singularity_context=$(command singularity shell prompt 2>/dev/null)
        if [[ -n $_singularity_context ]]; then
            PS1='\[\e[32m\]\u@\h \[\e[36m\]${MSYSTEM:+$MSYSTEM }\[\e[33m\]\w \[\e[95m\]${_singularity_context}\[\e[0m\]\n\$ '
        else
            PS1=$_singularity_original
        fi
        return "$previous"
    }
    if (( BASH_VERSINFO[0] > 5 || (BASH_VERSINFO[0] == 5 && BASH_VERSINFO[1] >= 1) )); then
        PROMPT_COMMAND=("${PROMPT_COMMAND[@]}" _singularity_refresh)
    else
        PROMPT_COMMAND="${PROMPT_COMMAND:+$PROMPT_COMMAND$'\n'}_singularity_refresh"
    fi
fi