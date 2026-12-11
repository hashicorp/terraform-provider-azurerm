// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package pluginsdk

import (
	"sync"
	"sync/atomic"
)

// readingEverySchema counts requests in progress that read every schema once, see ReadingEverySchema.
var readingEverySchema atomic.Int32

// ReadingEverySchema tells schemas not to keep themselves until the returned func is called, so a request that reads every schema once can
// free each one as it goes. Call it around Terraform's request for the full provider schema.
func ReadingEverySchema() (done func()) {
	readingEverySchema.Add(1)

	return func() { readingEverySchema.Add(-1) }
}

// SchemaOnFirstUse returns a SchemaFunc that builds the schema the first time it is asked for and returns that same schema after, so a provider
// process only builds the schemas of the resources it is used for. While every schema is being read it builds without keeping, see ReadingEverySchema.
func SchemaOnFirstUse(build func() map[string]*Schema) func() map[string]*Schema {
	kept := sync.OnceValue(build)
	var built atomic.Bool

	return func() map[string]*Schema {
		if !built.Load() && readingEverySchema.Load() > 0 {
			return build()
		}

		s := kept()
		built.Store(true)

		return s
	}
}
