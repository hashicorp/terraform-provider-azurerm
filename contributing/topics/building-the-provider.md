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

The tooling the provider uses is pinned (Go tools such as golangci-lint, terrafmt, gofumpt, shfmt and checkmake in `.tools/go.mod`; shellcheck, yamllint and markdownlint-cli2 in the `GNUmakefile`) and installed into `.tools/bin` by make as needed, so nothing has to be installed by hand; `make tools` installs all of it up front. The non-Go tools need `python3` and `npm` on the machine; terraform itself is expected to already be on your PATH.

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

Run `make help` for all formatting, generation, linting and documentation targets. Caveats not covered there:

- `make pr-check` runs only `generate`, `build`, `test`, `lint` and `website-lint`. CI also runs `gencheck`, `depscheck`, `copyright`, `document-validate`, `linkcheck-local`, `markdownlint` and `typos`, among others.
- `make lint-diff` only lints packages with committed changes relative to `origin/main` (keep it up to date in forks). To lint uncommitted or new packages:

  ```sh
  make golangci-with-modules
  .tools/bin/golangci-with-modules run ./internal/services/<service>/...
  ```

- The schema linter (`pr-guide-suggestions`) has no `make` target. `bash ./scripts/checks/pr-guide-suggestions.sh` reproduces the CI run against properties added since `origin/main`. For per-entity subpackages, run it on the directory and only act on findings for properties you added:

  ```sh
  go run ./internal/tools/pr-guide-suggestions check -disable SL001 ./internal/services/<service>/resources/<name>
  ```

- Whole-repo `make document-lint` can fail on legacy docs, and `make document-fix` exits `0` even when manual fixes remain. Scope both to what you touched, then re-validate:

  ```sh
  ONLY_RESOURCE=azurerm_<name> make document-lint
  go run ./internal/tools/document-fmt/main.go fix -s <service>
  go run ./internal/tools/document-fmt/main.go validate -s <service>
  ```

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
