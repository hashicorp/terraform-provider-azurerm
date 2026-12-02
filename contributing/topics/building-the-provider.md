# Building the Provider

## Requirements

* [Terraform](https://developer.hashicorp.com/terraform/install) 1.x. Some features need a newer release, for example list resources need 1.14.
* [Go](https://golang.org/doc/install) at the version in `.go-version`

### On Windows

If you're on Windows you'll also need:

* [Git Bash for Windows](https://git-scm.com/download/win)
* [Make for Windows](http://gnuwin32.sourceforge.net/packages/make.htm)

For *GNU32 Make*, make sure its bin path is added to PATH environment variable.

For *Git Bash for Windows*, at the step of "Adjusting your PATH environment", please choose "Use Git and optional Unix tools from Windows Command Prompt".

Or install via [Chocolatey](https://chocolatey.org/install) (`Git Bash for Windows` must be installed per steps above)

```powershell
choco install make golang terraform -y
refreshenv
```

You must run `Developing the Provider` commands in `bash` because `sh` scripts are invoked as part of these.

You may hit issues with `make build` telling you every file needs to be formatted as a result of line endings. To avoid this issue set your git config using `git config --global core.autocrlf false`. This will tell git to use the source `LF` rather than the Windows default of `CRLF`.

You may get errors when cloning the repository on Windows that end with `Filename too long`. To avoid this issue set your git config using `git config --system core.longpaths true`. This will tell git to allow file names longer than 260 characters which is the default on Windows.

## Developing the Provider

Clone the repository anywhere and run `make` from its root. Add `$HOME/go/bin` (or `$GOPATH/bin` if you set one) to your `PATH`, since that is where the built provider goes.

```sh
git clone git@github.com:hashicorp/terraform-provider-azurerm
cd terraform-provider-azurerm
```

The tooling the provider uses is pinned (Go tools such as golangci-lint, terrafmt and gofumpt in `.tools/go.mod`; shellcheck, yamllint and markdownlint-cli2 in the `GNUmakefile`) and installed into `.tools/bin` by make as needed, so nothing has to be installed by hand; `make tools` installs all of it up front. The non-Go tools need `python3` and `npm` on the machine; terraform itself is expected to already be on your PATH.

At this point you can compile the provider by running `make build`, which puts the binary in `$HOME/go/bin` (or `$GOPATH/bin`).

```sh
make build
# ... make output omitted ...
# The provider binary will be output to:
#   $GOPATH/bin/terraform-provider-azurerm
# ...
```

You can also cross-compile if necessary:

```sh
GOOS=windows GOARCH=amd64 make build
```

In order to run the `Unit Tests` for the provider, you can run:

```sh
make test
```

The majority of tests in the provider are `Acceptance Tests` - which provisions real resources in Azure. It's possible to run the entire acceptance test suite by running `make testacc` - however it's likely you'll want to run a subset, which you can do using a prefix, by running:

```sh
make acctests SERVICE='<service>' TESTARGS='-run=<nameOfTheTest>' TESTTIMEOUT='60m'
```

* `<service>` is the name of the folder which contains the file with the test(s) you want to run. The available folders are found in `internal/services/`. So examples are `mssql`, `compute` or `network`
* `<nameOfTheTest>` should be self-explanatory as it is the name of the test you want to run. An example could be `TestAccMsSqlServerExtendedAuditingPolicy_basic`. Since `-run` can be used with regular expressions you can use it to specify multiple tests like in `TestAccMsSqlServerExtendedAuditingPolicy_` to run all tests that match that expression

The following Environment Variables must be set in your shell prior to running acceptance tests:

* `ARM_CLIENT_ID`
* `ARM_CLIENT_SECRET`
* `ARM_SUBSCRIPTION_ID`
* `ARM_TENANT_ID`

For more information on the environment variables above, see [Azure Provider: Authenticating using a Service Principal with a Client Secret](https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/guides/service_principal_client_secret)

* `ARM_ENVIRONMENT`: This defaults to `public`. See [from_name.go](https://github.com/hashicorp/go-azure-sdk/blob/e69969765468264aac1f33333f6d93887c816327/sdk/environments/from_name.go) for other possible values.
* `ARM_TEST_LOCATION`: The primary location where test resources can be created, use `az account list-locations` CLI command to see list of available locations.
* `ARM_TEST_LOCATION_ALT`: The secondary location where test resources can be created. Some acceptance tests require the use of multiple locations.
* `ARM_TEST_LOCATION_ALT2`: The tertiary location where test resources can be created. Some acceptance tests require the use of multiple locations.

**Note:** Acceptance tests create real resources in Azure which often cost money to run.

---

## Running Linting and Validation Locally

Run checks from the repository root using `GNUmakefile` targets and the pinned binaries in `.tools/bin/` rather than globally installed tools.

| Purpose | Command | Notes |
| --- | --- | --- |
| Format Go code & whitespace | `make fmt` | Runs `gofmt`, `gofumpt`, and whitespace fixes |
| Sort & group Go imports | `make goimports` | Runs `golangci-lint fmt -E goimports,gci` |
| Format HCL in tests & docs | `make terrafmt` | Formats Terraform blocks in `*_test.go` and `website/**/*.html.markdown` |
| Run `go:generate` directives | `make generate` | Regenerates `*_resource_identity_gen_test.go` and other generated files (`make gencheck` verifies clean diff) |
| Check/fix license headers | `make copyright` / `make copyright-fix` | Uses `license-eye` per `.licenserc.yaml` |
| Lint changed Go packages (committed) | `make lint-diff` | Selects packages with committed changes vs. `origin/main` and lints their working-tree files via `.tools/bin/golangci-with-modules` (`azproviderlint` + `tfproviderlint`); in forks, keep `origin/main` up to date |
| Lint Go packages directly | `.tools/bin/golangci-with-modules run ./internal/services/<service>/...` | Build once via `make golangci-with-modules` first; use this for uncommitted edits or new packages not yet committed against `origin/main` |
| Check schema properties (CI diff mode) | `bash ./scripts/checks/pr-guide-suggestions.sh` | Reproduces CI (`SL002`–`SL013`, `SL001` disabled) on tracked flat-layout `*_resource.go` / `*_data_source.go` / `*_datasource.go` files changed since `origin/main` (new files must be tracked in git; per-entity subpackages are not matched by diff mode) |
| Check schema properties (per-entity subpackage) | `go run ./internal/tools/pr-guide-suggestions check -disable SL001 ./internal/services/<service>/resources/<name>` | Scans the entire subpackage without diff filtering; act only on findings for properties you added (renaming existing properties is a breaking change) |
| Validate docs & `## API Providers` | `make document-validate` (auto-fix: `make document-fix`) | CI runs `make document-validate` across the repo; `make document-fix` modifies files and still exits `0` on remaining errors, so always re-run validate afterward. Scope to one service with `go run ./internal/tools/document-fmt/main.go validate -s <service>` (or `fix -s <service> --rules S001` for generated `## API Providers` sections, including sibling docs) |
| Lint touched resource docs | `ONLY_RESOURCE=azurerm_<name> make document-lint` | Scope to touched resources; whole-repo `make document-lint` can fail on legacy docs |
| Website, spelling & link checks | `make website-lint`, `make typos`, `make linkcheck-local`, `make markdownlint` | Checks doc format, locale-free Learn links, spelling, internal doc links, and markdown style |
| Sync dependencies | `make depscheck` | Verifies `go.mod`, `go.sum`, `vendor/`, and `.tools/` are in sync (also run in CI on Go changes) |
| Local subset of CI checks | `make pr-check` | Runs `generate`, `build`, `test`, `lint`, and `website-lint` (does not run all CI checks — e.g. `gencheck`, `depscheck`, `copyright`, `document-validate`, `linkcheck-local`, `markdownlint`, or `typos`) |

---

## Using the locally compiled provider

After successfully compiling the Azure Provider, you must [instruct Terraform to use your locally compiled provider binary](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers) instead of the official binary from the Terraform Registry.

For example, add the following to `~/.terraformrc` for a provider binary located in `/home/developer/go/bin`:

```hcl
provider_installation {

  # Use /home/developer/go/bin as an overridden package directory
  # for the hashicorp/azurerm provider. This disables the version and checksum
  # verifications for this provider and forces Terraform to look for the
  # azurerm provider plugin in the given directory.
  dev_overrides {
    "hashicorp/azurerm" = "/home/developer/go/bin"
  }

  # For all other providers, install them directly from their origin provider
  # registries as normal. If you omit this, Terraform will _only_ use
  # the dev_overrides block, and so no other providers will be available.
  direct {}
}
```

---

## Scaffolding the website documentation

You can scaffold the documentation for a Data Source by running:

```sh
make scaffold-website BRAND_NAME="Resource Group" RESOURCE_NAME="azurerm_resource_group" RESOURCE_TYPE="data"
```

You can scaffold the documentation for a Resource by running:

```sh
make scaffold-website BRAND_NAME="Resource Group" RESOURCE_NAME="azurerm_resource_group" RESOURCE_TYPE="resource" RESOURCE_ID="/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/group1"
```
