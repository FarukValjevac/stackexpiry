#compdef stackexpiry
_stackexpiry() {
  local curcontext=$curcontext state line
  typeset -A opt_args
  local lookahead='--lookahead=[only what ends within this window]:window:(30d 8w 6m 1y all)'
  local offline='--offline[use only the built-in endoflife.date data]'

  _arguments -C \
    '--version[print the version]' \
    '1:command:((
      scan\:"list what ends soon in projects"
      lookup\:"show end-of-life dates of a product"
      deadlines\:"show crypto deadlines"
      report\:"join JSON results into one Markdown report"
      registry\:"validate the deadline files"
      completion\:"print a completion script"
      help\:"show all commands and flags"
    ))' \
    '*:: :->arguments' && return

  [[ $state == arguments ]] || return 1
  # -A: a flag after the first path would be read as a path.
  case $words[1] in
    scan)
      _arguments -A '-*' $offline $lookahead \
        '--fail[exit with code 1 if something ends within the window]' \
        '--format=[output format]:format:(text json sarif markdown)' \
        '--repos=[file with one folder or Git URL per line]:file:_files' \
        '--org=[every repository of a GitHub organisation or user]:name:' \
        '*--exclude=[leave out paths that match]:pattern:_files' \
        '--no-color[plain text even in a terminal]' \
        '*:folder:_files -/'
      ;;
    lookup) _arguments -A '-*' $offline '1:product:' '2:cycle:' ;;
    deadlines) _arguments -A '-*' $lookahead '1:area:(crypto)' ;;
    report) _arguments -A '-*' $lookahead '*:JSON result:_files' ;;
    registry) _arguments '1:command:(check)' '2:folder:_files -/' ;;
    completion) _arguments '1:shell:(bash zsh fish)' ;;
  esac
}

# Loaded from a completion folder, this file is the function itself; otherwise register it.
if [[ $funcstack[1] == _stackexpiry ]]; then
  _stackexpiry "$@"
else
  compdef _stackexpiry stackexpiry
fi
