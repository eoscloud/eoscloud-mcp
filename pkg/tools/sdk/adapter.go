package sdk

import (
	"context"

	eoscloud "go.eoscloud.io/go-eoscloud/eoscloud"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
)

// clientAdapter wraps a *eoscloud.Client and satisfies [Client].
// Each accessor returns the corresponding upstream field directly; the
// upstream concrete types implicitly satisfy our per-resource interfaces.
type clientAdapter struct {
	c *eoscloud.Client
}

// Wrap returns a [Client] backed by c. c must not be nil.
func Wrap(c *eoscloud.Client) Client {
	return &clientAdapter{c: c}
}

func (a *clientAdapter) VM() VMClient                     { return a.c.Compute.VM }
func (a *clientAdapter) VMGroups() VMGroupClient          { return a.c.Compute.VMGroup }
func (a *clientAdapter) LoadBalancer() LoadBalancerClient { return a.c.Compute.LoadBalancer }
func (a *clientAdapter) VMSnapshot() VMSnapshotClient     { return a.c.Compute.VMSnapshot }
func (a *clientAdapter) VMTemplate() VMTemplateClient     { return a.c.Compute.VMTemplate }
func (a *clientAdapter) VMImage() VMImageClient           { return a.c.Compute.VMImage }
func (a *clientAdapter) Network() NetworkClient           { return a.c.Compute.Network }
func (a *clientAdapter) PeeringGroup() PeeringGroupClient { return a.c.Compute.PeeringGroup }
func (a *clientAdapter) Volume() VolumeClient             { return a.c.Compute.Volume }
func (a *clientAdapter) ACL() ACLClient                   { return a.c.Compute.ACL }
func (a *clientAdapter) ACLRule() ACLRuleClient           { return a.c.Compute.ACLRule }
func (a *clientAdapter) PublicIP() PublicIPClient         { return a.c.Compute.PublicIP }
func (a *clientAdapter) PortForward() PortForwardClient   { return a.c.Compute.Forward }
func (a *clientAdapter) Block() BlockClient               { return a.c.Compute.Block }
func (a *clientAdapter) District() DistrictClient         { return a.c.Compute.District }
func (a *clientAdapter) VMProduct() VMProductClient       { return a.c.Compute.VMProduct }
func (a *clientAdapter) VolumeProduct() VolumeProductClient {
	return a.c.Compute.VolumeProduct
}
func (a *clientAdapter) PublicIPProduct() PublicIPProductClient {
	return a.c.Compute.PublicIPProduct
}
func (a *clientAdapter) LoadBalancerProduct() LoadBalancerProductClient {
	return a.c.Compute.LoadBalancerProduct
}
func (a *clientAdapter) OSUser() OSUserClient         { return a.c.ObjectStorage.User }
func (a *clientAdapter) OSBucket() OSBucketClient     { return a.c.ObjectStorage.Bucket }
func (a *clientAdapter) OSDistrict() OSDistrictClient { return a.c.ObjectStorage.District }
func (a *clientAdapter) OSBucketProduct() OSBucketProductClient {
	return a.c.ObjectStorage.BucketProduct
}

func (a *clientAdapter) ObjectStorageRealmStats(ctx context.Context) (*commonmodel.Statistics, error) {
	return a.c.ObjectStorage.Stats(ctx)
}

func (a *clientAdapter) ComputeRealmStats(ctx context.Context) (*commonmodel.Statistics, error) {
	return a.c.Compute.Stats(ctx)
}

func (a *clientAdapter) Organization() OrganizationClient { return a.c.Organization.Organization }
func (a *clientAdapter) Realm() RealmClient               { return a.c.Organization.Realm }
func (a *clientAdapter) Member() MemberClient             { return a.c.Organization.Member }
func (a *clientAdapter) Role() RoleClient                 { return a.c.Organization.Role }
func (a *clientAdapter) Invitation() InvitationClient     { return a.c.Organization.Invitation }
func (a *clientAdapter) ClientCredential() ClientCredentialClient {
	return a.c.Organization.ClientCredential
}

func (a *clientAdapter) Search() SearchClient { return a.c.Search }

func (a *clientAdapter) Auditlog() AuditlogClient                 { return a.c.Auditlog.AuditLog }
func (a *clientAdapter) AuditlogIdentity() AuditlogIdentityClient { return a.c.Auditlog.Identity }
func (a *clientAdapter) AuditlogService() AuditlogServiceClient   { return a.c.Auditlog.Service }
func (a *clientAdapter) AuditlogResourceKind() AuditlogResourceKindClient {
	return a.c.Auditlog.ResourceKind
}
func (a *clientAdapter) AuditlogResource() AuditlogResourceClient     { return a.c.Auditlog.Resource }
func (a *clientAdapter) AuditlogActionType() AuditlogActionTypeClient { return a.c.Auditlog.ActionType }

func (a *clientAdapter) BillingAccount() BillingAccountClient   { return a.c.Billing.BillingAccount }
func (a *clientAdapter) Invoice() InvoiceClient                 { return a.c.Billing.Invoice }
func (a *clientAdapter) InvoiceItem() InvoiceItemClient         { return a.c.Billing.InvoiceItem }
func (a *clientAdapter) InvoicePosition() InvoicePositionClient { return a.c.Billing.InvoicePosition }
func (a *clientAdapter) Currency() CurrencyClient               { return a.c.Billing.Currency }

// compile-time check
var _ Client = (*clientAdapter)(nil)
