include ../tools.mk

ps: unit ${RTA} ${TRIDENT}
	go run ../format_unittests/format_unittests.go
	go run ../format_self/format_self.go
	$(ALPHASORT) fix
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/use_equal
	../ensure_no_files_with_dashes.sh

unit:  # runs only the unit tests
	go test ./...
