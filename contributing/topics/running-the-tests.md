# Running the Tests

> **Note:** Acceptance tests create real resources in Azure which often cost money to run.

Acceptance Tests for each Data Source/Resource are located within a Service Package, as such the Acceptance Tests for a given Service Package can be run via:

```sh
make acctests SERVICE='<service>' TESTTIMEOUT='60m'
```

However as many Service Packages contain multiple resources, you can opt to only run a subset by specifying the test prefix/filter to run as shown below:

```sh
make acctests SERVICE='<service>' TESTARGS='-run=<nameOfTheTest>' TESTTIMEOUT='60m'
```

Since each resource lives in its own package under `internal/services/<service>/resources/<resource>`, you can also target a single resource package directly to avoid compiling and linking every other resource in the service:

```sh
make testacc TEST=./internal/services/<service>/resources/<resource> TESTARGS='-run=<nameOfTheTest>' TESTTIMEOUT='60m'
```

* `<service>` is the name of the folder which contains the file with the test(s) you want to run. The available folders are found in `internal/services/`. So examples are `mssql`, `compute` or `storage`
* `<nameOfTheTest>` should be self-explanatory as it is the name of the test you want to run. An example could be `TestAccMsSqlServerExtendedAuditingPolicy_basic`. Since `-run` can be used with regular expressions you can use it to specify multiple tests like in `TestAccMsSqlServerExtendedAuditingPolicy_` to run all tests that match that expression

The following Environment Variables must be set in your shell prior to running acceptance tests:

* `ARM_CLIENT_ID`
* `ARM_CLIENT_SECRET`
* `ARM_SUBSCRIPTION_ID`
* `ARM_TENANT_ID`
* `ARM_TEST_LOCATION`
* `ARM_TEST_LOCATION_ALT`
* `ARM_TEST_LOCATION_ALT2`

`ARM_ENVIRONMENT` and `ARM_METADATA_HOST` are optional and only needed for clouds other than public.

## Checking Test Configs Without Azure

The Terraform in each acceptance test step can be checked with no Azure login and at no cost:

```sh
make testcfg-validate TESTCFG_PKGS=./internal/services/<service>/...
make testcfg-lint TESTCFG_PKGS=./internal/services/<service>/...
```

* `testcfg-validate` runs `terraform validate` against your build of the provider. It finds a property the schema does not have, a required one left out and a bad reference. It uses its own copy of Terraform, which `make` downloads at a pinned version, not the one you have installed.
* `testcfg-lint` runs `tflint` with the rules in `.tflint.hcl`.

Both write each step's config to `.tools/testcfg/<package>/<test>/step-<n>/main.tf`, which is where a finding points; `<package>` is the test's folder below `internal/services`. Leave `TESTCFG_PKGS` out to check every test, as CI does.

A test that builds its own test case must call `acceptance.Test` or `acceptance.ParallelTest`, not the test library's, or it is not covered.

Two kinds of step are linted but not validated: one with `ExpectError`, as its config may be invalid on purpose, and one in a test that adds its own provider, such as `echo`.
