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

### Local-only Azure CLI authentication

> **DO NOT COMMIT:** This local test-harness patch lets CloudHealth tests reuse `az login` without creating service-principal secrets. It is not an upstream-supported acceptance-test configuration.

Set `ARM_USE_CLI=true` to opt in. `ARM_SUBSCRIPTION_ID`, `ARM_TENANT_ID` and all three `ARM_TEST_LOCATION` variables remain required. Leave `ARM_USE_CLI` unset or false to retain the existing service-principal requirements.

With those target variables exported, run:

```sh
az login --tenant "$ARM_TENANT_ID"
az account set --subscription "$ARM_SUBSCRIPTION_ID"
unset ARM_CLIENT_ID ARM_CLIENT_SECRET
export ARM_USE_CLI=true

make acctests SERVICE=cloudhealth TESTARGS='-count=1 -parallel=4' TESTTIMEOUT=180m
```

The SDK existence and destroy checks use the same CLI-capable credentials as the test helper, including the explicit tenant and subscription hint. Other services may contain tests that require service-principal-specific credentials.
