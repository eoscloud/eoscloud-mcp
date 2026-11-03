package sdk

import (
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/acl"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/acl/rule"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/block"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/forward"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/ip"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/loadbalancer"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/network"
	ipproduct "go.eoscloud.io/go-eoscloud/eoscloud/compute/product/ip"
	lbproduct "go.eoscloud.io/go-eoscloud/eoscloud/compute/product/loadbalancer"
	vmproduct "go.eoscloud.io/go-eoscloud/eoscloud/compute/product/vm"
	volumeproduct "go.eoscloud.io/go-eoscloud/eoscloud/compute/product/volume"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/vm"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/vm/groups"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/vm/image"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/vm/snapshot"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/vm/template"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/volume"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/bucket"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/district"
	osbucketproduct "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/product/bucket"
	osuser "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/user"
)

// Compile-time assertions that the upstream go-eoscloud resource types satisfy
// our per-resource interfaces. If go-eoscloud changes a method signature the
// corresponding line below fails to compile, pointing directly at the drifted
// resource. These declarations are zero-runtime-cost and do not require a
// Test* function.

// Compute resource interfaces.
var _ VMClient = (vm.APIClient)(nil)
var _ VMGroupClient = (groups.APIClient)(nil)
var _ LoadBalancerClient = (loadbalancer.APIClient)(nil)
var _ NetworkClient = (network.APIClient)(nil)
var _ VolumeClient = (volume.APIClient)(nil)
var _ ACLClient = (acl.APIClient)(nil)
var _ ACLRuleClient = (rule.APIClient)(nil)
var _ PublicIPClient = (ip.APIClient)(nil)
var _ PortForwardClient = (forward.APIClient)(nil)
var _ VMSnapshotClient = (snapshot.APIClient)(nil)
var _ VMTemplateClient = (template.APIClient)(nil)
var _ BlockClient = (block.APIClient)(nil)
var _ VMProductClient = (vmproduct.APIClient)(nil)
var _ VolumeProductClient = (volumeproduct.APIClient)(nil)
var _ PublicIPProductClient = (ipproduct.APIClient)(nil)
var _ LoadBalancerProductClient = (lbproduct.APIClient)(nil)
var _ VMImageClient = (image.APIClient)(nil)

// Object-storage resource interfaces.
var _ OSUserClient = (osuser.APIClient)(nil)
var _ OSBucketClient = (bucket.APIClient)(nil)
var _ OSDistrictClient = (district.APIClient)(nil)
var _ OSBucketProductClient = (osbucketproduct.APIClient)(nil)

// Top-level Client aggregator (also covers ObjectStorageRealmStats transitively).
var _ Client = (*clientAdapter)(nil)
