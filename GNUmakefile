TEST?=$$(go list ./... |grep -v 'vendor'|grep -v 'examples')
ifeq ($(origin TEST), file)
UNIT_TEST?=$$(./scripts/list-unit-test-pkgs.sh)
else
UNIT_TEST?=$(TEST)
endif
TESTTIMEOUT=180m
TF_SCHEMA_PANIC_ON_ERROR=1

# Go dev tools are built into .tools/bin (gitignored) from the versions pinned in .tools/go.mod,
# the single source of truth for make and CI (dependabot keeps them bumped). Each target lists
# the tool binaries it needs as prerequisites, so the first run builds them and nothing has to
# be go installed by hand. .tools/bin is also prepended to PATH so the check scripts and
# go generate (which shell out to goimports/gofumpt/terrafmt by name) use the pinned builds.
TOOLS_BIN=.tools/bin
ACTIONLINT=$(TOOLS_BIN)/actionlint
CHANGELOGGY=$(TOOLS_BIN)/changeloggy
DEADCODE=$(TOOLS_BIN)/deadcode-golangci
GOFUMPT=$(TOOLS_BIN)/gofumpt
GOIMPORTS=$(TOOLS_BIN)/goimports
GOLANGCI_LINT=$(TOOLS_BIN)/golangci-lint
GOTESTSUM=$(TOOLS_BIN)/gotestsum
LICENSE_EYE=$(TOOLS_BIN)/license-eye
TCTEST=$(TOOLS_BIN)/tctest
TERRAFMT=$(TOOLS_BIN)/terrafmt
TFLINT=$(TOOLS_BIN)/tflint
TFPROVIDERDOCS=$(TOOLS_BIN)/tfproviderdocs
PATH := $(CURDIR)/$(TOOLS_BIN):$(PATH)

# non-Go tools also live in .tools/bin at pinned versions, but the pins are here (dependabot
# cannot bump them): shellcheck, lychee, typos and zizmor are static binaries downloaded from their github
# releases, terraform is downloaded from releases.hashicorp.com, yamllint
# is pip installed into a repo-local venv and markdownlint-cli2 is npm installed into a repo-local
# prefix. all rebuild when this makefile changes.
LYCHEE_VERSION=v0.24.2
MARKDOWNLINT_CLI2_VERSION=0.23.2
SHELLCHECK_VERSION=v0.11.0
TERRAFORM_VERSION=1.17.3
TYPOS_VERSION=v1.50.1
YAMLLINT_VERSION=1.38.0
ZIZMOR_VERSION=v1.30.1
LYCHEE=$(TOOLS_BIN)/lychee
MARKDOWNLINT=$(TOOLS_BIN)/markdownlint-cli2
SHELLCHECK=$(TOOLS_BIN)/shellcheck
# only the test config check uses this terraform. It is named for its version so that nothing else picks it up from .tools/bin, which is first
# on the path: acceptance tests and the examples check keep using the terraform that is installed
TERRAFORM=$(TOOLS_BIN)/terraform_$(TERRAFORM_VERSION)
TYPOS=$(TOOLS_BIN)/typos
YAMLLINT=$(TOOLS_BIN)/yamllint
ZIZMOR=$(TOOLS_BIN)/zizmor

# golangci-lint with the azproviderlint/tfproviderlint module plugins compiled in
# (.tools/.custom-gcl.yml); the lint targets use this binary, the plain one bootstraps
# `golangci-lint custom` and runs the formatters
GOLANGCI_LINT_MODULES=$(TOOLS_BIN)/golangci-with-modules

.EXPORT_ALL_VARIABLES:

# one rule builds any Go tool: the import path comes from the tool directives in .tools/go.mod
# (via go list tool), so the makefile never repeats it - add a tool there and a variable above
$(TOOLS_BIN)/%: .tools/go.mod .tools/go.sum
	@echo "==> Building $* (version pinned in .tools/go.mod)..."
	@cd .tools && go build -o bin/$* $$(go list tool | grep "/$*$$")

# explicit rules take precedence over the pattern rule above; golangci-lint custom must run from
# the directory holding .custom-gcl.yml, hence the cd
$(GOLANGCI_LINT_MODULES): .tools/.custom-gcl.yml $(GOLANGCI_LINT)
	@echo "==> Building golangci-lint with plugins (versions pinned in .tools/.custom-gcl.yml)..."
	@cd .tools && bin/golangci-lint custom

HOST_OS=$(shell uname | tr A-Z a-z)
HOST_ARCH=$(shell uname -m | sed 's/arm64/aarch64/')

$(TOOLS_BIN):
	@mkdir -p $@

$(SHELLCHECK): GNUmakefile | $(TOOLS_BIN)
	@echo "==> Downloading shellcheck $(SHELLCHECK_VERSION)..."
	@curl -sSfL https://github.com/koalaman/shellcheck/releases/download/$(SHELLCHECK_VERSION)/shellcheck-$(SHELLCHECK_VERSION).$(HOST_OS).$(HOST_ARCH).tar.xz | tar -xJO shellcheck-$(SHELLCHECK_VERSION)/shellcheck > $@ && chmod +x $@

$(TERRAFORM): GNUmakefile | $(TOOLS_BIN)
	@echo "==> Downloading terraform $(TERRAFORM_VERSION)..."
	@case "$(HOST_ARCH)" in aarch64) arch=arm64;; *) arch=amd64;; esac; curl -sSfL https://releases.hashicorp.com/terraform/$(TERRAFORM_VERSION)/terraform_$(TERRAFORM_VERSION)_$(HOST_OS)_$$arch.zip -o $@.zip && unzip -p $@.zip terraform > $@ && chmod +x $@ && rm $@.zip

$(LYCHEE): GNUmakefile | $(TOOLS_BIN)
	@echo "==> Downloading lychee $(LYCHEE_VERSION)..."
	@case "$(HOST_OS)" in darwin) target=apple-darwin;; *) target=unknown-linux-gnu;; esac; \
		curl -sSfL https://github.com/lycheeverse/lychee/releases/download/lychee-$(LYCHEE_VERSION)/lychee-$(HOST_ARCH)-$$target.tar.gz | tar -xzO --strip-components=1 lychee-$(HOST_ARCH)-$$target/lychee > $@ && chmod +x $@

$(TYPOS): GNUmakefile | $(TOOLS_BIN)
	@echo "==> Downloading typos $(TYPOS_VERSION)..."
	@case "$(HOST_OS)" in darwin) target=apple-darwin;; *) target=unknown-linux-musl;; esac; \
		curl -sSfL https://github.com/crate-ci/typos/releases/download/$(TYPOS_VERSION)/typos-$(TYPOS_VERSION)-$(HOST_ARCH)-$$target.tar.gz | tar -xzO ./typos > $@ && chmod +x $@

$(YAMLLINT): GNUmakefile | $(TOOLS_BIN)
	@command -v python3 >/dev/null || (echo "python3 is required to install yamllint (macOS: xcode CLT; Debian/Ubuntu: apt install python3-venv)" && exit 1)
	@echo "==> Installing yamllint $(YAMLLINT_VERSION) into .tools/venv..."
	@python3 -m venv .tools/venv && .tools/venv/bin/pip install -q yamllint==$(YAMLLINT_VERSION) && ln -sf ../venv/bin/yamllint $@

$(ZIZMOR): GNUmakefile | $(TOOLS_BIN)
	@echo "==> Downloading zizmor $(ZIZMOR_VERSION)..."
	@case "$(HOST_OS)" in darwin) target=apple-darwin;; *) target=unknown-linux-gnu;; esac; \
		curl -sSfL https://github.com/zizmorcore/zizmor/releases/download/$(ZIZMOR_VERSION)/zizmor-$(HOST_ARCH)-$$target.tar.gz | tar -xzO zizmor > $@ && chmod +x $@

$(MARKDOWNLINT): GNUmakefile | $(TOOLS_BIN)
	@command -v npm >/dev/null || (echo "npm is required to install markdownlint-cli2 (macOS: brew install node; Debian/Ubuntu: apt install npm)" && exit 1)
	@echo "==> Installing markdownlint-cli2 $(MARKDOWNLINT_CLI2_VERSION) into .tools/npm..."
	@npm install --silent --no-audit --no-fund --prefix .tools/npm markdownlint-cli2@$(MARKDOWNLINT_CLI2_VERSION) && ln -sf ../npm/node_modules/.bin/markdownlint-cli2 $@

default: build

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make \033[36m<target>\033[0m\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-18s\033[0m%s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Deprecated (remove at the end of 2026)
fmtcheck: ## renamed to quick-checks
	@echo "NOTE: 'make fmtcheck' has been renamed to 'make quick-checks' to reflect what it actually runs and will be removed in the future."
	@$(MAKE) quick-checks

tflint: ## renamed to tfproviderlint
	@echo "NOTE: 'make tflint' has been renamed to 'make tfproviderlint' to reflect what it actually runs and will be removed in the future."
	@$(MAKE) tfproviderlint

golangci-fix: ## renamed to lint-fix
	@echo "NOTE: 'make golangci-fix' has been renamed to 'make lint-fix' and will be removed in the future."
	@$(MAKE) lint-fix

##@ Build & Generate
tools: $(ACTIONLINT) $(CHANGELOGGY) $(DEADCODE) $(GOFUMPT) $(GOIMPORTS) $(GOLANGCI_LINT) $(GOLANGCI_LINT_MODULES) $(GOTESTSUM) $(LICENSE_EYE) $(TCTEST) $(TERRAFMT) $(TFLINT) $(TFPROVIDERDOCS) $(LYCHEE) $(MARKDOWNLINT) $(SHELLCHECK) $(TERRAFORM) $(TYPOS) $(YAMLLINT) $(ZIZMOR) ## Install all pinned dev tools into .tools/bin (targets install what they need on demand)

build: quick-checks generate ## Run the quick checks, generate code, and compile the provider
	go install -ldflags="-w"

# Generated files are deleted first, so one that has lost its go:generate line shows up as a deleted file in gencheck.
generate: $(GOFUMPT) $(GOIMPORTS) $(TERRAFMT) ## Regenerate auto-generated code
	find ./internal/services -name '*resource_identity_gen_test.go' -delete
	find ./internal/services ./internal/preflight ./internal/clients -name 'provider_gen.go' -delete
	grep -rl --include='*.go' "NOTE: this file is generated via 'go:generate'" ./internal/services | xargs rm
	go generate ./internal/clients/
	go generate ./internal/services/...
	go generate ./internal/provider/

gencheck: generate ## Check that generated code matches what is committed
	@echo "==> Comparing generated code to committed code..."
	@git diff --compact-summary --exit-code -- ./ || \
		(echo; echo "Unexpected difference in generated code. Run 'make generate' to update the generated code and commit."; echo "If you added or modified a resource, ensure 'go generate' directives are up to date."; exit 1)

# Its own step, not a golangci linter: make generate brings back the unused parts of generated resource IDs, so they are put back before comparing.
# TODO: once make generate no longer creates the resource ID parse and validate files, fold this into golangci-lint as the deadcode linter.
deadcode: $(DEADCODE) $(GOIMPORTS) ## Remove code nothing uses, and fail if any was found
	@sh "$(CURDIR)/scripts/checks/deadcode.sh"

##@ Formatting & Quick Checks
# All top-level locations containing Go source, excluding vendor.
GOPATHS=main.go helpers internal version

# The fixers here (plus goimports below) should match the checks in scripts/checks/fmt-check.sh
fmt: $(GOFUMPT) $(GOLANGCI_LINT) ## Fix Go formatting (gofmt, gofumpt, whitespace)
	@echo "==> Fixing source code with gofmt..."
	@gofmt -s -w $(GOPATHS)
	@echo "==> Fixing source code with gofumpt..."
	@$(GOFUMPT) -w $(GOPATHS)
	@echo "==> Fixing source code with whitespace linter..."
	@$(GOLANGCI_LINT) run ./... --no-config --enable-only=whitespace --fix

# goimports runs via `golangci-lint fmt` as the standalone binary is single-threaded and far slower
goimports: $(GOLANGCI_LINT) ## Fix Go import ordering/grouping (slower than fmt, so kept separate)
	@echo "==> Fixing imports with goimports and gci..."
	@$(GOLANGCI_LINT) fmt -E goimports,gci

quick-checks: $(GOLANGCI_LINT) $(TERRAFMT) ## Run the quick CI checks (formatting)
	@echo "==> Running the set of quick CI checks (formatting)..."
	@sh "$(CURDIR)/scripts/checks/fmt-check.sh"
	@sh "$(CURDIR)/scripts/checks/terrafmt-acctests.sh"

terrafmt: $(TERRAFMT) ## Fix terraform blocks in acceptance tests and website docs
	@echo "==> Fixing acceptance test terraform blocks code with terrafmt..."
	@$(TERRAFMT) fmt -f -p "*_test.go" ./internal
	@echo "==> Fixing website terraform blocks code with terrafmt..."
	@$(TERRAFMT) fmt -p "*.html.markdown" .

##@ Linting & Dependencies
# golangci-lint module plugins (azproviderlint, tfproviderlint) only exist in a custom-built
# binary, so the lint targets use .tools/bin/golangci-with-modules, rebuilt automatically
# whenever .tools/.custom-gcl.yml or the golangci-lint pin in .tools/go.mod changes
golangci-with-modules: $(GOLANGCI_LINT_MODULES) ## Build golangci-lint with plugins into .tools/bin (automatic when the pins change)

lint: $(GOLANGCI_LINT_MODULES) ## Check source code with the golangci linters
	@echo "==> Checking source code with golangci-lint..."
	@$(GOLANGCI_LINT_MODULES) run -v ./...

lint-fix: $(GOLANGCI_LINT_MODULES) ## Fix source code with all golangci linters
	@echo "==> Fixing source code with all golangci linters..."
	@$(GOLANGCI_LINT_MODULES) run ./... --fix

lint-diff: $(GOLANGCI_LINT_MODULES) ## Lint only packages changed vs main
	@pkgs=$$(git diff --name-only origin/main...HEAD \
	  | grep '\.go$$' | xargs -I{} dirname {} | sort -u \
	  | xargs printf './%s\n'); \
	[ -z "$$pkgs" ] && echo "No changed packages." && exit 0; \
	$(GOLANGCI_LINT_MODULES) run $$pkgs

lint-fix-diff: $(GOLANGCI_LINT_MODULES) ## Fix only packages changed vs main
	@pkgs=$$(git diff --name-only origin/main...HEAD \
	  | grep '\.go$$' | xargs -I{} dirname {} | sort -u \
	  | xargs printf './%s\n'); \
	[ -z "$$pkgs" ] && echo "No changed packages." && exit 0; \
	$(GOLANGCI_LINT_MODULES) run --fix $$pkgs

# tfproviderlint and azproviderlint run as part of lint; these targets run just their checks
tfproviderlint: $(GOLANGCI_LINT_MODULES) ## Check terraform schema definitions with only the tfproviderlint checks
	@echo "==> Checking terraform schemas with tfproviderlint (via golangci-lint)..."
	@$(GOLANGCI_LINT_MODULES) run -v --enable-only tfproviderlint ./...

azproviderlint: $(GOLANGCI_LINT_MODULES) ## Check source code with only the azproviderlint checks
	@echo "==> Checking source code with azproviderlint (via golangci-lint)..."
	@$(GOLANGCI_LINT_MODULES) run -v --enable-only azproviderlint ./...

yamllint: $(YAMLLINT) ## Check YAML files with yamllint (config in .yamllint.yml)
	@echo "==> Checking YAML files with yamllint..."
	@$(YAMLLINT) -s .

actionlint: $(ACTIONLINT) $(SHELLCHECK) ## Check GitHub workflows with actionlint (incl. shellcheck on run blocks)
	@echo "==> Checking workflows with actionlint..."
	@$(ACTIONLINT) -shellcheck=$(SHELLCHECK)

zizmor: $(ZIZMOR) ## Audit GitHub workflows for security issues with zizmor
	@echo "==> Auditing workflows with zizmor..."
	@$(ZIZMOR) .

copyright: $(LICENSE_EYE) ## Check copyright headers with license-eye (config in .licenserc.yaml)
	@echo "==> Checking copyright headers with license-eye..."
	@$(LICENSE_EYE) header check

copyright-fix: $(LICENSE_EYE) ## Add missing copyright headers with license-eye
	@echo "==> Adding missing copyright headers with license-eye..."
	@$(LICENSE_EYE) header fix

shellcheck: $(SHELLCHECK) ## Check shell scripts with shellcheck
	@echo "==> Checking shell scripts with shellcheck..."
	@$(SHELLCHECK) scripts/*.sh scripts/checks/*.sh scripts/automation/*.sh || \
		(echo; echo "ShellCheck found issues in shell scripts."; echo "Review the errors above and fix them. See https://www.shellcheck.net/ for detailed explanations of each rule."; exit 1)

typos: $(TYPOS) ## Check spelling in code, docs and examples with typos (config in .typos.toml)
	@echo "==> Checking spelling with typos..."
	@$(TYPOS) || \
		(echo; echo "Spelling errors found. Fix them with 'make typos-fix', or add false positives (Azure names, enum values) to .typos.toml."; exit 1)

typos-fix: $(TYPOS) ## Fix spelling errors found by typos
	@$(TYPOS) --write-changes

depscheck: ## Check that go.mod/go.sum and vendor/ are in sync
	@echo "==> Checking dependencies.."
	@./scripts/checks/track2-check.sh
	@echo "==> Checking source code with go mod tidy..."
	@go mod tidy
	@git diff --exit-code -- go.mod go.sum || \
		(echo; echo "Unexpected difference in go.mod/go.sum files. Run 'go mod tidy' command or revert any go.mod/go.sum changes and commit."; echo "Do not modify files in the vendor/ directory directly."; exit 1)
	@echo "==> Checking source code with go mod vendor..."
	@go mod vendor
	@git diff --compact-summary --exit-code -- vendor || \
		(echo; echo "Unexpected difference in vendor/ directory. Run 'go mod vendor' command or revert any go.mod/go.sum/vendor changes and commit."; echo "Do not modify files in the vendor/ directory directly."; exit 1)
	@echo "==> Checking .tools/go.mod with go mod tidy..."
	@cd .tools && go mod tidy
	@git diff --exit-code -- .tools/go.mod .tools/go.sum || \
		(echo; echo "Unexpected difference in .tools/go.mod/go.sum. Run 'cd .tools && go mod tidy' and commit."; exit 1)
	@echo "==> Checking .tools/.custom-gcl.yml golangci-lint version matches .tools/go.mod..."
	@modv=$$(cd .tools && go list -m -f '{{.Version}}' github.com/golangci/golangci-lint/v2); \
		gclv=$$(sed -n 's/^version: *//p' .tools/.custom-gcl.yml); \
		[ "$$modv" = "$$gclv" ] || \
		(echo; echo "golangci-lint version mismatch: .tools/go.mod has $$modv but .tools/.custom-gcl.yml has $$gclv - update .custom-gcl.yml to match."; exit 1)

##@ Testing
test: ## Run the unit tests
	@./scripts/checks/gradually-deprecated.sh
	@pkgs="$(UNIT_TEST)" && TEST="$$pkgs" ./scripts/checks/test.sh

testacc: ## Run acceptance tests for a package (TEST=./internal/services/<service>)
	TF_ACC=1 go test $(TEST) -v $(TESTARGS) -timeout $(TESTTIMEOUT) -ldflags="-s -w -X=github.com/hashicorp/terraform-provider-azurerm/version.ProviderVersion=acc"

acctests: ## Run acceptance tests for a service (SERVICE=<service>)
	TF_ACC=1 go test -v ./internal/services/$(SERVICE)/... $(TESTARGS) -timeout $(TESTTIMEOUT) -ldflags="-s -w -X=github.com/hashicorp/terraform-provider-azurerm/version.ProviderVersion=acc"

debugacc: ## Run acceptance tests under the delve debugger (TEST=./internal/services/<service>)
	TF_ACC=1 dlv test $(TEST) --headless --listen=:2345 --api-version=2 -- -test.v $(TESTARGS)

##@ Generated Code
prepare: ## Remove all generated files ahead of a full regeneration
	@echo "==> Preparing the repository (removing all '*_gen.go' files)..."
	@find . -iname \*_gen.go -type f -delete
	@echo "==> Preparing the repository (removing all '*_gen_test.go' files)..."
	@find . -iname \*_gen_test.go -type f -delete

##@ Website & Documentation
# markdown checked by markdownlint: website docs, README, contributing docs, and the
# .github markdown (PR/issue templates etc). The resource/data-source docs are exempt
# (leading \# ignore glob, \# escapes the hash from make) as they will soon be generated.
MARKDOWN_INPUTS='website/docs/**/*.markdown' README.md 'contributing/**/*.md' '.github/**/*.md' '\#website/docs/r' '\#website/docs/d'

markdownlint: $(MARKDOWNLINT) ## Check repo markdown with markdownlint (config in .markdownlint.yml)
	@echo "==> Checking markdown with markdownlint..."
	@$(MARKDOWNLINT) $(MARKDOWN_INPUTS)

# Remap website link conventions to checkable targets: rendered .html links -> the
# .html.markdown source files, and old terraform.io root-relative paths -> live URLs.
# \# escapes the hash from make; remaps do not chain, so each maps to its final form.
LYCHEE_REMAPS=--root-dir $(CURDIR) \
	--remap 'file://$(CURDIR)/docs/providers/azurerm/(.*)\.html(\#.*)?$$ file://$(CURDIR)/website/docs/$$1.html.markdown$$2' \
	--remap 'file://$(CURDIR)/docs/(.*)$$ https://www.terraform.io/docs/$$1' \
	--remap 'file://$(CURDIR)/providers/(.*)$$ https://registry.terraform.io/providers/$$1' \
	--remap 'file://(.*)\.html(\#.*)?$$ file://$$1.html.markdown$$2'

# markdown checked by lychee: website docs, README, contributing docs, and the
# .github markdown (PR/issue templates etc)
LYCHEE_INPUTS='$(CURDIR)/website/docs/**/*.markdown' '$(CURDIR)/README.md' '$(CURDIR)/contributing/**/*.md' '$(CURDIR)/.github/**/*.md'

# lychee runs from .github/ so its cwd-hardwired files (lychee.toml config,
# .lycheecache cache) live there instead of the repo root; inputs are absolute paths
linkcheck: linkcheck-local linkcheck-external ## Check all doc links, internal and external

linkcheck-local: $(LYCHEE) ## Check internal doc links and anchors with lychee (offline, run on PRs)
	@echo "==> Checking internal website doc links with lychee..."
	@cd .github && $(CURDIR)/$(LYCHEE) --offline --include-fragments --no-progress $(LYCHEE_REMAPS) $(LYCHEE_INPUTS)

linkcheck-external: $(LYCHEE) ## Check external doc links with lychee (network access, cached)
	@echo "==> Checking external website doc links with lychee..."
	@cd .github && $(CURDIR)/$(LYCHEE) --no-progress --scheme https --scheme http $(LYCHEE_REMAPS) $(LYCHEE_INPUTS)

website-lint: $(TFPROVIDERDOCS) $(TERRAFMT) ## Check website documentation for issues
	@echo "==> Checking documentation for .html.markdown extension present"
	@if ! find website/docs -type f -not -name "*.html.markdown" -print -exec false {} +; then \
		echo "ERROR: file extension should be .html.markdown"; \
		echo "All documentation files must use the .html.markdown extension."; \
		exit 1; \
	fi
	@echo "==> Checking for locale-specific Microsoft Learn links..."
	@! grep -rnE '(learn|docs)\.microsoft\.com/[a-z]{2}-[a-z]{2}/' website/ || \
		(echo; echo "Remove the locale segment (e.g. /en-us/) from Microsoft Learn links so readers are served their own language."; exit 1)
	@echo "==> Checking documentation for errors..."
	@$(TFPROVIDERDOCS) check -provider-name=azurerm -require-resource-subcategory \
		-allowed-resource-subcategories-file website/allowed-subcategories || \
		(echo; echo "Documentation validation failed. Check that your docs follow the provider documentation format."; echo "See: contributing/topics/guide-new-resource.md for documentation requirements."; exit 1)
	@sh -c "'$(CURDIR)/scripts/checks/terrafmt-website.sh'"

document-validate: ## Check website documentation against resource schemas
	@./scripts/checks/document-validate.sh

document-fix: ## Fix website documentation issues against resource schemas
	@./scripts/checks/document-fix.sh

document-lint: ## Check website documentation with document-lint
	@echo "==> Checking documentation with document-lint..."
	@go run $(CURDIR)/internal/tools/document-lint/main.go check

scaffold-website: ## Scaffold website documentation for a new resource or data source
	@./scripts/website-scaffold.sh

##@ Changelog

changelog: $(CHANGELOGGY) ## Add a changelog entry (TYPE=<type> BODY='<body>' [PR=<number>])
	@test -n "$(TYPE)" || (echo "Error: TYPE is required (e.g. TYPE=new-resource)"; exit 1)
	@test -n '$(value BODY)' || (echo "Error: BODY is required (e.g. BODY='**New Resource**: \`azurerm_example\`')"; exit 1)
	@CHANGELOG_TYPE='$(TYPE)' CHANGELOG_PR='$(or $(PR),0)' CHANGELOG_BODY='$(value BODY)' \
		sh -c '$(CHANGELOGGY) add --pr "$$CHANGELOG_PR" --type "$$CHANGELOG_TYPE" "$$CHANGELOG_BODY"'

changelog-types: $(CHANGELOGGY) ## Lists accepted changelog entry types
	@$(CHANGELOGGY) types

release-changelog: $(CHANGELOGGY) ## Prepare a release: generate the changelog, export the provider schema and set version/VERSION
	@./scripts/release-update-changelog-and-export-schema.sh

##@ Other
teamcity-test: ## Test the TeamCity configuration
	@$(MAKE) -C .teamcity tools
	@$(MAKE) -C .teamcity test

validate-examples: build ## Check that the terraform examples are valid
	@echo "==> Validating examples..."
	@./scripts/checks/examples-validate.sh

# The Terraform of every acceptance test step is written to this folder without running a test, so it can be checked with no Azure login.
# The values below stand in for the ones a real run is given, and every other ARM_ setting in the shell is dropped first, so a real secret is
# never written into a config. TF_ACC is emptied so a test that goes around the test helpers is skipped, not run
TESTCFG_DIR=.tools/testcfg
TESTCFG_PKGS?=./internal/...
TESTCFG_ENV=TF_ACC= ACCTEST_WRITE_CONFIGS_TO="$(CURDIR)/$(TESTCFG_DIR)" ARM_SUBSCRIPTION_ID=00000000-0000-0000-0000-000000000000 ARM_SUBSCRIPTION_ID_ALT=00000000-0000-0000-0000-000000000001 ARM_TENANT_ID=00000000-0000-0000-0000-000000000002 ARM_CLIENT_ID=00000000-0000-0000-0000-000000000003 ARM_CLIENT_ID_ALT=00000000-0000-0000-0000-000000000004 ARM_CLIENT_SECRET=not-a-real-secret ARM_CLIENT_SECRET_ALT=not-a-real-secret ARM_TEST_LOCATION=westeurope ARM_TEST_LOCATION_ALT=northeurope ARM_TEST_LOCATION_ALT2=westus2

testcfg: ## Write out the Terraform of every acceptance test step (TESTCFG_PKGS=./internal/services/<service>/... for one service)
	@echo "==> Writing out acceptance test configs to $(TESTCFG_DIR)..."
	@rm -rf "$(TESTCFG_DIR)" && mkdir -p "$(TESTCFG_DIR)"
	@env $$(env | sed -n 's/^\(ARM_[A-Za-z0-9_]*\)=.*/-u \1/p') $(TESTCFG_ENV) go test -vet=off -count=1 -ldflags="-s -w" -run '^TestAcc' $(TESTCFG_PKGS) > "$(TESTCFG_DIR)/testcfg.log" 2>&1 || (grep -v -E '^(ok|\?) ' "$(TESTCFG_DIR)/testcfg.log"; echo; echo "Some tests could not write out their config, see above."; exit 1)

testcfg-validate: build $(TERRAFORM) testcfg ## Check the acceptance test configs are valid for this build with terraform validate
	@./scripts/checks/testcfg-validate.sh "$(TESTCFG_DIR)" "$(CURDIR)/$(TERRAFORM)"

# tflint is run from inside the folder: pointed at it from outside, it skips anything under a folder whose name starts with a dot, such as
# .tools, and reports nothing
testcfg-lint: $(TFLINT) testcfg ## Check the acceptance test configs with tflint (rules in .tflint.hcl)
	@echo "==> Checking acceptance test configs with tflint..."
	@cd "$(TESTCFG_DIR)" && "$(CURDIR)/$(TFLINT)" --recursive --config="$(CURDIR)/.tflint.hcl" || (echo; echo "tflint found problems in acceptance test configs. Each path names the package, the test and the step the config belongs to."; exit 1)

schemagen: ## Generate a schema snapshot (RESOURCE_TYPE=<resource>)
	@go run ./internal/tools/generator-schema-snapshot $(RESOURCE_TYPE)

resource-counts: ## Print the number of resources and data sources in the provider
	@go test -v ./internal/provider -run=TestProvider_counts

pr-check: generate build test lint website-lint ## Run the same set of checks CI runs against a PR

.PHONY: default help tools build fmt goimports quick-checks fmtcheck terrafmt generate lint lint-diff lint-diff-fix actionlint yamllint markdownlint linkcheck linkcheck-local linkcheck-external shellcheck zizmor copyright copyright-fix typos typos-fix depscheck gencheck tfproviderlint tflint azproviderlint lint-fix golangci-fix test testacc acctests debugacc prepare website-lint document-validate document-fix document-lint scaffold-website teamcity-test validate-examples testcfg testcfg-validate testcfg-lint schemagen resource-counts pr-check
