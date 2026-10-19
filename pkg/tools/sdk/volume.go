package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// VolumeClient is the interface used by volume.go tool handlers.
type VolumeClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.ListVolume], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.VolumeDetail, error)
	Create(ctx context.Context, object *model.VolumeRequest) (*model.VolumeDetail, error)
	Update(ctx context.Context, id string, object *model.PatchedVolumeRequest) (*model.VolumeDetail, error)
	UpdatePartial(ctx context.Context, id string, object *model.PatchedVolumeRequest) (*model.VolumeDetail, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
	Stats(ctx context.Context, id *string) (*commonmodel.Statistics, error)
	Attach(ctx context.Context, id *string, input *model.VolumeAttachRequest) (*model.VolumeDetail, error)
	Detach(ctx context.Context, id *string) (*model.VolumeDetail, error)
	Grow(ctx context.Context, id *string, object *model.GrowVolumeRequest) (*model.VolumeDetail, error)
}
