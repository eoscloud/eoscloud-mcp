package sdk

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// AuditlogClient is the interface used by auditlog entry tool handlers.
type AuditlogClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[auditlog.Entry], error)
	Get(ctx context.Context, id string) (*auditlog.Entry, error)
}

// AuditlogIdentityClient is the interface used by auditlog identity filter tool handlers.
type AuditlogIdentityClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[auditlog.Identity], error)
}

// AuditlogServiceClient is the interface used by auditlog service filter tool handlers.
type AuditlogServiceClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[auditlog.Service], error)
}

// AuditlogResourceKindClient is the interface used by auditlog resource-kind filter tool handlers.
type AuditlogResourceKindClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[auditlog.ResourceKind], error)
}

// AuditlogResourceClient is the interface used by auditlog resource filter tool handlers.
type AuditlogResourceClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[auditlog.Resource], error)
}

// AuditlogActionTypeClient is the interface used by auditlog action-type filter tool handlers.
type AuditlogActionTypeClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[auditlog.ActionType], error)
}
