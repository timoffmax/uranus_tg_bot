#!/usr/bin/env bash
# PreToolUse hook (Bash): asks the user before a command that names the deploy script runs, because it deploys to or restarts the live bot.
# A safety net, not a security boundary: it matches the literal path only, not globs such as bin/dep*. Needs Linux (bash 4.4+, GNU sed); without jq it asks whenever the hook input mentions deploy.

set -uo pipefail

readonly SCRIPT_PATTERN='(^|/)deploy$'
readonly INTERPRETER_PATTERN='^(bash|sh|zsh|source|eval|xargs|exec)$'
readonly SOURCE_BUILTIN='.'
readonly READER_PATTERN='^(cat|less|more|head|tail|grep|nano|ls|wc|diff|file|stat|shellcheck)$'
readonly STRIPPED_CHARS="\"'\\\\"
readonly SEGMENT_SPLIT_SCRIPT='s/\$\(|[][;&|(){}`<>=,:]/\n/g'
readonly PATH_COLLAPSE_SCRIPT=':collapse; s#/\.?/#/#; t collapse'
readonly COMMAND_QUERY='.tool_input.command // ""'
readonly DEPLOY_WORD='deploy'
readonly JQ_BINARY='jq'
readonly HOOK_EVENT_NAME='PreToolUse'
readonly ASK_DECISION='ask'
readonly ASK_REASON='This command looks like it runs bin/deploy, which deploys to or restarts the live bot. Approve it only if you asked for a deploy.'
readonly NO_JQ_REASON='jq is not installed, so the deploy hook cannot read this command, and the hook input mentions deploy. Approve it only if it does not run bin/deploy or you asked for a deploy.'
readonly ASK_JSON_TEMPLATE='{"hookSpecificOutput": {"hookEventName": "%s", "permissionDecision": "%s", "permissionDecisionReason": "%s"}}\n'

# Prints the reason to ask about this hook input, or nothing when the command cannot run bin/deploy.
ask_reason() {
    local input="$1"
    local result=''
    local has_jq=false
    local command
    local segments
    local unquoted_input

    if command -v "$JQ_BINARY" > /dev/null 2>&1; then
        has_jq=true
    fi

    unquoted_input=$(printf '%s' "$input" | tr -d "$STRIPPED_CHARS")

    if [[ "$has_jq" == false ]] && [[ "$unquoted_input" == *"$DEPLOY_WORD"* ]]; then
        result="$NO_JQ_REASON"
    fi

    if [[ "$has_jq" == true ]]; then
        command=$(printf '%s' "$input" | "$JQ_BINARY" -r "$COMMAND_QUERY")
        segments=$(split_segments "$command")

        if command_runs_deploy "$segments"; then
            result="$ASK_REASON"
        fi
    fi

    printf '%s' "$result"
}

# Prints one command segment per line, without quotes and backslashes, with `/./` and `//` collapsed in paths.
split_segments() {
    local unquoted
    local split

    unquoted=$(printf '%s' "$1" | tr -d "$STRIPPED_CHARS")
    split=$(printf '%s' "$unquoted" | sed -E "$SEGMENT_SPLIT_SCRIPT")
    printf '%s' "$split" | sed -E "$PATH_COLLAPSE_SCRIPT"
}

# Succeeds when the command names the deploy script and could run it: some segment is not a reader, or an interpreter is present.
command_runs_deploy() {
    local segments="$1"
    local segment
    local word
    local first_word
    local -a words
    local result=1
    local names_script=false
    local has_interpreter=false
    local has_non_reader=false
    local could_run=false

    while IFS= read -r segment; do
        read -ra words <<< "$segment"
        first_word="${words[0]:-}"

        if [[ "$first_word" == "$SOURCE_BUILTIN" ]]; then
            has_interpreter=true
        fi

        if is_non_reader "$first_word"; then
            has_non_reader=true
        fi

        for word in "${words[@]}"; do
            if [[ "$word" =~ $SCRIPT_PATTERN ]]; then
                names_script=true
            fi

            if [[ "${word##*/}" =~ $INTERPRETER_PATTERN ]]; then
                has_interpreter=true
            fi
        done
    done <<< "$segments"

    if [[ "$has_interpreter" == true ]] || [[ "$has_non_reader" == true ]]; then
        could_run=true
    fi

    if [[ "$names_script" == true ]] && [[ "$could_run" == true ]]; then
        result=0
    fi

    return "$result"
}

# Succeeds when the word starts a command that may execute something, so it is not a known file reader.
is_non_reader() {
    local command_name="${1##*/}"
    local result=1
    local is_reader=false

    if [[ "$command_name" =~ $READER_PATTERN ]]; then
        is_reader=true
    fi

    if [[ "$command_name" != '' ]] && [[ "$is_reader" == false ]]; then
        result=0
    fi

    return "$result"
}

input=$(cat)
reason=$(ask_reason "$input")

if [[ "$reason" != '' ]]; then
    # shellcheck disable=SC2059 # The template is a constant; the reasons hold no quotes or backslashes.
    printf "$ASK_JSON_TEMPLATE" "$HOOK_EVENT_NAME" "$ASK_DECISION" "$reason"
fi
