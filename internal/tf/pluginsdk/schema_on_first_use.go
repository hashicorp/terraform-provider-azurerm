// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package pluginsdk

import "sync"

// SchemaOnFirstUse returns a SchemaFunc that builds the schema the first time it is asked for and returns that same schema after, so a provider
// process only builds the schemas of the resources it is used for.
func SchemaOnFirstUse(build func() map[string]*Schema) func() map[string]*Schema {
	return sync.OnceValue(build)
}
