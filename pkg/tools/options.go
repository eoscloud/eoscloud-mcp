package tools

// Option configured which optional tool groups RegisterAll registered. All
// tool groups are now always registered, so no Option has any effect.
type Option func(*options)

type options struct{}

// WithLoadBalancers is a no-op kept for backwards compatibility.
//
// Deprecated: load balancer tools are always registered.
func WithLoadBalancers() Option {
	return func(*options) {}
}

// WithPeeringGroups is a no-op kept for backwards compatibility.
//
// Deprecated: peering group tools are always registered.
func WithPeeringGroups() Option {
	return func(*options) {}
}
