# AzureRM Provider Contributor Guides

**First,** thank you for your interest in contributing to the Azure Provider! And if you're unsure or anything, please do reach out for help. You can open a draft pull request (PR) or an issue with what you know or join the [Slack Workspace for Contributors](https://terraform-azure.slack.com) ([Request Invite](https://join.slack.com/t/terraform-azure/shared_invite/zt-37y31pz9c-chP0FWRtmsagfpF8r4m37g)) and we'll do our best to guide you in the right direction.

> **Note:** this documentation is a work-in-progress - if you see something that's not quite right or missing, we'd really appreciate a PR!

This contribution guide assumes you have at least a basic understanding of both Go and Terraform itself (for example you know what a Data Source and a Resource are) - more information on those can be found [in the Terraform documentation](https://www.terraform.io/docs/language/index.html).

## Topics

### Getting Started

* [Overview of the Provider](topics/high-level-overview.md) - Repository structure, service package layouts, and Azure SDKs.
* [Building the Provider](topics/building-the-provider.md) - Building locally, running unit tests, and running local lint and doc checks.
* [Debugging the Provider](topics/debugging-the-provider.md) - Using Terraform logs, HTTP proxies, and the Delve debugger.
* [Running the Tests](topics/running-the-tests.md) - Running acceptance tests and setting `ARM_*` environment variables.
* [Opening a Pull Request](topics/guide-opening-a-pr.md) - Keeping PRs focused, writing titles, and what to expect in review.
* [AI Usage](topics/ai-usage.md) - Transparency, accountability, and quality guidelines for AI-assisted PRs.

### Creating New Resources & Data Sources

* [Adding a new Service Package](topics/guide-new-service-package.md) - Setting up a new service package and registering its client.
* [Adding a new Resource](topics/guide-new-resource.md) - Building a new Typed resource (pair with [Resource Identity](topics/guide-resource-identity.md), [List Resource](topics/guide-list-resource.md), and [Documentation Standards](topics/reference-documentation-standards.md)).
* [Adding a new List Resource](topics/guide-list-resource.md) - Adding the companion List Resource and docs required for new resources when a List API exists.
* [Adding a new Data Source](topics/guide-new-data-source.md) - Building a new Typed data source (pair with [Documentation Standards](topics/reference-documentation-standards.md)).
* [When to create a new Resource vs Inline Block](topics/guide-new-resource-vs-inline.md) - Deciding between a standalone resource and a nested block.

### Extending Existing Resources

* [Adding a new Feature](topics/guide-new-feature.md) - Adding a toggle to the provider's `features {}` block (not general resource properties).
* [Adding fields to an existing Resource](topics/guide-new-fields-to-resource.md) - Extending an existing resource without breaking configs or reordering unrelated fields.
* [Adding fields to an existing Data Source](topics/guide-new-fields-to-data-source.md) - Extending an existing data source with new arguments or attributes.
* [Adding Resource Identity](topics/guide-resource-identity.md) - Implementing Resource Identity and its generated tests.
* [Adding Write-Only Attributes](topics/guide-new-write-only-attribute.md) - Supporting write-only (`*_wo`) attributes and version triggers (`*_wo_version`).

### Maintenance & Updates

* [Updating API Versions](topics/guide-api-version.md) - Upgrading ARM API versions and our stable-only API policy.
* [Adding State Migrations](topics/guide-state-migrations.md) - Writing state upgraders when persisted state or Resource IDs change.
* [Breaking Changes and Deprecations](topics/guide-breaking-changes.md) - Deprecating fields or resources and gating breaking changes for the next major release.

### Reference

* [Acceptance Testing](topics/reference-acceptance-testing.md) - Writing `TestAcc*` tests, fixtures, pre-checks, and import steps.
* [Best Practices](topics/best-practices.md) - Core coding patterns for CRUD, Typed vs. Untyped resources, `Optional + Computed`, and diffs.
* [Glossary](topics/reference-glossary.md)
* [Naming](topics/reference-naming.md) - Naming conventions for resources, fields, booleans, units, and Resource IDs.
* [Resource IDs](topics/guide-resource-ids.md) - Building, validating, parsing, and normalizing Resource IDs.
* [Schema Design](topics/schema-design-considerations.md) - Flattening blocks, enum design, validation constraints, and defaults.
* [Provider Documentation Standards](topics/reference-documentation-standards.md) - Standards for resource and data source docs in `website/docs/r` and `website/docs/d`.
* [Working with Errors](topics/reference-errors.md) - Wrapping, formatting, and structuring error messages.

### Maintainers

* [Merging PRs](topics/maintainer-merging.md)

### FAQ

* [Frequently Asked Questions](topics/frequently-asked-questions.md)
