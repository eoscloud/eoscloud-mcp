// Package sdk defines narrow interfaces over the go-eoscloud client so that
// tool handlers can be written against interfaces rather than concrete types.
//
// # Adapter pattern
//
// [Wrap] converts a *eoscloud.Client into the [Client] interface by returning
// a thin adapter whose per-resource accessor methods return the upstream
// resource fields directly. Because the upstream resource types (e.g.
// vm.APIClient, network.APIClient) already expose exactly the methods we
// mirror in each per-resource interface, the upstream concrete types satisfy
// our interfaces implicitly — the adapter never wraps them.
//
// # Escape hatch
//
// The current adapter does not expose a Raw() accessor to the underlying
// *eoscloud.Client. The two callers that need direct client access (auth.go
// and vm_push.go) continue to use *eoscloud.Client directly for now. A Raw()
// method may be added in Phase 2 if those call sites are migrated.
package sdk
