package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// VMTemplateClient is the interface used by vm_template.go tool handlers.
type VMTemplateClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Template], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.Template, error)
	Create(ctx context.Context, object *model.TemplateRequest) (*model.Template, error)
	Update(ctx context.Context, id string, object *model.PatchedTemplateRequest) (*model.Template, error)
	UpdatePartial(ctx context.Context, id string, object *model.PatchedTemplateRequest) (*model.Template, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
	Stats(ctx context.Context, id *string) (*commonmodel.Statistics, error)
}
