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

## How the tests run the provider

By default the provider runs inside the test, so its logs appear in the test's output and a debugger attached to the test can stop in it. The cost is that every test package is built with the whole provider.

CI and TeamCity build the tests with `-tags=externalprovider`. The provider is then built once as its own program, which Terraform starts, and each test package is built with only the services it uses. To run the tests that way locally, add the tag to `TESTARGS`:

```sh
make acctests SERVICE='<service>' TESTARGS='-tags=externalprovider -run=<nameOfTheTest>' TESTTIMEOUT='60m'
```

Run that way, the provider's logs go through Terraform: set `TF_LOG_PROVIDER` and `TF_ACC_LOG_PATH` to get them. Tests recorded with VCR need the default.

## Environment Variables

The following Environment Variables must be set in your shell prior to running acceptance tests:

* `ARM_CLIENT_ID`
* `ARM_CLIENT_SECRET`
* `ARM_SUBSCRIPTION_ID`
* `ARM_TENANT_ID`
* `ARM_TEST_LOCATION`
* `ARM_TEST_LOCATION_ALT`
* `ARM_TEST_LOCATION_ALT2`

`ARM_ENVIRONMENT` and `ARM_METADATA_HOST` are optional and only needed for clouds other than public.
