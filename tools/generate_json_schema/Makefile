include ../tools.mk

ps: unit ${RTA} ${TRIDENT}
	$(ALPHASORT) fix
	go run ../format_unittests/format_unittests.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/v24/tools/generate_json_schema
	../ensure_no_files_with_dashes.sh

unit:  # runs only the unit tests
	go test ./...
