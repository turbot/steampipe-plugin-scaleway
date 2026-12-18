package scaleway

import (
	"context"
	"fmt"

	iam "github.com/scaleway/scaleway-sdk-go/api/iam/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableScalewayIamApplication(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "scaleway_iam_application",
		Description: "An application is a non-human IAM identity that owns API keys and is granted permissions through policies.",
		List: &plugin.ListConfig{
			Hydrate: listIamApplications,
			KeyColumns: []*plugin.KeyColumn{
				{
					Name:    "name",
					Require: plugin.Optional,
				},
				{
					Name:    "editable",
					Require: plugin.Optional,
				},
			},
		},
		Get: &plugin.GetConfig{
			Hydrate:    getIamApplication,
			KeyColumns: plugin.SingleColumn("id"),
		},
		Columns: []*plugin.Column{
			{
				Name:        "id",
				Description: "The ID of the application.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ID"),
			},
			{
				Name:        "name",
				Description: "The name of the application.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Name"),
			},
			{
				Name:        "description",
				Description: "The description of the application.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Description"),
			},
			{
				Name:        "created_at",
				Description: "The date and time when the application was created.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("CreatedAt"),
			},
			{
				Name:        "updated_at",
				Description: "The date and time of the last update of the application.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("UpdatedAt"),
			},
			{
				Name:        "editable",
				Description: "Whether the application can be edited.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Editable"),
			},
			{
				Name:        "deletable",
				Description: "Whether the application can be deleted.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Deletable"),
			},
			{
				Name:        "managed",
				Description: "Whether the application is managed by Scaleway.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Managed"),
			},
			{
				Name:        "nb_api_keys",
				Description: "The number of API keys attributed to the application.",
				Type:        proto.ColumnType_INT,
				Transform:   transform.FromField("NbAPIKeys"),
			},
			{
				Name:        "tags",
				Description: "A list of tags associated with the application.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("Tags"),
			},
			{
				Name:        "srn",
				Description: "The Scaleway Resource Name (SRN) of the application.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Srn"),
			},

			// Scaleway standard columns
			{
				Name:        "organization",
				Description: "The ID of the organization the application belongs to.",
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

func listIamApplications(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_application.listIamApplications", "connection_error", err)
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
		plugin.Logger(ctx).Error("scaleway_iam_application.listIamApplications", "query_error", err)
		return nil, err
	}

	req := &iam.ListApplicationsRequest{
		OrganizationID: *organizationId,
		Page:           scw.Int32Ptr(1),
	}

	// The SDK passes the quals unaltered when several optional quals have a list value
	// (e.g. IN), so only push down scalar values
	if q := d.EqualsQuals["name"]; q != nil && q.GetListValue() == nil {
		req.Name = scw.StringPtr(q.GetStringValue())
	}
	if q := d.EqualsQuals["editable"]; q != nil && q.GetListValue() == nil {
		req.Editable = scw.BoolPtr(q.GetBoolValue())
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
		resp, err := iamApi.ListApplications(req, scw.WithContext(ctx))
		if err != nil {
			plugin.Logger(ctx).Error("scaleway_iam_application.listIamApplications", "query_error", err)
			return nil, err
		}

		for _, application := range resp.Applications {
			d.StreamListItem(ctx, application)

			// Increase the resource count by 1
			count++

			// Context can be cancelled due to manual cancellation or the limit has been hit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}

		// Stop on an empty page or when every application has been read
		if len(resp.Applications) == 0 || resp.TotalCount <= uint32(count) {
			break
		}
		req.Page = scw.Int32Ptr(*req.Page + 1)
	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getIamApplication(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	applicationId := d.EqualsQualString("id")

	// No inputs
	if applicationId == "" {
		return nil, nil
	}

	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_application.getIamApplication", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway IAM product
	iamApi := iam.NewAPI(client)

	data, err := iamApi.GetApplication(&iam.GetApplicationRequest{
		ApplicationID: applicationId,
	}, scw.WithContext(ctx))
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_application.getIamApplication", "query_error", err)
		// 403 is kept for aggregators across organizations: the get runs on every
		// connection, and an application from another organization answers a permission error
		if is404Error(err) || isHTTPCodeError(err, 403) {
			return nil, nil
		}
		return nil, err
	}

	// The organization is unknown before the call, so skip applications of another organization
	configOrganizationId := GetConfig(d.Connection).OrganizationID
	if configOrganizationId != nil && *configOrganizationId != data.OrganizationID {
		return nil, nil
	}

	return data, nil
}
