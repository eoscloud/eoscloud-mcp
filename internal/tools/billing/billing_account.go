// Package billing provides MCP tool registrations for the eos cloud billing
// service (billing accounts, invoices, invoice items/positions, currencies).
package billing

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/sdk"
	"go.eoscloud.io/eoscloud-mcp/internal/tools/toolutil"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/billingaccount"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
)

// RegisterBillingAccountTools registers the billing-account MCP tools.
func RegisterBillingAccountTools(s *server.MCPServer, client sdk.Client) {
	registerBillingAccountGet(s, client)
	registerBillingAccountCreate(s, client)
	registerBillingAccountPatch(s, client)
	registerBillingAccountCreditInfo(s, client)
}

func billingAccountOptions() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithString("street1", mcp.Description("Address line 1.")),
		mcp.WithString("street2", mcp.Description("Address line 2.")),
		mcp.WithString("city", mcp.Description("City.")),
		mcp.WithString("state", mcp.Description("State/province.")),
		mcp.WithString("postal_code", mcp.Description("Postal code.")),
		mcp.WithString("country_code", mcp.Description("ISO country code.")),
		mcp.WithString("name", mcp.Description("Billing account / contact name.")),
		mcp.WithString("contact_email", mcp.Description("Contact email.")),
		mcp.WithString("contact_phone", mcp.Description("Contact phone.")),
		mcp.WithString("tax_id", mcp.Description("Tax ID.")),
		mcp.WithString("currency_code", mcp.Description("ISO 4217 currency code.")),
	}
}

func parseBillingAccount(req mcp.CallToolRequest) model.BillingAccount {
	acc := model.BillingAccount{}
	if v := mcp.ParseString(req, "street1", ""); v != "" {
		acc.Street1 = &v
	}
	if v := mcp.ParseString(req, "street2", ""); v != "" {
		acc.Street2 = &v
	}
	if v := mcp.ParseString(req, "city", ""); v != "" {
		acc.City = &v
	}
	if v := mcp.ParseString(req, "state", ""); v != "" {
		acc.State = &v
	}
	if v := mcp.ParseString(req, "postal_code", ""); v != "" {
		acc.PostalCode = &v
	}
	if v := mcp.ParseString(req, "country_code", ""); v != "" {
		acc.CountryCode = &v
	}
	if v := mcp.ParseString(req, "name", ""); v != "" {
		acc.Name = &v
	}
	if v := mcp.ParseString(req, "contact_email", ""); v != "" {
		acc.Email = &v
	}
	if v := mcp.ParseString(req, "contact_phone", ""); v != "" {
		acc.Phone = &v
	}
	if v := mcp.ParseString(req, "tax_id", ""); v != "" {
		acc.TaxId = &v
	}
	if v := mcp.ParseString(req, "currency_code", ""); v != "" {
		acc.CurrencyCode = &v
	}
	return acc
}

func registerBillingAccountGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_billing_account_get",
			mcp.WithDescription("Get details of a specific billing account."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the billing account.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			acc, err := client.BillingAccount().Get(ctx, id, url.Values{})
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(acc)
		},
	)
}

func registerBillingAccountCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_billing_account_create",
			append([]mcp.ToolOption{
				mcp.WithDescription("Create a new billing account."),
				mcp.WithString("organization_id", mcp.Required(), mcp.Description("ID of the owning organization.")),
			}, billingAccountOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			createReq := model.CreateBillingAccountRequest{
				OrganizationID: mcp.ParseString(req, "organization_id", ""),
				BillingAccount: parseBillingAccount(req),
			}
			acc, err := client.BillingAccount().Create(ctx, &createReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(acc)
		},
	)
}

func registerBillingAccountPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_billing_account_patch",
			append([]mcp.ToolOption{
				mcp.WithDescription("Partially update a billing account (only provided fields are changed)."),
				mcp.WithString("id", mcp.Required(), mcp.Description("ID of the billing account.")),
			}, billingAccountOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			updateReq := model.UpdateBillingAccountRequest{
				BillingAccount: parseBillingAccount(req),
			}
			acc, err := client.BillingAccount().UpdatePartial(ctx, id, &updateReq)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(acc)
		},
	)
}

func registerBillingAccountCreditInfo(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_billing_account_credit_info",
			mcp.WithDescription("Get price information (net/gross/vat) for a given amount of credits on a billing account."),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID of the billing account.")),
			mcp.WithString("product_id", mcp.Required(), mcp.Description("ID of the product to price.")),
			mcp.WithNumber("milli_credits", mcp.Description("Amount of milli-credits to price.")),
			mcp.WithNumber("micro_credits", mcp.Description("Amount of micro-credits to price.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			milli, err := toolutil.ParseUint(req, "milli_credits")
			if err != nil {
				return toolutil.ErrResult(err)
			}
			micro, err := toolutil.ParseUint(req, "micro_credits")
			if err != nil {
				return toolutil.ErrResult(err)
			}
			opts := billingaccount.GetCreditInfoOptions{
				ProductID:    mcp.ParseString(req, "product_id", ""),
				MilliCredits: milli,
				MicroCredits: micro,
			}
			info, err := client.BillingAccount().GetCreditInfo(ctx, id, opts)
			if err != nil {
				return toolutil.ErrResult(err)
			}
			return toolutil.JSONResult(info)
		},
	)
}
