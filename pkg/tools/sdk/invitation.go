package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// InvitationClient is the interface used by invitation tool handlers.
type InvitationClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Invitation], error)
	Create(ctx context.Context, object *model.InvitationRequest) (*model.Invitation, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
}
