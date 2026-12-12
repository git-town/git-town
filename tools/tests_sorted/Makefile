include ../tools.mk

ps: unit ${RTA} ${TRIDENT}
	$(ALPHASORT) fix
	$(GO) run ../format_unittests/format_unittests.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/tests_sorted
	../ensure_no_files_with_dashes.sh

unit: ${RTA}  # runs only the unit tests
	$(GO) test ./...
