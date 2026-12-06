# Developing the Git Town source code

This page provides guidance for contributing to the Git Town codebase.
For a comprehensive understanding of the architecture,
refer to [ARCHITECTURE.md](ARCHITECTURE.md).

## Folders

This monorepo contains a number of codebases:

1. **internal** and **pkg**: Git Town, a CLI application written in Go
2. **website**: the Git Town website,
   an [mdBook](https://rust-lang.github.io/mdBook) application
3. **features**: end-to-end tests for Git Town
4. **installer**: the Windows installer for Git Town
5. **tools**: custom-made linters for the Git Town codebase

- source code for tool

## Setup

1. install [Go](https://golang.org) version 1.26
2. install [Make](https://www.gnu.org/software/make)
   - Mac and Linux users have this out of the box
   - Windows users can install
     [Make for Windows](https://gnuwin32.sourceforge.net/packages/make.htm) or
     run `choco install make` if [Chocolatey](https://chocolatey.org) is
     available.
3. If you want to use the Git Town executable compiled from source,
   add `~/go/bin` (or wherever `go install` puts executables on your machine) to
   your $PATH environment variable.
4. run all CI tests locally: <code type="make/command" dir="..">make test</code>
5. faster smoke test during development: `make test-go`
6. install Git Town locally into `~/go/bin`:
   <code type="make/command" dir="..">make install</code>
7. To auto-format changes when committing,
   run <code type="make/command" dir="..">make setup-githooks</code>.

## Dependencies

Add an external Go dependency:

- run `go get [dependency]` inside the Git Town folder to register the
  dependency
- use the new dependency somewhere in the code
- run `go mod vendor` to vendor it
- run `go mod tidy` to clean up

Update an external Go module:

```sh
go get <path>
```

Update all external Go modules:

<a type="make/command" dir="..">

```sh
make update
```

</a>

## Unit tests

Run unit tests for packages containing changes:

<a type="make/command" dir="..">

```sh
make unit
```

</a>

Run all unit tests no matter what has changed:

<a type="make/command" dir="..">

```sh
make unit-all
```

</a>

Run all unit tests with race detection:

<a type="make/command" dir="..">

```sh
make unit-race
```

</a>

Run an individual unit test:

```sh
go test src/cmd/root_test.go
go test src/cmd/root_test.go -v -run TestIsAcceptableGitVersion
```

## End-to-end tests

Git Town uses an extensive end-to-end test suite
that models a wide variety of situations in which Git Town can be used.
This helps ensure Git Town behaves correct in these situations
and debug Git Town when it doesn't.

### Run all E2E tests

Run the end-to-end tests during development (nicer output):

<a type="make/command" dir="..">

```sh
make cuke
```

</a>

Run the end-to-end tests as they run on CI:

<a type="make/command" dir="..">

```sh
make cukeall
```

</a>

### Run a subset of E2E tests

Run all tests in the `features/append` folder or file:

```sh
go test -- features/append
```

To run individual Cucumber scenarios,
add a `@this` flag to the scenario you want to run.
Example:

```cucumber
@this
Scenario: my awesome scenario
```

Then run only the scenarios that have a `@this` tag:

```sh
make cukethis
```

Run all files named `es.feature`:

```sh
find . -name es.feature | xargs go test --
```

### Stubbing out forges in E2E tests

Certain tests require that the Git remote points to an actual GitHub, Gitea,
GitLab, Bitbucket, or Forgejo address.
An example is using this value to determine the forge type.
Using such a setting would cause `git push` operations in this test to also go
to GitHub.
We want to avoid this, because it's slow, brittle,
and stresses the external forges.

To prevent this, keep the actual setting pointed to the local remote.
Set an environment variable `GIT_TOWN_FORGE_URL` with the desired value of the
[development remote](../website/src/preferences/dev-remote.md).
Git Town will use that value for internal calculations,
instead of what is configured in the repo.

### Running on Windows

If Cucumber tests produce garbled output on Windows,
try running them inside Git Bash.
See [this issue](https://github.com/cucumber/godog/issues/129) for details.

### Pausing end-to-end tests

To pause an end-to-end test so
that you have time to inspect the status of the Git repository created by the
test, add the step `And inspect the repo`.
The test runner will pause and print the path of the test workspace.
You can `cd` into that path in a separate terminal window
and inspect the repos there.
The developer's repo is in the `repo` folder.
The remote repo (that would normally be on GitHub) is in the `origin` folder.

### Finding the right SHAs

Some end-to-end tests contain placeholders for commit SHAs.
To find the correct placeholder, add the step `And inspect the commits`.
This displays all SHAs in the repo, together with the placeholder to be used.

Possible placeholders are defined in
[here](../internal/test/handlebars/expand.go).

## Inspecting variables

Inspect basic variables in a unit test:

```go
fmt.Printf("%#v\n", variable)
```

Inspect more complex variables:

```go
import "github.com/davecgh/go-spew/spew"

spew.Dump(variable)
```

- or -

```go
pretty.Ldiff(t, var1, var2)
```

### Debug an E2E test on the CLI

To see the CLI output of the shell commands in a Cucumber test,
as well as the Git commands that the Git Town test suite runs under the hood,
add a tag `@debug` above the feature or scenario you want to debug:

```cucumber
@debug @this
Scenario: my awesome scenario
```

To see all Git commands that the test runner and the Git Town command execute,
run the Git Town command with the `--verbose` option.
As an example, if the step `When I run "git-town append new"` mysteriously
fails, you could change it to `When I run "git-town append new -v"`.
Also add the tags `@debug @this` to see the CLI output on the console.

To get a quick glance of which status the repo is at any point in time,
insert the step `And display "<command_>"` running whatever command you want to
execute in the Git repo under test.
Example: `And display "git status"`.

To manually inspect the local
and remote Git repositories used in an end-to-end test,
insert the step `And inspect the repo`.
This step will make Cucumber print the path of the workspace and wait
until you hit ENTER.

### Debug an E2E test in VSCode

Debug a Godog Cucumber feature in [VSCode](https://code.visualstudio.com):

- open `main_test.go`
- change the path of the test to execute
- set a breakpoint in your test code
- run the `debug a test` configuration in the debugger

### Locate a hanging end-to-end test

End-to-end tests sometimes hang.
To find the hanging test,
you can execute subsets of tests using `go test -- features/<path>`
where path is either a subfolder or file inside the "features" folder.

Alternatively, open `main_test.go`,
change `Format` to `pretty` and `Concurrency` to 1,
and run the entire test suite.
The detailed output will give you hints at which test fails.

### Automatically update E2E test files

Our E2E tests act as
[golden files](https://en.wikipedia.org/wiki/Characterization_test): they embody
the expected output that all future test runs must match.
When we intentionally change Git Town's behavior,
we also need to update possibly hundreds of E2E tests.

To streamline this, run:

<a type="make/command" dir="..">

```bash
make cuke-update
```

</a>

When running in this mode, and an E2E test fails,
the test runner updates the `.feature` file, rather than failing the test.
You must then inspect the test files to verify
whether the updated tests are correct.

If needed, run <code type="make/command" dir="..">make fix</code> to format the
recorded Gherkin code.

### Configure the Cucumber IDE extension

To configure the official
[Cucumber extension](https://marketplace.visualstudio.com/items/?itemName=CucumberOpen.cucumber-official)
add this to your `settings.json` file:

```json
"cucumber.features": [
  "features/**/*.feature",
],
"cucumber.glue": [
  "internal/test/cucumber/steps.go"
]
```

This enables useful functionality:

- auto-complete steps in `.feature` files
- `go to definition` on a step in a feature file to see the code that runs
  when this step executes

## Run linters

Quick and efficient linter during development:

```sh
make lint
```

Run all linters reliably like on CI:

```sh
make lint-all
```

If the linter complains about formatting issues, run the formatters:

<a type="make/command" dir="..">

```sh
make fix
```

</a>

The Git Town codebase relies heavily on automation like linters to find
as many code smells as possible.
If a linter creates false positive warnings, it is okay to
[disable it for that line](https://golangci-lint.run/usage/false-positives).

### Sum types

Go has no sum types.
Git Town models them as sealed interfaces.
A sealed interface has an unexported method that only its variants implement.
Mark such an interface with `//sumtype:decl`:

```go
// Result is the result of an API call that the APICache stores.
//
//sumtype:decl
type Result interface {
	isResult()
}

type lookupResult struct{}

func (self lookupResult) isResult() {}
```

The gochecksumtype linter in `make lint` checks type switches over sum types.
Each switch must list all variants explicitly.
A `default` clause that doesn't panic turns off this check for its switch.
To also check such switches, run:

```sh
go run github.com/alecthomas/go-check-sumtype/cmd/go-check-sumtype@v0.5.0 -default-signifies-exhaustive=false ./...
```

## Debug the dialogs

Run `git town debug` to see the commands to manually test Git Town's dialogs.

## Learn about the code and test architecture

See file [ARCHITECTURE.md](ARCHITECTURE.md).

## Website

The source code for the [website](https://www.git-town.com) is in the
[website](../website) folder.
This folder contains its own [Makefile](../website/Makefile)
for activities related to working on the website.

To work on the website, cd into the `website` folder
and run <code type="make/command" dir="../website">make serve</code> to start a
local development server.
The production site auto-updates on changes to the `main` branch.
The site hoster is [Netlify](https://www.netlify.com).
Netlify configuration is in [netlify.toml](../website/netlify.toml).
