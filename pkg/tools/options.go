package tools

// Option configures which optional tool groups RegisterAll registers.
type Option func(*options)

type options struct {
	loadBalancers   bool
	networkPeerings bool
}

// WithLoadBalancers registers the load balancer tools.
func WithLoadBalancers() Option {
	return func(o *options) { o.loadBalancers = true }
}

// WithNetworkPeerings registers the network peering tools.
func WithNetworkPeerings() Option {
	return func(o *options) { o.networkPeerings = true }
}
