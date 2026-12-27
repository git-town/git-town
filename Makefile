include versions.mk

RTA          = tools/rta@$(RTA_VERSION)$(EXE)
TRIDENT      = tools/trident@$(TRIDENT_VERSION)$(EXE)
CONC         = $(RTA) --include=go conc
CONTEST      = $(RTA) contest
DEADCODE     = $(RTA) --include=go deadcode
DEPTH        = $(RTA) depth
EXHAUSTRUCT  = $(RTA) --include=go exhaustruct
GO           = $(RTA) go
GOVULNCHECK  = $(RTA) --include=go govulncheck
NPM          = $(RTA) npm
NPX          = $(RTA) npx
NODE         = $(RTA) node
SCC          = $(RTA) scc
TEXTRUNNER   = $(NODE) node_modules/.bin/text-runner

bitbucketcloud-golden-files: ${RTA}  # downloads the golden files for the Bitbucket Cloud connector tests
	@$(GO) -C tools/bitbucketcloud_golden_files build && ./tools/bitbucketcloud_golden_files/bitbucketcloud_golden_files .

ci-win: install node_modules ${TRIDENT} ${RTA}  # runs the commands that the Windows CI runs
	@$(TRIDENT) lint --scope=branch --show=verbose

contest: ${RTA}  # run the Contest server
	@$(CONTEST)

cuke: install  # runs all end-to-end tests
	@env $(GO_TEST_ARGS) $(GO) test -v

cuke-file: install  # runs the end-to-end tests in FILE
	@env $(GO_TEST_ARGS) $(GO) test -- "$(FILE)"

cuke-prof: install  # creates a flamegraph for the end-to-end tests
	env $(GO_TEST_ARGS) $(GO) test . -v -cpuprofile=godog.out
	@rm git-town.test
	@echo Please open https://www.speedscope.app and load the file godog.out

cukesmoke: install  # run the smoke E2E tests
	@env $(GO_TEST_ARGS) smoke=1 $(GO) test . -v -count=1

cukesmokewin: install  # runs the smoke E2E tests on Windows
	@env smoke=1 $(GO) test . -v -count=1

cukethis: install  # runs the end-to-end tests that have a @this tag
	@env $(GO_TEST_ARGS) cukethis=1 $(GO) test . -v -count=1

cukethiswin: export cukethis = 1
cukethiswin: ${RTA}  # runs the end-to-end tests that have a @this tag on Windows
	$(GO) install -ldflags "-X github.com/git-town/git-town/v24/internal/cmd.version=-dev -X github.com/git-town/git-town/v24/internal/cmd.buildDate=1/2/3"
	powershell -Command "$(GO) test . -v -count=1"

cuke-update: install  # updates the E2E tests based on the actual behavior of Git Town
	@env $(GO_TEST_ARGS) cukeupdate=1 $(GO) test . -v -count=1
	make --no-print-directory fix

cuke-update-this: install  # updates the E2E tests that have a @this tag
	@env $(GO_TEST_ARGS) cukeupdate=1 cukethis=1 $(GO) test . -v -count=1
	make --no-print-directory fix

cukeverbose: install  # run all tests in "verbose.feature" files
	@env $(GO_TEST_ARGS) verbose=1 $(GO) test . -v -count=1

cukewin: install  # runs all end-to-end tests on Windows
	$(GO) test . -v -count=1

dependencies: ${RTA}  # prints the dependencies between the internal Go packages
	@$(DEPTH) . | grep git-town

doc: install node_modules ${RTA}  # tests the documentation
	@$(TEXTRUNNER) --offline

fix: ${TRIDENT} ${RTA}  # runs all linters and auto-fixes
# TODO: remove --scope=all once https://github.com/kevgo/trident/issues/526 is fixed
	$(TRIDENT) fix --scope=all

full: ${TRIDENT} ${RTA}  # runs all tests
	@$(TRIDENT) full
	@make --no-print-directory cuke

fix-optioncompare-in-tests: ${RTA}
	@$(GO) -C tools/optioncompare_in_tests build && ./tools/optioncompare_in_tests/optioncompare_in_tests github.com/git-town/git-town/v24/...

generate-json-schema: ${RTA}  # exports the JSON-Schema for the configuration file
	$(GO) -C tools/generate_json_schema build && ./tools/generate_json_schema/generate_json_schema > docs/git-town.schema.json

help:  # prints all available targets
	@grep -h -E '^[a-zA-Z_-]+:.*?# .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?# "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

install: ${RTA}  # builds for the current platform
	@$(GO) install -ldflags="-s -w"

lint: node_modules ${TRIDENT} ${RTA}  # lints the main codebase concurrently
	$(TRIDENT) lint

lint-cached-connectors: ${RTA}
	@$(GO) -C tools/lint_cached_connectors build && ./tools/lint_cached_connectors/lint_cached_connectors

lint-collector-addf: ${RTA}
	@$(GO) run ./tools/collector_addf

lint-iterate-map: ${RTA}
	@$(GO) run ./tools/iterate_map

lint-messages-sorted: ${RTA}
	@$(GO) -C tools/messages_sorted build && ./tools/messages_sorted/messages_sorted

lint-optioncompare: ${RTA}
	@$(GO) run ./tools/optioncompare github.com/git-town/git-town/v24/...

lint-print-config: ${RTA}
	@$(GO) -C tools/print_config_exhaustive build && ./tools/print_config_exhaustive/print_config_exhaustive

lint-smoke: ${RTA}  # runs only the essential linters
	@$(EXHAUSTRUCT) -test=false -explicit "-enforce-rx=github.com/git-town/git-town.*" github.com/git-town/git-town/...
# @$(RTA) ireturn --reject="github.com/git-town/git-town/v24/pkg/prelude.Option" github.com/git-town/git-town/...

lint-steps: ${RTA}
	@$(GO) -C tools/lint_steps build && cd tools/lint_steps && ./lint_steps

lint-tests-sorted: ${RTA}
	@$(GO) -C tools/tests_sorted build && ./tools/tests_sorted/tests_sorted

lint-use-equal: ${RTA}
	@$(GO) -C tools/use_equal build && ./tools/use_equal/use_equal

postedit: ${TRIDENT} ${RTA}  # used inside the agentic loop
	@$(TRIDENT) postedit

ps: install node_modules ${TRIDENT} ${RTA}  # runs the pitstop command
# TODO: remove --scope=all once https://github.com/kevgo/trident/issues/526 is fixed
	@$(TRIDENT) pitstop --scope=all

ps-all: ps ${RTA} ${TRIDENT}  # runs all linters
	@$(CONC) --show=verbose \
		"$(GOVULNCHECK) ./..." \
		"cd website && make test" \
		"cd tools/biome_version && make ps" \
		"cd tools/bitbucketcloud_golden_files && make ps" \
		"cd tools/collector_addf && make ps" \
		"cd tools/format_cmp_or && make ps" \
		"cd tools/format_self && make ps" \
		"cd tools/format_unittests && make ps" \
		"cd tools/generate_json_schema && make ps" \
		"cd tools/generate_opcodes_all && make ps" \
		"cd tools/iterate_map && make ps" \
		"cd tools/lint_cached_connectors && make ps" \
		"cd tools/lint_steps && make ps" \
		"cd tools/messages_sorted && make ps" \
		"cd tools/optioncompare && make ps" \
		"cd tools/optioncompare_in_tests && make ps" \
		"cd tools/print_config_exhaustive && make ps" \
		"cd tools/stats_release && make ps" \
		"cd tools/go_version && make ps" \
		"cd tools/tests_sorted && make ps" \
		"cd tools/use_equal && make ps"

setup-ci: ${TRIDENT} ${RTA}  # sets up the CI environment
	${TRIDENT} install

setup-githooks: ${TRIDENT} ${RTA}  # installs a Git pre-commit hook that auto-formats code
	@$(TRIDENT) init:githook

stats: ${RTA}  # shows code statistics
	@find . -type f \
		| grep -v './node_modules' \
		| grep -v '\./vendor/' \
		| grep -v '\./.git/' \
		| grep -v './website/book' \
		| xargs $(SCC)

stats-release: ${RTA}  # displays statistics about the changes since the last release
	@$(GO) -C tools/stats_release build && (cd tools/stats_release && ./stats_release v${RELEASE_VERSION})

sync-biome-version: ${RTA}  # updates the schema version in biome.json to the Biome version in run-that-app
	@$(GO) -C tools/biome_version build && ./tools/biome_version/biome_version

sync-go-version: ${RTA}  # updates all Go versions in the codebase to the one in go.mod
	@GOWORK=off $(GO) -C tools/go_version build && ./tools/go_version/go_version
	$(GO) mod tidy
	$(GO) work vendor

todo:  # displays all TODO items
	@git grep --color=always --line-number TODO ':!vendor' \
		| grep -v Makefile \
		| grep -v ':= context.'

UNIT_TEST_DIRS = \
	./internal/... \
	./pkg/... \
	./tools/biome_version/... \
	./tools/bitbucketcloud_golden_files/... \
	./tools/format_self/... \
	./tools/format_unittests/... \
	./tools/generate_opcodes_all/... \
	./tools/lint_cached_connectors/... \
	./tools/lint_steps/... \
	./tools/messages_sorted/... \
	./tools/optioncompare_in_tests/... \
	./tools/stats_release/... \
	./tools/go_version/... \
	./tools/tests_sorted/...

unit: install  # runs only the unit tests for changed code
	@env GOGC=off $(GO) test -timeout=30s $(UNIT_TEST_DIRS)

unit-file: ${RTA}  # runs unit tests in FILE's package or directory
	@package="$(FILE)"; \
	if [ -d "$$package" ]; then package="$$(cd "$$package" && pwd)"; fi; \
	case "$$package" in *_test.go) package="$$(cd "$$(dirname "$$package")" && pwd)" ;; esac; \
	case "$$package" in \
		*/internal/test/commands|*/internal/test/commands/) make --no-print-directory install || exit 1 ;; \
	esac; \
	env GOGC=off $(GO) test $(ARGS) "$$package"

unit-all: install  # runs all the unit tests
	env GOGC=off $(GO) test -count=1 -shuffle=on -timeout=60s $(UNIT_TEST_DIRS)
	make --no-print-directory unit-text-runner

unit-race: install  # runs all the unit tests with race detector
	env GOGC=off $(GO) test -count=1 -timeout 60s -race $(UNIT_TEST_DIRS)
	cd website && make --no-print-directory unit

unit-text-runner: ${RTA} node_modules
	@$(NODE) --test text-runner/**/*.test.ts

unit-text-runner-file: ${RTA} node_modules
	@$(NODE) --test "$(FILE)"

unit-text-runner-only: ${RTA} node_modules
	@$(NODE) --test-only "$(FILE)"

update: ${RTA}  # updates all dependencies
	$(GO) get -u ./...
	$(GO) -C tools/optioncompare get -u ./...
	$(GO) mod tidy
	$(GO) work vendor
	rm -rf node_modules package-lock.json
	$(NPX) -y npm-check-updates -u
	$(NPM) install
	$(RTA) --update

# --- HELPER TARGETS --------------------------------------------------------------------------------------------------------------------------------

.PHONY: bootstrap-rta
bootstrap-rta: ${RTA}

deadcode: ${RTA}
	@$(RTA) --install deadcode
	@$(CONC) --error-on-output --show=failed \
		"$(DEADCODE) github.com/git-town/git-town/tools/biome_version" \
		"$(DEADCODE) github.com/git-town/git-town/tools/format_self" \
		"$(DEADCODE) github.com/git-town/git-town/tools/format_unittests" \
		"$(DEADCODE) github.com/git-town/git-town/tools/stats_release" \
		"$(DEADCODE) github.com/git-town/git-town/tools/go_version" \
		"$(DEADCODE) github.com/git-town/git-town/tools/lint_steps" \
		"$(DEADCODE) -test github.com/git-town/git-town/v24 \
			| grep -v BranchExists \
			| grep -v 'Create$$' \
			| grep -v CreateFile \
			| grep -v CreateGitTown \
			| grep -v EditDefaultMessage \
			| grep -v EmptyConfigSnapshot \
			| grep -v FileExists \
			| grep -v FileHasContent \
			| grep -v IsGitRepo \
			| grep -v Memoized.AsFixture \
			| grep -v NewCommitMessages \
			| grep -v NewLineageWith \
			| grep -v NewSHAs \
			| grep -v NoError2 \
			| grep -v pkg/prelude/ptr.go \
			| grep -v Paniced \
			| grep -v Set.Add \
			| grep -v Set.Contains \
			| grep -v UseCustomMessageOr \
			| grep -v UseDefaultMessage \
			|| true"

ifeq ($(OS),Windows_NT)
${RTA}:
	@rm -f tools/rta*
	@(cd tools && powershell -NoProfile -ExecutionPolicy Bypass -Command "& ([scriptblock]::Create((Invoke-WebRequest -UseBasicParsing https://raw.githubusercontent.com/kevgo/run-that-app/main/download.ps1).Content)) -Version ${RTA_VERSION}")
	@cp tools/rta.exe ${RTA}
else
${RTA}:
	@rm -f tools/rta*
	@(cd tools && curl https://raw.githubusercontent.com/kevgo/run-that-app/main/download.sh | sh -s -- --version ${RTA_VERSION} --name rta@${RTA_VERSION})
	@ln -s rta@${RTA_VERSION}${EXE} tools/rta${EXE}
endif

${TRIDENT}:
	@rm -f tools/trident*
	@(cd tools && curl https://raw.githubusercontent.com/kevgo/trident/main/download.sh | sh -s -- --version ${TRIDENT_VERSION} --name trident@${TRIDENT_VERSION})
	@ln -s trident@${TRIDENT_VERSION}${EXE} tools/trident${EXE}

node_modules: package-lock.json ${RTA}
	@echo "Installing Node based tools"
	$(NPM) ci
	@touch package-lock.json  # update timestamp so that Make doesn't re-install it on every command
	@touch node_modules  # update timestamp so that Make doesn't re-install it on every command

.DEFAULT_GOAL := help
GO_TEST_ARGS = LANG=C GOGC=off
RELEASE_VERSION := "24.3.0"
