package tools

// Instructions is the server-level guidance sent to MCP clients on
// initialize. It carries what is true across every compute tool, so the
// per-tool descriptions can stay short. Keep it compact: clients load it into
// the model context for the whole session.
const Instructions = `eos cloud: manage compute (VMs, networks, volumes, ...) and object storage.

IDs and discovery
- Resource IDs are UUIDs; a name is not accepted as an ID. Find one with the *_list tool and filter=name=<exact name>.
- Prefer a filtered list over a full one, and use fields=id,name,status to keep results small. A filter key the resource does not support is ignored, so check the result really is filtered.
- Lists return 25 items per page (the server allows at most 250); follow "next" or increase page when count exceeds what you got.
- A filter value cannot contain a comma, so *__in lists are not usable: make one call per value.
- To create a VM: eos_compute_block_list, then eos_compute_vm_product_list (filter=block_ids__id__in=<block id>,active=true), eos_compute_vm_image_list (filter=active=true), and eos_compute_network_list (filter=block_id=<block id>); the network must be in the same block as the VM. Sizes: disk_size and volume capacity are in MB, ram_size in MiB.

Asynchronous changes
- Create, delete, attach, detach, resize, upscale and power calls return at once. Poll the *_get tool until status is READY (CREATING, UPDATING and DESTROYING are transitional). Power actions also move power_state (started, stopped, starting, stopping, rebooting).
- A failed create removes the resource, so a later get answers not found. A deleted resource also answers not found.
- A 409 means the resource or its parent is not READY yet: wait and poll, do not retry in a loop. A 422 means a rule is violated: change the request. eos_compute_actions_list shows what a resource can do right now and why not.
- Do not call the same change twice to "make sure": creates are not idempotent.

Dependencies (what blocks what)
- Delete a VM: it must be stopped, with no snapshots and no public IP attached. Its root volume goes with it.
- Delete a network: no VMs, port forwards or non-default public IPs may remain.
- Delete an ACL: no network may use it. Delete a VM group: no ACL rule or load balancer may use it. Delete a peering group: it must have no member networks.
- Delete a public IP: it must be detached and not the listener of a port forward. Delete a volume: it must be detached.
- Stopped VM required for: delete, upscale, change network, template creation. Upscale only goes to a heavier product (higher weight), never down.
- Fixed after creation (create a new resource instead): a VM's name, block, image, network (use change_network), disk size and user_data; a volume's block; a network's name and prefixes.

Realm and ownership
- Every compute call is scoped to the realm in your token; there is no realm parameter.
- Blocks, districts, products and images are global and read-only.`
