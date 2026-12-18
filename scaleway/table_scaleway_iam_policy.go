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

func tableScalewayIamPolicy(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "scaleway_iam_policy",
		Description: "IAM policies define the permissions granted to a user, group or application, or stay unattached when they have no principal.",
		List: &plugin.ListConfig{
			Hydrate: listIamPolicies,
			KeyColumns: []*plugin.KeyColumn{
				{Name: "user_id", Require: plugin.Optional},
				{Name: "group_id", Require: plugin.Optional},
				{Name: "application_id", Require: plugin.Optional},
				{Name: "editable", Require: plugin.Optional},
				{Name: "no_principal", Require: plugin.Optional},
				{Name: "name", Require: plugin.Optional},
			},
		},
		Get: &plugin.GetConfig{
			Hydrate:    getIamPolicy,
			KeyColumns: plugin.SingleColumn("id"),
		},
		Columns: []*plugin.Column{
			{
				Name:        "id",
				Description: "ID of the policy.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ID"),
			},
			{
				Name:        "name",
				Description: "Name of the policy.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Name"),
			},
			{
				Name:        "description",
				Description: "Description of the policy.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Description"),
			},
			{
				Name:        "created_at",
				Description: "The time when the policy was created.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("CreatedAt"),
			},
			{
				Name:        "updated_at",
				Description: "The time when the policy was last updated.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("UpdatedAt"),
			},
			{
				Name:        "editable",
				Description: "Whether the policy is editable.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Editable"),
			},
			{
				Name:        "deletable",
				Description: "Whether the policy is deletable.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Deletable"),
			},
			{
				Name:        "managed",
				Description: "Whether the policy is managed by Scaleway.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Managed"),
			},
			{
				Name:        "nb_rules",
				Description: "Number of rules of the policy.",
				Type:        proto.ColumnType_INT,
				Transform:   transform.FromField("NbRules"),
			},
			{
				Name:        "nb_scopes",
				Description: "Number of scopes of the policy.",
				Type:        proto.ColumnType_INT,
				Transform:   transform.FromField("NbScopes"),
			},
			{
				Name:        "nb_permission_sets",
				Description: "Number of permission sets of the policy.",
				Type:        proto.ColumnType_INT,
				Transform:   transform.FromField("NbPermissionSets"),
			},
			{
				Name:        "tags",
				Description: "Tags associated with the policy.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("Tags"),
			},
			{
				Name:        "user_id",
				Description: "ID of the user the policy is attributed to.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("UserID"),
			},
			{
				Name:        "group_id",
				Description: "ID of the group the policy is attributed to.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("GroupID"),
			},
			{
				Name:        "application_id",
				Description: "ID of the application the policy is attributed to.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ApplicationID"),
			},
			{
				Name:        "no_principal",
				Description: "Whether the policy is attributed to no principal.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("NoPrincipal").Transform(noPrincipalValue),
			},
			{
				Name:        "srn",
				Description: "The SRN of the policy.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Srn"),
			},
			{
				Name:        "rules",
				Description: "Rules of the policy, with their permission sets and scope.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     listIamPolicyRules,
				Transform:   transform.FromValue(),
			},

			// Scaleway standard columns
			{
				Name:        "organization",
				Description: "The ID of the organization the policy belongs to.",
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

func listIamPolicies(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_policy.listIamPolicies", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway IAM product
	iamApi := iam.NewAPI(client)

	req := &iam.ListPoliciesRequest{
		Page: scw.Int32Ptr(1),
	}

	// Get organizationID from config to request IAM API. getSessionConfig sets no default
	// Organization on the client, so an unset organization_id would reach the API as an empty
	// value and be rejected.
	organizationId := GetConfig(d.Connection).OrganizationID
	if organizationId == nil {
		err := fmt.Errorf("missing organization_id in scaleway.spc")
		plugin.Logger(ctx).Error("scaleway_iam_policy.listIamPolicies", "query_error", err)
		return nil, err
	}
	req.OrganizationID = *organizationId

	// Push the optional quals down to the API. The SDK passes quals unaltered when several
	// optional quals hold a list value (IN), so only scalar quals are pushed: Postgres filters
	// the others.
	quals := d.EqualsQuals
	if isScalarQual(quals["user_id"]) {
		req.UserIDs = []string{quals["user_id"].GetStringValue()}
	}
	if isScalarQual(quals["group_id"]) {
		req.GroupIDs = []string{quals["group_id"].GetStringValue()}
	}
	if isScalarQual(quals["application_id"]) {
		req.ApplicationIDs = []string{quals["application_id"].GetStringValue()}
	}
	if isScalarQual(quals["editable"]) {
		req.Editable = scw.BoolPtr(quals["editable"].GetBoolValue())
	}
	if isScalarQual(quals["no_principal"]) {
		req.NoPrincipal = scw.BoolPtr(quals["no_principal"].GetBoolValue())
	}
	if isScalarQual(quals["name"]) {
		req.PolicyName = scw.StringPtr(quals["name"].GetStringValue())
	}

	// Retrieve the list of policies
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
		resp, err := iamApi.ListPolicies(req, scw.WithContext(ctx))
		if err != nil {
			plugin.Logger(ctx).Error("scaleway_iam_policy.listIamPolicies", "query_error", err)
			return nil, err
		}

		for _, policy := range resp.Policies {
			d.StreamListItem(ctx, policy)

			// Increase the resource count by 1
			count++

			// Context can be cancelled due to manual cancellation or the limit has been hit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}

		// Stop on an empty page too, so the loop cannot spin forever
		if len(resp.Policies) == 0 || resp.TotalCount <= uint32(count) {
			break
		}
		req.Page = scw.Int32Ptr(*req.Page + 1)
	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getIamPolicy(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_policy.getIamPolicy", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway IAM product
	iamApi := iam.NewAPI(client)

	policyId := d.EqualsQualString("id")

	// No inputs
	if policyId == "" {
		return nil, nil
	}

	data, err := iamApi.GetPolicy(&iam.GetPolicyRequest{
		PolicyID: policyId,
	}, scw.WithContext(ctx))
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_policy.getIamPolicy", "query_error", err)
		// 403 is kept for aggregators across organizations: a policy of another organization
		// answers 403 there.
		if is404Error(err) || isHTTPCodeError(err, http.StatusForbidden) {
			return nil, nil
		}
		return nil, err
	}

	// An API key belongs to a single Organization. The organization of a policy is unknown before
	// the call, so skip the policies of any other Organization afterwards.
	configOrganizationId := GetConfig(d.Connection).OrganizationID
	if configOrganizationId != nil && *configOrganizationId != data.OrganizationID {
		return nil, nil
	}

	return data, nil
}

func listIamPolicyRules(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	policy := h.Item.(*iam.Policy)

	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_iam_policy.listIamPolicyRules", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway IAM product
	iamApi := iam.NewAPI(client)

	req := &iam.ListRulesRequest{
		PolicyID: policy.ID,
		Page:     scw.Int32Ptr(1),
		PageSize: scw.Uint32Ptr(100),
	}

	rules := []*iam.Rule{}

	for {
		resp, err := iamApi.ListRules(req, scw.WithContext(ctx))
		if err != nil {
			plugin.Logger(ctx).Error("scaleway_iam_policy.listIamPolicyRules", "query_error", err)
			if is404Error(err) || isHTTPCodeError(err, http.StatusForbidden) {
				return nil, nil
			}
			return nil, err
		}

		rules = append(rules, resp.Rules...)

		// Stop on an empty page too, so the loop cannot spin forever
		if len(resp.Rules) == 0 || resp.TotalCount <= uint32(len(rules)) {
			break
		}
		req.Page = scw.Int32Ptr(*req.Page + 1)
	}

	return rules, nil
}

//// TRANSFORM FUNCTIONS

// isScalarQual returns true when the qual is set with a single value rather than a list (IN).
func isScalarQual(q *proto.QualValue) bool {
	return q != nil && q.GetListValue() == nil
}

// noPrincipalValue returns false when the API omits no_principal, which it does for policies
// attributed to a user, group or application. This keeps the column consistent with the
// no_principal qual pushed to the API.
func noPrincipalValue(_ context.Context, d *transform.TransformData) (interface{}, error) {
	if value, ok := d.Value.(*bool); ok && value != nil {
		return *value, nil
	}
	return false, nil
}
