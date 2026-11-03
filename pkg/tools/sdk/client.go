package sdk

import (
	"context"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
)

// Client is the top-level interface that tool handlers use to reach all
// compute and object-storage resources. It aggregates per-resource accessors
// plus the ObjectStorage-level realm statistics call.
type Client interface {
	// Compute resources
	VM() VMClient
	VMGroups() VMGroupClient
	LoadBalancer() LoadBalancerClient
	VMSnapshot() VMSnapshotClient
	VMTemplate() VMTemplateClient
	VMImage() VMImageClient
	Network() NetworkClient
	PeeringGroup() PeeringGroupClient
	Volume() VolumeClient
	ACL() ACLClient
	ACLRule() ACLRuleClient
	PublicIP() PublicIPClient
	PortForward() PortForwardClient
	Block() BlockClient
	District() DistrictClient
	VMProduct() VMProductClient
	VolumeProduct() VolumeProductClient
	PublicIPProduct() PublicIPProductClient
	LoadBalancerProduct() LoadBalancerProductClient

	// Object storage resources
	OSUser() OSUserClient
	OSBucket() OSBucketClient
	OSDistrict() OSDistrictClient
	OSBucketProduct() OSBucketProductClient

	// Top-level object storage method (not on a sub-client)
	ObjectStorageRealmStats(ctx context.Context) (*commonmodel.Statistics, error)

	// Top-level compute method (not on a sub-client)
	ComputeRealmStats(ctx context.Context) (*commonmodel.Statistics, error)

	// Organization resources
	Organization() OrganizationClient
	Realm() RealmClient
	Member() MemberClient
	Role() RoleClient
	Invitation() InvitationClient
	ClientCredential() ClientCredentialClient

	// Search
	Search() SearchClient

	// Auditlog resources
	Auditlog() AuditlogClient
	AuditlogIdentity() AuditlogIdentityClient
	AuditlogService() AuditlogServiceClient
	AuditlogResourceKind() AuditlogResourceKindClient
	AuditlogResource() AuditlogResourceClient
	AuditlogActionType() AuditlogActionTypeClient

	// Billing resources
	BillingAccount() BillingAccountClient
	Invoice() InvoiceClient
	InvoiceItem() InvoiceItemClient
	InvoicePosition() InvoicePositionClient
	Currency() CurrencyClient
}
