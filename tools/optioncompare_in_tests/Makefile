include ../tools.mk

ps: unit ${RTA} ${TRIDENT}
	$(ALPHASORT) fix
	go run ../format_unittests/format_unittests.go
	go run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/optioncompare_in_tests
	../ensure_no_files_with_dashes.sh

unit:  # runs only the unit tests
	go test ./...
