package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// VMSnapshotClient is the interface used by vm_snapshot.go tool handlers.
type VMSnapshotClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Snapshot], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.Snapshot, error)
	Create(ctx context.Context, object *model.SnapshotRequest) (*model.Snapshot, error)
	Update(ctx context.Context, id string, object *model.PatchedSnapshotRequest) (*model.Snapshot, error)
	UpdatePartial(ctx context.Context, id string, object *model.PatchedSnapshotRequest) (*model.Snapshot, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
	Stats(ctx context.Context, id *string) (*commonmodel.Statistics, error)
	Restore(ctx context.Context, id *string) (*model.Snapshot, error)
}
