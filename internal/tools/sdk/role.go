package sdk

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// RoleClient is the interface used by role tool handlers.
type RoleClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Role], error)
}
