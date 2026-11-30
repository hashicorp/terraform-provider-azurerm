// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package common

// OnDemand is a stand-in for the provider's client that builds a service's clients the first time they are asked for. The acceptance tests can
// use one, so that a test is built with only the services its checks use and not every service in the provider.
type OnDemand interface {
	// ServiceClient returns the clients kept under name, calling build to make them the first time.
	ServiceClient(name string, build func(o *ClientOptions) (any, error)) any
}

// ClientOnDemand is what a service's generated `From` falls back to when it is handed an OnDemand and not the provider's client.
func ClientOnDemand[T any](meta any, name string, build func(o *ClientOptions) (T, error)) T {
	return meta.(OnDemand).ServiceClient(name, func(o *ClientOptions) (any, error) { return build(o) }).(T)
}
