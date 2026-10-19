package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// OrganizationClient is the interface used by organization tool handlers.
type OrganizationClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Organization], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.Organization, error)
	Create(ctx context.Context, object *model.OrganizationRequest) (*model.Organization, error)
	UpdatePartial(ctx context.Context, id string, object *model.PatchedOrganizationRequest) (*model.Organization, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
	Undelete(ctx context.Context, id string) error
	Restore(ctx context.Context, id string) error
	Stats(ctx context.Context, id string) (*commonmodel.Statistics, error)
}
