# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Rules for the Terraform in acceptance tests, which `make testcfg-lint` checks one test step at a time.
#
# Every rule tflint ships with is listed below with why it is on or off. The preset switches all of them on, so a rule added by a newer
# tflint is on until it is given an entry here.

plugin "terraform" {
  enabled = true
  preset  = "all"
}

# ---------------------------------------------------------------------------------------------------------------------------------------------
# On: mistakes a test config can make
# ---------------------------------------------------------------------------------------------------------------------------------------------

# the same key twice in a map: only the last one is used, so the test is not setting what it appears to
rule "terraform_map_duplicate_keys" {
  enabled = true
}

# a list compared with [] is never equal, so the condition is always false; length() is what was meant
rule "terraform_empty_list_equality" {
  enabled = true
}

# lookup() with no default is an old way to read a map, where map["key"] does the same
rule "terraform_deprecated_lookup" {
  enabled = true
}

# ---------------------------------------------------------------------------------------------------------------------------------------------
# On, though nothing in a test can break them today: tests use no modules, JSON configs or remote workspaces. They cost nothing and would
# catch the first one that did
# ---------------------------------------------------------------------------------------------------------------------------------------------

# a config written as JSON must follow the official layout
rule "terraform_json_syntax" {
  enabled = true
}

# a module fetched from git must name a fixed version, not a branch that moves
rule "terraform_module_pinned_source" {
  enabled = true
}

# a module fetched from git at a fixed version should not download the whole history
rule "terraform_module_shallow_clone" {
  enabled = true
}

# a module from the registry must say which version it wants
rule "terraform_module_version" {
  enabled = true
}

# a provider that is asked for but never used
rule "terraform_unused_required_providers" {
  enabled = true
}

# terraform.workspace does not hold the workspace's name when runs happen remotely
rule "terraform_workspace_remote" {
  enabled = true
}

# ---------------------------------------------------------------------------------------------------------------------------------------------
# Off: they do not suit a test config
# ---------------------------------------------------------------------------------------------------------------------------------------------

# the test framework chooses the Terraform version a test runs with, so the config does not state one
rule "terraform_required_version" {
  enabled = false
}

# the test framework supplies the providers and their versions, so the config does not list them
rule "terraform_required_providers" {
  enabled = false
}

# a test config is one string in a Go file, not a module laid out as main.tf, variables.tf and outputs.tf
rule "terraform_standard_module_structure" {
  enabled = false
}

# a data source test declares the data source and checks it from Go, so nothing in the config refers to it
rule "terraform_unused_declarations" {
  enabled = false
}

# a variable in a test is there to exercise the provider, so a description would be read by no one
rule "terraform_documented_variables" {
  enabled = false
}

# an output in a test is there to exercise the provider, so a description would be read by no one
rule "terraform_documented_outputs" {
  enabled = false
}

# a type only lets terraform validate check how the variable is used, such as a list where a number is needed. The test's real run catches the
# same thing, and Terraform converts between 1234 and "1234" with or without one
rule "terraform_typed_variables" {
  enabled = false
}

# ---------------------------------------------------------------------------------------------------------------------------------------------
# Off for now: worth having, but existing tests break each of them. TODO: switch each on once the tests are fixed
# ---------------------------------------------------------------------------------------------------------------------------------------------

# "${azurerm_x.test.id}" where azurerm_x.test.id says the same without the quotes
rule "terraform_deprecated_interpolation" {
  enabled = false
}

# list.0.id, the old way to pick an item, where list[0].id is meant
rule "terraform_deprecated_index" {
  enabled = false
}

# a comment that starts with //, where Terraform's own style is #
rule "terraform_comment_syntax" {
  enabled = false
}

# a resource, data source, variable or output whose name is not lower case with underscores
rule "terraform_naming_convention" {
  enabled = false
}
