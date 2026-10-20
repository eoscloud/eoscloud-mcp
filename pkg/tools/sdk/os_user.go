package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// OSUserClient is the interface used by object_storage_user.go tool handlers.
type OSUserClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.User], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.User, error)
	Create(ctx context.Context, object *model.UserRequest) (*model.User, error)
	Update(ctx context.Context, id string, object *model.PatchedUserRequest) (*model.User, error)
	UpdatePartial(ctx context.Context, id string, object *model.PatchedUserRequest) (*model.User, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
	Reset(ctx context.Context, id *string) (*model.User, error)
}
