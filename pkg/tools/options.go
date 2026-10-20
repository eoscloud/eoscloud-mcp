package tools

// Option configures which optional tool groups RegisterAll registers.
type Option func(*options)

type options struct {
	loadBalancers bool
	peeringGroups bool
}

// WithLoadBalancers registers the load balancer tools.
func WithLoadBalancers() Option {
	return func(o *options) { o.loadBalancers = true }
}

// WithPeeringGroups registers the peering group tools.
func WithPeeringGroups() Option {
	return func(o *options) { o.peeringGroups = true }
}
