include ../tools.mk

ps: unit ${RTA} ${TRIDENT}
	$(ALPHASORT) fix
	go run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/lint_cached_connectors
	../ensure_no_files_with_dashes.sh

unit:  # runs the unit tests
	@env GOGC=off go test ./...
