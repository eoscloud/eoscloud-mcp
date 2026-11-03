package sdk

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// OSBucketProductClient is the interface used by object_storage_bucket_product.go tool handlers.
type OSBucketProductClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.BucketProduct], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.BucketProduct, error)
}
