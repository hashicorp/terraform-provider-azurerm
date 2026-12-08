# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Rules for the Terraform in acceptance tests, which `make testcfg-lint` checks one test step at a time.

plugin "terraform" {
  enabled = true
  preset  = "all"
}

# a test config is run by the test framework, which pins the versions itself, and it is not laid out as a module
rule "terraform_required_version" {
  enabled = false
}

rule "terraform_required_providers" {
  enabled = false
}

rule "terraform_standard_module_structure" {
  enabled = false
}

# a data source test declares the data source and checks it from Go, so nothing in the config refers to it
rule "terraform_unused_declarations" {
  enabled = false
}

# a variable or output in a test is there to exercise the provider, not to be read by anyone
rule "terraform_documented_variables" {
  enabled = false
}

rule "terraform_documented_outputs" {
  enabled = false
}

rule "terraform_typed_variables" {
  enabled = false
}

# TODO: existing tests break each of these, so they are off until the tests are fixed
rule "terraform_comment_syntax" {
  enabled = false
}

rule "terraform_deprecated_index" {
  enabled = false
}

rule "terraform_deprecated_interpolation" {
  enabled = false
}

rule "terraform_naming_convention" {
  enabled = false
}
