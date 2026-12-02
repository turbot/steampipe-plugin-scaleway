package scaleway

import (
	"context"

	"github.com/scaleway/scaleway-sdk-go/api/rdb/v1"

	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableScalewayRDBInstance(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:          "scaleway_rdb_instance",
		Description:   "A Database Instance is composed of one or more Nodes, depending of the is_ha_cluster setting.",
		GetMatrixItemFunc: BuildRegionList,
		List: &plugin.ListConfig{
			Hydrate: listRDBInstances,
			KeyColumns: []*plugin.KeyColumn{
				{
					Name:    "name",
					Require: plugin.Optional,
				},
				{
					Name:    "region",
					Require: plugin.Optional,
				},
			},
		},
		Get: &plugin.GetConfig{
			Hydrate:    getRDBInstance,
			KeyColumns: plugin.AllColumns([]string{"id", "region"}),
		},
		Columns: []*plugin.Column{
			{
				Name:        "name",
				Description: "The user-defined name of the instance.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "id",
				Description: "An unique identifier of the instance.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ID"),
			},
			{
				Name:        "status",
				Description: "The current state of the instance.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Status").Transform(transform.ToString),
			},
			{
				Name:        "engine",
				Description: "The database engine of the database.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "created_at",
				Description: "The time when the instance was created.",
				Type:        proto.ColumnType_TIMESTAMP,
			},
			{
				Name:        "is_has_cluster",
				Description: "Indicates whether High-Availability is enabled, or not.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("IsHaCluster"),
			},
			{
				Name:        "high_availability_mode",
				Description: "The High-Availability mode of the instance.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("HighAvailabilityMode").Transform(transform.ToString),
			},
			{
				Name:        "node_type",
				Description: "The node type of the instance.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "backup_schedule",
				Description: "Describes the backup schedule of the instance.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "backup_same_region",
				Description: "True if the automated backups of the instance are stored in its own region rather than in another one.",
				Type:        proto.ColumnType_BOOL,
			},
			{
				Name:        "encryption",
				Description: "Describes the encryption at rest of the instance's volume.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("Encryption"),
			},
			{
				Name:        "endpoint",
				Description: "Describes the endpoint of the instance.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "endpoints",
				Description: "A list of the endpoints of the instance, each on a Private Network or behind a public load balancer.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "init_settings",
				Description: "A list of engine settings to be set at database initialization.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "read_replicas",
				Description: "A list of read replicas of the instance.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "settings",
				Description: "A list of advanced settings of the instance.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "acl_rules",
				Description: "The ACL rules of the instance, i.e. the IP ranges allowed to reach its public endpoint.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     listRDBInstanceACLRules,
				Transform:   transform.FromValue(),
			},
			{
				Name:        "volume",
				Description: "Describes the volume attached with the instance.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "tags",
				Description: "A list of tags associated with the instance.",
				Type:        proto.ColumnType_JSON,
			},

			// Scaleway standard columns
			{
				Name:        "region",
				Description: "Specifies the region where the instance resides.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Region").Transform(transform.ToString),
			},
			{
				Name:        "project",
				Description: "The ID of the project where the instance resides.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ProjectID"),
			},
			{
				Name:        "organization",
				Description: "The ID of the organization where the instance resides.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("OrganizationID"),
			},

			// Steampipe standard columns
			{
				Name:        "title",
				Description: "Title of the resource.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Name"),
			},
		},
	}
}

//// LIST FUNCTION

func listRDBInstances(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	region := d.EqualsQualString("region")

	parseRegionData, err := scw.ParseRegion(region)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_rdb_instance.listRDBInstances", "region_parsing_error", err)
		return nil, err
	}

	quals := d.EqualsQuals
	if quals["region"] != nil && quals["region"].GetStringValue() != region {
		return nil, nil
	}

	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_rdb_instance.listRDBInstances", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway RDB product
	rdbApi := rdb.NewAPI(client)

	req := &rdb.ListInstancesRequest{
		Region: parseRegionData,
		Page:   scw.Int32Ptr(1),
	}
	// Additional filters
	if quals["name"] != nil {
		req.Name = scw.StringPtr(quals["name"].GetStringValue())
	}

	// Retrieve the list of instances
	maxResult := int64(100)

	// Reduce the basic request limit down if the user has only requested a small number of rows
	limit := d.QueryContext.Limit
	if d.QueryContext.Limit != nil {
		if *limit < maxResult {
			maxResult = *limit
		}
	}
	req.PageSize = scw.Uint32Ptr(uint32(maxResult))

	var count int

	for {
		resp, err := rdbApi.ListInstances(req, scw.WithContext(ctx))
		if err != nil {
			plugin.Logger(ctx).Error("scaleway_rdb_instance.listRDBInstances", "query_error", err)
			return nil, err
		}

		for _, instance := range resp.Instances {
			d.StreamListItem(ctx, instance)

			// Increase the resource count by 1
			count++

			// Context can be cancelled due to manual cancellation or the limit has been hit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}

		if resp.TotalCount == uint32(count) {
			break
		}
		req.Page = scw.Int32Ptr(*req.Page + 1)

	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getRDBInstance(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	region := d.EqualsQualString("region")

	parseRegionData, err := scw.ParseRegion(region)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_rdb_instance.getRDBInstance", "region_parsing_error", err)
		return nil, err
	}

	if d.EqualsQuals["region"].GetStringValue() != region {
		return nil, nil
	}

	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_rdb_instance.getRDBInstance", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway RDB product
	rdbApi := rdb.NewAPI(client)

	id := d.EqualsQuals["id"].GetStringValue()
	instanceZone := d.EqualsQuals["zone"].GetStringValue()

	// No inputs
	if id == "" && instanceZone == "" {
		return nil, nil
	}

	data, err := rdbApi.GetInstance(&rdb.GetInstanceRequest{
		InstanceID: id,
		Region:     parseRegionData,
	}, scw.WithContext(ctx))
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_rdb_instance.getRDBInstance", "query_error", err)
		if is404Error(err) {
			return nil, nil
		}
		return nil, err
	}

	return data, nil
}

func listRDBInstanceACLRules(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	instance := h.Item.(*rdb.Instance)

	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_rdb_instance.listRDBInstanceACLRules", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway Database product
	rdbApi := rdb.NewAPI(client)

	req := &rdb.ListInstanceACLRulesRequest{
		Region:     instance.Region,
		InstanceID: instance.ID,
		Page:       scw.Int32Ptr(1),
		PageSize:   scw.Uint32Ptr(100),
	}

	rules := []*rdb.ACLRule{}
	for {
		resp, err := rdbApi.ListInstanceACLRules(req, scw.WithContext(ctx))
		if err != nil {
			plugin.Logger(ctx).Error("scaleway_rdb_instance.listRDBInstanceACLRules", "query_error", err)
			if is404Error(err) {
				return nil, nil
			}
			return nil, err
		}
		rules = append(rules, resp.Rules...)

		// Stop when the last page has been read, or when the API returns an empty
		// page, which would otherwise loop forever if rules went away mid-listing
		if len(resp.Rules) == 0 || uint32(len(rules)) >= resp.TotalCount {
			break
		}
		req.Page = scw.Int32Ptr(*req.Page + 1)
	}

	return rules, nil
}
