package scaleway

import (
	"context"
	"fmt"
	"net/http"

	iam "github.com/scaleway/scaleway-sdk-go/api/iam/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableScalewayIamGroup(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "scaleway_iam_group",
		Description: "Groups gather users and applications of an Organization, to attach IAM policies to them.",
		List: &plugin.ListConfig{
			Hydrate: listIamGroups,
			KeyColumns: []*plugin.KeyColumn{
				{Name: "name", Require: plugin.Optional},
			},
		},
		Get: &plugin.GetConfig{
			Hydrate:    getIamGroup,
			KeyColumns: plugin.SingleColumn("id"),
		},
		Columns: []*plugin.Column{
			{
				Name:        "id",
				Description: "ID of the group.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ID"),
			},
			{
				Name:        "name",
				Description: "Name of the group.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Name"),
			},
			{
				Name:        "description",
				Description: "Description of the group.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Description"),
			},
			{
				Name:        "created_at",
				Description: "The time when the group was created.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("CreatedAt"),
			},
			{
				Name:        "updated_at",
				Description: "The time when the group was last updated.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("UpdatedAt"),
			},
			{
				Name:        "user_ids",
				Description: "IDs of the users attached to the group.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("UserIDs"),
			},
			{
				Name:        "application_ids",
				Description: "IDs of the applications attached to the group.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("ApplicationIDs"),
			},
			{
				Name:        "tags",
				Description: "Tags associated to the group.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("Tags"),
			},
			{
				Name:        "editable",
				Description: "Whether the group is editable.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Editable"),
			},
			{
				Name:        "deletable",
				Description: "Whether the group is deletable.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Deletable"),
			},
			{
				Name:        "managed",
				Description: "Whether the group is managed.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Managed"),
			},
			{
				Name:        "all_users",
				Description: "Whether the group is the special \"All Users\" group, containing all users of the Organization.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("AllUsers"),
			},
			{
				Name:        "all_applications",
				Description: "Whether the group is the special \"All Applications\" group, containing all non-managed applications of the Organization.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("AllApplications"),
			},
			{
				Name:        "srn",
				Description: "The SRN (Scaleway Resource Name) of the group.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Srn"),
			},

			// Scaleway standard columns
			{
				Name:        "organization",
				Description: "The ID of the Organization the group belongs to.",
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

func listIamGroups(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_group.listIamGroups", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway IAM product
	iamApi := iam.NewAPI(client)

	// Get organizationID from config to request IAM API. getSessionConfig sets no default
	// Organization on the client, so an unset organization_id would reach the API as an empty
	// path segment rather than defaulting.
	organizationId := GetConfig(d.Connection).OrganizationID
	if organizationId == nil {
		err := fmt.Errorf("missing organization_id in scaleway.spc")
		plugin.Logger(ctx).Error("scaleway_iam_group.listIamGroups", "query_error", err)
		return nil, err
	}

	req := &iam.ListGroupsRequest{
		Page:           scw.Int32Ptr(1),
		OrganizationID: *organizationId,
	}

	// Push the name down only for a scalar qual: an IN list can reach the plugin unaltered,
	// and GetStringValue() would then return an empty string
	if q := d.EqualsQuals["name"]; q != nil && q.GetListValue() == nil {
		req.Name = scw.StringPtr(q.GetStringValue())
	}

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
		resp, err := iamApi.ListGroups(req, scw.WithContext(ctx))
		if err != nil {
			plugin.Logger(ctx).Error("scaleway_iam_group.listIamGroups", "query_error", err)
			return nil, err
		}

		for _, group := range resp.Groups {
			d.StreamListItem(ctx, group)

			// Increase the resource count by 1
			count++

			// Context can be cancelled due to manual cancellation or the limit has been hit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}

		// Stop on an empty page as well, so the loop cannot spin if the total count is never reached
		if len(resp.Groups) == 0 || resp.TotalCount <= uint32(count) {
			break
		}
		req.Page = scw.Int32Ptr(*req.Page + 1)
	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getIamGroup(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_group.getIamGroup", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway IAM product
	iamApi := iam.NewAPI(client)

	groupId := d.EqualsQualString("id")

	// No inputs
	if groupId == "" {
		return nil, nil
	}

	data, err := iamApi.GetGroup(&iam.GetGroupRequest{
		GroupID: groupId,
	}, scw.WithContext(ctx))
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_group.getIamGroup", "query_error", err)
		// 403 is kept for aggregators across Organizations: a group of another Organization
		// answers a permission error when the get runs on every connection
		if is404Error(err) || isHTTPCodeError(err, http.StatusForbidden) {
			return nil, nil
		}
		return nil, err
	}

	// An API key belongs to a single Organization, so ignore a group of any other Organization.
	// Checked after the call because the group's Organization is unknown before.
	configOrganizationId := GetConfig(d.Connection).OrganizationID
	if configOrganizationId != nil && *configOrganizationId != data.OrganizationID {
		return nil, nil
	}

	return data, nil
}
