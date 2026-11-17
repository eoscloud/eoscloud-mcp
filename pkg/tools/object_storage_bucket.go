package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.eoscloud.io/eoscloud-mcp/pkg/tools/sdk"
	osmodel "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
)

const (
	descBucketID = "ID of the object storage bucket."
)

func registerObjectStorageBucketTools(s *server.MCPServer, client sdk.Client) {
	registerObjectStorageBucketList(s, client)
	registerObjectStorageBucketGet(s, client)
	registerObjectStorageBucketCreate(s, client)
	registerObjectStorageBucketPatch(s, client)
	registerObjectStorageBucketDelete(s, client)
	registerObjectStorageBucketGrow(s, client)
	registerObjectStorageBucketRecoverPolicy(s, client)
	registerObjectStorageStats(s, client)
}

func registerObjectStorageBucketList(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_list",
			append([]mcp.ToolOption{
				mcp.WithDescription("List all object storage buckets in the current organization and realm."),
			}, withListOptions()...)...,
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			listValues, err := parseListValues(req)
			if err != nil {
				return errResult(err)
			}
			page, err := client.OSBucket().List(ctx, listValues)
			if err != nil {
				return errResult(err)
			}
			projected, err := projectFields(req, page)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(projected)
		},
	)
}

func registerObjectStorageBucketGet(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_get",
			mcp.WithDescription("Get details of a specific object storage bucket."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descBucketID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			bucket, err := client.OSBucket().Get(ctx, id, url.Values{})
			if err != nil {
				return errResult(err)
			}
			return jsonResult(bucket)
		},
	)
}

func registerObjectStorageBucketCreate(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_create",
			mcp.WithDescription("Create a new object storage bucket."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the object storage bucket.")),
			mcp.WithString("product_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage bucket product (storage tier / pricing model). Use eos_object_storage_bucket_product_list to discover available products.")),
			mcp.WithString("district_id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage district (availability zone). Use eos_object_storage_district_list to discover available districts.")),
			mcp.WithNumber("quota", mcp.Required(), mcp.Description("Quota for the bucket in MB (e.g. 10000 for 10 GB). It must lie within the product's min_quota_bytes and max_quota_bytes, which are given in bytes (divide by 1000000 for MB); default_quota_bytes is the product's suggested size. See eos_object_storage_bucket_product_get.")),
			mcp.WithString("description", mcp.Description("Optional description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			bucketReq := osmodel.BucketRequest{
				Name:       mcp.ParseString(req, "name", ""),
				ProductID:  mcp.ParseString(req, "product_id", ""),
				DistrictID: mcp.ParseString(req, "district_id", ""),
				Quota:      mcp.ParseInt(req, "quota", 0),
			}
			if desc := mcp.ParseString(req, "description", ""); desc != "" {
				bucketReq.Description = &desc
			}
			bucket, err := client.OSBucket().Create(ctx, &bucketReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(bucket)
		},
	)
}

func registerObjectStorageBucketPatch(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_patch",
			mcp.WithDescription("Partially update an object storage bucket (only provided fields are changed)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descBucketID)),
			mcp.WithString("description", mcp.Description("New description.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			patchReq := osmodel.PatchedBucketRequest{}
			if desc := mcp.ParseString(req, "description", ""); desc != "" {
				patchReq.Description = &desc
			}
			bucket, err := client.OSBucket().UpdatePartial(ctx, id, &patchReq)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(bucket)
		},
	)
}

func registerObjectStorageBucketDelete(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_delete",
			mcp.WithDescription("Delete an object storage bucket."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description("ID of the object storage bucket to delete.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if err := client.OSBucket().Delete(ctx, id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Object storage bucket deleted successfully."), nil
		},
	)
}

func registerObjectStorageBucketGrow(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_grow",
			mcp.WithDescription("Grow the quota of an object storage bucket. The new quota must be larger than the current quota and at most the product's max_quota_bytes (given in bytes, not MB)."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descBucketID)),
			mcp.WithNumber("quota", mcp.Required(), mcp.Description("New quota in MB (e.g. 20000 for 20 GB), must be larger than the current quota and at most the product's max_quota_bytes (given in bytes, not MB).")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			growReq := osmodel.BucketGrowRequest{
				Quota: mcp.ParseInt(req, "quota", 0),
			}
			if _, err := client.OSBucket().Grow(ctx, &id, &growReq); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Object storage bucket quota grow request accepted."), nil
		},
	)
}

func registerObjectStorageBucketRecoverPolicy(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_bucket_recover_policy",
			mcp.WithDescription("Recover the policy of an object storage bucket, resetting it to its default state."),
			mcp.WithString("id", mcp.Pattern(uuidPattern), mcp.Required(), mcp.Description(descBucketID)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id := mcp.ParseString(req, "id", "")
			if _, err := client.OSBucket().RecoverPolicy(ctx, &id); err != nil {
				return errResult(err)
			}
			return mcp.NewToolResultText("Object storage bucket policy recovery request accepted."), nil
		},
	)
}

func registerObjectStorageStats(s *server.MCPServer, client sdk.Client) {
	s.AddTool(
		mcp.NewTool("eos_object_storage_stats",
			mcp.WithDescription("Get object storage realm statistics including user and bucket counts by status."),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			stats, err := client.ObjectStorageRealmStats(ctx)
			if err != nil {
				return errResult(err)
			}
			return jsonResult(stats)
		},
	)
}
