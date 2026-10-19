package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// ClientCredentialClient is the interface used by client-credential tool handlers.
type ClientCredentialClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.ClientCredential], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.ClientCredential, error)
	Create(ctx context.Context, object *model.ClientCredentialRequest) (*model.ClientCredential, error)
	UpdatePartial(ctx context.Context, id string, object *model.PatchedClientCredentialRequest) (*model.ClientCredential, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
}
