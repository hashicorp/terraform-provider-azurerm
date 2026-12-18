// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validation

import (
	"fmt"
	"regexp"
	"sync"
)

// compiledRegexes holds each pattern StringMatch and StringDoesNotMatch have compiled, so a pattern is compiled once however many validators
// use it, and only once a value is checked against it.
var compiledRegexes sync.Map

// compiledRegex returns pattern compiled, compiling it on first use. It panics on a pattern that does not compile, as regexp.MustCompile does.
func compiledRegex(pattern string) *regexp.Regexp {
	if r, ok := compiledRegexes.Load(pattern); ok {
		return r.(*regexp.Regexp)
	}

	r, _ := compiledRegexes.LoadOrStore(pattern, regexp.MustCompile(pattern))

	return r.(*regexp.Regexp)
}

func RegExHelper(i any, k, r string) (match bool, errors []error) {
	v, ok := i.(string)
	if !ok {
		return false, []error{fmt.Errorf("expected type of %q to be string", k)}
	}

	if regexp.MustCompile(r).MatchString(v) {
		return true, nil
	}

	return false, []error{fmt.Errorf("%q did not match regex %q", k, r)}
}
