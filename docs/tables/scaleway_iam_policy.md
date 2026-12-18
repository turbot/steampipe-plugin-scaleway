---
title: "Steampipe Table: scaleway_iam_policy - Query Scaleway IAM Policies using SQL"
description: "Allows users to query Scaleway IAM policies, providing insights into who is granted which permission sets and over which scope."
---

# Table: scaleway_iam_policy - Query Scaleway IAM Policies using SQL

A Scaleway IAM policy grants permissions to a principal (a user, a group or an application) through a set of rules. Each rule binds permission sets to a scope: an Organization, or a list of Projects. A policy can also have no principal.

## Table Usage Guide

The `scaleway_iam_policy` table provides insights into the IAM policies of a Scaleway Organization. As a security analyst, use it to audit who holds which permissions, find policies that are attached to no one, or spot overly broad permission sets granted Organization-wide.

**Important Notes**
- List queries require the `organization_id` config argument and fail without it, unless you query by `id`.
- The `rules` column is hydrated with one extra API call per policy, so only select it when you need it.
- The `user_id`, `group_id`, `application_id`, `editable`, `no_principal` and `name` columns can be used as optional quals to filter policies on the API side. The `name` qual is an exact, case-sensitive match.
- The API omits `no_principal` for policies attributed to a principal: the column is `false` for those policies.

## Examples

### Basic info
Explore the policies of your Organization and the principal each one is attributed to.

```sql+postgres
select
  id,
  name,
  user_id,
  group_id,
  application_id,
  no_principal,
  created_at
from
  scaleway_iam_policy;
```

```sql+sqlite
select
  id,
  name,
  user_id,
  group_id,
  application_id,
  no_principal,
  created_at
from
  scaleway_iam_policy;
```

### Count policies by principal type
Understand how policies are spread between users, groups, applications and unattached policies.

```sql+postgres
select
  case
    when user_id is not null then 'user'
    when group_id is not null then 'group'
    when application_id is not null then 'application'
    else 'no principal'
  end as principal_type,
  count(*) as policy_count
from
  scaleway_iam_policy
group by
  principal_type;
```

```sql+sqlite
select
  case
    when user_id is not null then 'user'
    when group_id is not null then 'group'
    when application_id is not null then 'application'
    else 'no principal'
  end as principal_type,
  count(*) as policy_count
from
  scaleway_iam_policy
group by
  principal_type;
```

### Policies without principal
Identify policies that are attributed to no user, group or application, to find leftovers that grant nothing.

```sql+postgres
select
  id,
  name,
  nb_rules,
  updated_at
from
  scaleway_iam_policy
where
  no_principal;
```

```sql+sqlite
select
  id,
  name,
  nb_rules,
  updated_at
from
  scaleway_iam_policy
where
  no_principal;
```

### Policies attached to a given user
List the policies that grant permissions directly to a specific user.

```sql+postgres
select
  id,
  name,
  nb_permission_sets,
  editable
from
  scaleway_iam_policy
where
  user_id = '11111111-2222-3333-4444-555555555555';
```

```sql+sqlite
select
  id,
  name,
  nb_permission_sets,
  editable
from
  scaleway_iam_policy
where
  user_id = '11111111-2222-3333-4444-555555555555';
```

### Policies granting a `*FullAccess` permission set Organization-wide
Find policies with a rule scoped to the whole Organization that binds a permission set ending with `FullAccess`.

```sql+postgres
select distinct
  p.id,
  p.name,
  p.user_id,
  p.group_id,
  p.application_id,
  ps.value as permission_set
from
  scaleway_iam_policy as p,
  jsonb_array_elements(p.rules) as r,
  jsonb_array_elements_text(r -> 'permission_set_names') as ps(value)
where
  r ->> 'permission_sets_scope_type' = 'organization'
  and ps.value like '%FullAccess';
```

```sql+sqlite
select distinct
  p.id,
  p.name,
  p.user_id,
  p.group_id,
  p.application_id,
  ps.value as permission_set
from
  scaleway_iam_policy as p,
  json_each(p.rules) as r,
  json_each(json_extract(r.value, '$.permission_set_names')) as ps
where
  json_extract(r.value, '$.permission_sets_scope_type') = 'organization'
  and ps.value glob '*FullAccess';
```

### Editable policies attributed to a group
Review the custom policies of groups, which are the ones an administrator can still change.

```sql+postgres
select
  id,
  name,
  group_id,
  nb_rules,
  updated_at
from
  scaleway_iam_policy
where
  editable
  and group_id is not null;
```

```sql+sqlite
select
  id,
  name,
  group_id,
  nb_rules,
  updated_at
from
  scaleway_iam_policy
where
  editable
  and group_id is not null;
```
