package tools

// Filter keys per compute resource, appended to the filter parameter of each
// *_list tool. They mirror the API's filter sets (compute/filters in the
// compute service). The `__in` lookups are left out on purpose: a filter value
// cannot contain a comma, so a list of values cannot be passed.
const (
	filterTimestamps = "created_at and updated_at, each also with __gt, __gte, __lt, __lte or __date (e.g. created_at__gte=2026-01-01)"

	filtersVM = "id__startswith, name, name__contains, description__contains, " +
		"status (CREATING, READY, UPDATING, DESTROYING), power_state (started, stopped, starting, stopping, rebooting), " +
		"agent_ready (true/false), block_id, network_id, product_id, image_id, " +
		"volume (ID of an attached volume), " + filterTimestamps

	filtersVMImage = "id__startswith, name, name__contains, architecture (amd64, arm64), active (true/false), cloud_init (true/false)"

	filtersVMProduct = "id__startswith, name, name__contains, description__contains, active (true/false), " +
		"block_ids__id__in (a single block ID: products available in that block), category, unit (pieces, minutes, gigabytes), " +
		"weight and micro_credits_per_unit (each also with __gt, __gte, __lt, __lte). Products are ordered by weight"

	filtersProduct = "id__startswith, name, name__contains, description__contains, active (true/false), " +
		"block_ids__id__in (a single block ID: products available in that block), unit (pieces, minutes, gigabytes), " +
		"weight and micro_credits_per_unit (each also with __gt, __gte, __lt, __lte). Products are ordered by weight"

	filtersBucketProduct = "id__startswith, name, name__contains, description__contains, active (true/false), " +
		"unit (gigabytehours), weight and micro_credits_per_unit (each also with __gt, __gte, __lt, __lte). Products are ordered by weight"

	filtersBlock = "id__startswith, name, name__contains, identifier, architecture (amd64, arm64), " +
		"optimization (d general, g GPU, a ARM, c compute, m memory), product (a product ID: blocks offering it)"

	filtersDistrict = "id__startswith, region_id, datacenter, slug, slug__contains"

	filtersNetwork = "id__startswith, name, name__contains, status, block_id, dns_zone, v4_prefix, v6_prefix, " +
		"vm (ID of a VM on the network), " + filterTimestamps

	filtersACL = "id__startswith, name, name__contains, description__contains, status, block_id, " +
		"network (ID of a network using the ACL), " + filterTimestamps

	filtersACLRule = "id__startswith, acl_id, status, action (allow, drop), protocol (tcp, udp, icmp4, icmp6, any), " +
		"icmp_type, icmp_code, source_ports__contains, destination_ports__contains, description__contains, " +
		"sources and destinations (an IP/CIDR/range, or a VM or VM group ID: rules that contain it), " + filterTimestamps

	filtersPublicIP = "id__startswith, ip, ip_family (4, 6), default (true/false: a network's own gateway IPs), " +
		"network_id, vm_id, vm_id__isnull (true: unattached IPs), description__contains, created_at (also __gt, __gte, __lt, __lte, __date)"

	filtersPortForward = "id__startswith, status, network_id, listener_id (public IP ID), protocol (tcp, udp, any), " +
		"target, source_ports__contains, destination_ports__contains, description__contains, " + filterTimestamps

	filtersVolume = "id__startswith, name, name__contains, description__contains, status, block_id, " +
		"vm_id (volumes attached to that VM), vm_id__isnull (true: detached volumes), root_disk (true/false: VM root disks), " +
		"capacity (MB; also __gt, __gte, __lt, __lte), " + filterTimestamps

	filtersSnapshot = "id__startswith, vm_id, name, name__contains, status, " + filterTimestamps

	filtersTemplate = "id__startswith, name, name__contains, description__contains, status, block_id, image_id, " +
		"cloud_init__exact (true/false), disk_size (MB; also __gt, __gte, __lt, __lte), " + filterTimestamps

	filtersVMGroup = "id__startswith, name, name__contains, status, district_id, " +
		"vm (ID of a member VM), " + filterTimestamps

	filtersPeeringGroup = "id__startswith, name, name__contains, status, district_id, " +
		"network (ID of a member network), " + filterTimestamps

	filtersLoadBalancer = "id__startswith, name, name__contains, description__contains, status, district_id, " +
		"target_group_id (VM group ID), protocol (tcp, udp), listener_id, " +
		"source_ports__contains, destination_ports__contains, " + filterTimestamps
)
