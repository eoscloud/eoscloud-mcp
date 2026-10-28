package sdk

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// VMProductClient is the interface used by product.go tool handlers for VM products.
type VMProductClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.VMProduct], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.VMProduct, error)
}

// VolumeProductClient is the interface used by product.go tool handlers for volume products.
type VolumeProductClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.VolumeProduct], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.VolumeProduct, error)
}

// PublicIPProductClient is the interface used by product.go tool handlers for public IP products.
type PublicIPProductClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.PublicIPProduct], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.PublicIPProduct, error)
}

// LoadBalancerProductClient is the interface used by product.go tool handlers for load balancer products.
type LoadBalancerProductClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.LoadBalancerProduct], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.LoadBalancerProduct, error)
}
