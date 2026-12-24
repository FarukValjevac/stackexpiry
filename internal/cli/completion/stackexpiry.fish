# fish completion for stackexpiry

# True if the first argument is one of the given commands; a later argument can be a path with a command's name.
function __stackexpiry_command
  set -l words (commandline -opc)
  contains -- "$words[2]" $argv
end

complete -c stackexpiry -f

complete -c stackexpiry -n __fish_use_subcommand -l version -d 'Print the version'
complete -c stackexpiry -n __fish_use_subcommand -a scan -d 'List what ends soon in projects'
complete -c stackexpiry -n __fish_use_subcommand -a lookup -d 'Show end-of-life dates of a product'
complete -c stackexpiry -n __fish_use_subcommand -a deadlines -d 'Show crypto deadlines'
complete -c stackexpiry -n __fish_use_subcommand -a report -d 'Join JSON results into one Markdown report'
complete -c stackexpiry -n __fish_use_subcommand -a registry -d 'Validate the deadline files'
complete -c stackexpiry -n __fish_use_subcommand -a completion -d 'Print a completion script'
complete -c stackexpiry -n __fish_use_subcommand -a help -d 'Show all commands and flags'

complete -c stackexpiry -n '__stackexpiry_command scan lookup' -l offline -d 'Use only the built-in endoflife.date data'
complete -c stackexpiry -n '__stackexpiry_command scan deadlines report' -l lookahead -x -a '30d 8w 6m 1y all' -d 'Only what ends within this window'
complete -c stackexpiry -n '__stackexpiry_command scan' -l fail -d 'Exit with code 1 if something ends within the window'
complete -c stackexpiry -n '__stackexpiry_command scan' -l format -x -a 'text json sarif markdown' -d 'Output format'
complete -c stackexpiry -n '__stackexpiry_command scan' -l repos -r -F -d 'File with one folder or Git URL per line'
complete -c stackexpiry -n '__stackexpiry_command scan' -l org -x -d 'Every repository of a GitHub organisation or user'
complete -c stackexpiry -n '__stackexpiry_command scan' -l exclude -r -F -d 'Leave out paths that match'
complete -c stackexpiry -n '__stackexpiry_command scan' -l no-color -d 'Plain text even in a terminal'

complete -c stackexpiry -n '__stackexpiry_command scan' -a '(__fish_complete_directories)'
complete -c stackexpiry -n '__stackexpiry_command registry; and test (count (commandline -opc)) -gt 2' -a '(__fish_complete_directories)'
complete -c stackexpiry -n '__stackexpiry_command report' -F
complete -c stackexpiry -n '__stackexpiry_command deadlines' -a crypto
complete -c stackexpiry -n '__stackexpiry_command registry; and test (count (commandline -opc)) -eq 2' -a check
complete -c stackexpiry -n '__stackexpiry_command completion' -a 'bash zsh fish'
