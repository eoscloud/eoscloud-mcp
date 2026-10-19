package sdk

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// VMImageClient is the interface used by vm_image.go tool handlers.
type VMImageClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.VMImage], error)
}
