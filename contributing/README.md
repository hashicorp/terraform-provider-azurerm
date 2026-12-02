# AzureRM Provider Contributor Guides

**First,** thank you for your interest in contributing to the Azure Provider! And if you're unsure or anything, please do reach out for help. You can open a draft pull request (PR) or an issue with what you know or join the [Slack Workspace for Contributors](https://terraform-azure.slack.com) ([Request Invite](https://join.slack.com/t/terraform-azure/shared_invite/zt-37y31pz9c-chP0FWRtmsagfpF8r4m37g)) and we'll do our best to guide you in the right direction.

> **Note:** this documentation is a work-in-progress - if you see something that's not quite right or missing, we'd really appreciate a PR!

This contribution guide assumes you have at least a basic understanding of both Go and Terraform itself (for example you know what a Data Source and a Resource are) - more information on those can be found [in the Terraform documentation](https://www.terraform.io/docs/language/index.html).

## Topics

### Getting Started

* [Overview of the Provider](topics/high-level-overview.md) - Repository layout, service package structure (per-entity subpackages vs. flat layout), Typed vs. Untyped resources, and Azure SDKs.
* [Building the Provider](topics/building-the-provider.md) - Prerequisites, building locally, running unit tests, and running formatting, linting, schema, and documentation checks.
* [Debugging the Provider](topics/debugging-the-provider.md) - Debugging via Terraform logs, HTTP proxies, and attaching Delve to a running provider.
* [Running the Tests](topics/running-the-tests.md) - Commands and `ARM_*` environment variables for running acceptance tests.
* [Opening a Pull Request](topics/guide-opening-a-pr.md) - PR splitting rules, titles, checklists, and review expectations.
* [AI Usage](topics/ai-usage.md) - Transparency, accountability, and quality policy for AI-assisted contributions.

### Creating New Resources & Data Sources

* [Adding a new Service Package](topics/guide-new-service-package.md) - Creating a brand-new `internal/services/<service>` package and registering its client.
* [Adding a new Resource](topics/guide-new-resource.md) - Building a new Typed SDK resource. Pair with [Adding Resource Identity](topics/guide-resource-identity.md), [Adding a new List Resource](topics/guide-list-resource.md), and [Provider Documentation Standards](topics/reference-documentation-standards.md).
* [Adding a new List Resource](topics/guide-list-resource.md) - Implementing the companion List Resource (`ListResources()`), shared `flatten`, and list docs required for new resources when a List API exists.
* [Adding a new Data Source](topics/guide-new-data-source.md) - Building a new Typed SDK data source. Pair with [Provider Documentation Standards](topics/reference-documentation-standards.md).
* [When to create a new Resource vs Inline Block](topics/guide-new-resource-vs-inline.md) - Deciding whether an API concept should be a separate Terraform resource or a nested block.

### Extending Existing Resources

* [Adding a new Feature](topics/guide-new-feature.md) - Adding a toggle to the provider's `features {}` block (not for adding general resource properties).
* [Adding fields to an existing Resource](topics/guide-new-fields-to-resource.md) - Adding attributes/blocks to existing Typed or Untyped resources without breaking existing configs or reordering unrelated fields.
* [Adding fields to an existing Data Source](topics/guide-new-fields-to-data-source.md) - Adding exported attributes or lookup arguments to an existing data source.
* [Adding Resource Identity](topics/guide-resource-identity.md) - Implementing `sdk.ResourceWithIdentity`, `SetResourceIdentityData`, and generated identity tests.
* [Adding Write-Only Attributes](topics/guide-new-write-only-attribute.md) - Adding Terraform 1.11+ write-only (`*_wo`) attributes paired with `*_wo_version` update triggers.

### Maintenance & Updates

* [Updating API Versions](topics/guide-api-version.md) - Upgrading ARM API versions, stable-only policy, and preview API linter exceptions.
* [Adding State Migrations](topics/guide-state-migrations.md) - Writing `migration/` state upgraders and regression tests when persisted state format or Resource IDs change.
* [Breaking Changes and Deprecations](topics/guide-breaking-changes.md) - Identifying breaking changes, deprecating fields/resources, and gating changes behind `features.SixPointOh()`.

### Reference

* [Acceptance Testing](topics/reference-acceptance-testing.md) - Writing `TestAcc*` suites, fixtures, `preCheck` helpers, and `ImportStep` verification.
* [Best Practices](topics/best-practices.md) - Core provider patterns: separate Create/Update, PUT-over-PATCH updates, Typed vs. Untyped, `Optional + Computed`, `CustomizeDiff` with `GetRawConfig()`, copyright headers, and pointer helpers.
* [Glossary](topics/reference-glossary.md) - Provider terminology and concepts.
* [Naming](topics/reference-naming.md) - Resource, block, boolean, unit-suffix, and Resource ID naming conventions.
* [Resource IDs](topics/guide-resource-ids.md) - Using `go-azure-sdk` and `commonids` constructors/parsers/validators and normalizing IDs on read.
* [Schema Design](topics/schema-design-considerations.md) - Flattening, enum design, block validation constraints, and default handling.
* [Provider Documentation Standards](topics/reference-documentation-standards.md) - Front matter, examples, code fences, argument/attribute descriptions and ordering, and callout notes for `website/docs/r` and `website/docs/d`.
* [Working with Errors](topics/reference-errors.md) - Error variable naming, context wrapping, `internal-error` prefixes, and `errors.New` vs. `fmt.Errorf` conventions.

### Maintainers

* [Merging PRs](topics/maintainer-merging.md) - Maintainer merge checklist and changelog entry conventions.

### FAQ

* [Frequently Asked Questions](topics/frequently-asked-questions.md) - Answers to common contributor questions.
