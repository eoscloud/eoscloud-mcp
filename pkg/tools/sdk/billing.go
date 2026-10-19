package sdk

import (
	"context"
	"net/url"

	"go.eoscloud.io/go-eoscloud/eoscloud/billing/billingaccount"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// BillingAccountClient is the interface used by billing-account tool handlers.
type BillingAccountClient interface {
	Get(ctx context.Context, id string, filter url.Values) (*model.BillingAccountItem, error)
	Create(ctx context.Context, object *model.CreateBillingAccountRequest) (*model.BillingAccountItem, error)
	UpdatePartial(ctx context.Context, id string, object *model.UpdateBillingAccountRequest) (*model.BillingAccountItem, error)
	GetCreditInfo(ctx context.Context, id string, opts billingaccount.GetCreditInfoOptions) (*model.CreditInfo, error)
}

// InvoiceClient is the interface used by invoice tool handlers.
type InvoiceClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Invoice], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.Invoice, error)
}

// InvoiceItemClient is the interface used by invoice-item tool handlers.
type InvoiceItemClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.InvoiceItem], error)
}

// InvoicePositionClient is the interface used by invoice-position tool handlers.
type InvoicePositionClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.InvoicePosition], error)
}

// CurrencyClient is the interface used by currency tool handlers.
type CurrencyClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Currency], error)
}
