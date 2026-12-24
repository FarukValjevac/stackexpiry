# bash completion for stackexpiry, without bash 4 features, because macOS comes with bash 3.2.
_stackexpiry() {
  local commands="scan lookup deadlines report registry completion help"
  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD - 1]} words=""
  # bash splits --format=json into three words.
  if [[ $cur == "=" ]]; then
    cur=""
  elif [[ $prev == "=" ]]; then
    prev=${COMP_WORDS[COMP_CWORD - 2]}
  fi

  # Where a path is expected, words stays empty and "-o default" completes files.
  if ((COMP_CWORD == 1)); then
    words="$commands --version"
  else
    case $prev in
      --format) words="text json sarif markdown" ;;
      --lookahead) words="30d 8w 6m 1y all" ;;
      --exclude | --repos | --org) ;;
      *)
        case ${COMP_WORDS[1]}:$cur in
          scan:-*) words="--offline --lookahead --fail --format --repos --org --exclude --no-color" ;;
          lookup:-*) words="--offline" ;;
          deadlines:-* | report:-*) words="--lookahead" ;;
          deadlines:*) words="crypto" ;;
          registry:*) ((COMP_CWORD == 2)) && words="check" ;;
          completion:*) words="bash zsh fish" ;;
        esac
        ;;
    esac
  fi
  COMPREPLY=($(compgen -W "$words" -- "$cur"))
}
complete -o default -F _stackexpiry stackexpiry
