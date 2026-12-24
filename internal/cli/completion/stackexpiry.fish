# fish completion for stackexpiry
complete -c stackexpiry -f

complete -c stackexpiry -n __fish_use_subcommand -l version -d 'Print the version'
complete -c stackexpiry -n __fish_use_subcommand -a scan -d 'List what ends soon in projects'
complete -c stackexpiry -n __fish_use_subcommand -a lookup -d 'Show end-of-life dates of a product'
complete -c stackexpiry -n __fish_use_subcommand -a deadlines -d 'Show crypto deadlines'
complete -c stackexpiry -n __fish_use_subcommand -a report -d 'Join JSON results into one Markdown report'
complete -c stackexpiry -n __fish_use_subcommand -a registry -d 'Validate the deadline files'
complete -c stackexpiry -n __fish_use_subcommand -a completion -d 'Print a completion script'
complete -c stackexpiry -n __fish_use_subcommand -a help -d 'Show all commands and flags'

complete -c stackexpiry -n '__fish_seen_subcommand_from scan lookup' -l offline -d 'Use only the built-in endoflife.date data'
complete -c stackexpiry -n '__fish_seen_subcommand_from scan deadlines report' -l lookahead -x -a '30d 8w 6m 1y all' -d 'Only what ends within this window'
complete -c stackexpiry -n '__fish_seen_subcommand_from scan' -l fail -d 'Exit with code 1 if something ends within the window'
complete -c stackexpiry -n '__fish_seen_subcommand_from scan' -l format -x -a 'text json sarif markdown' -d 'Output format'
complete -c stackexpiry -n '__fish_seen_subcommand_from scan' -l repos -r -F -d 'File with one folder or Git URL per line'
complete -c stackexpiry -n '__fish_seen_subcommand_from scan' -l org -x -d 'Every repository of a GitHub organisation or user'
complete -c stackexpiry -n '__fish_seen_subcommand_from scan' -l exclude -r -F -d 'Leave out paths that match'
complete -c stackexpiry -n '__fish_seen_subcommand_from scan' -l no-color -d 'Plain text even in a terminal'

complete -c stackexpiry -n '__fish_seen_subcommand_from scan check' -a '(__fish_complete_directories)'
complete -c stackexpiry -n '__fish_seen_subcommand_from report' -F
complete -c stackexpiry -n '__fish_seen_subcommand_from deadlines' -a crypto
complete -c stackexpiry -n '__fish_seen_subcommand_from registry; and not __fish_seen_subcommand_from check' -a check
complete -c stackexpiry -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish'
