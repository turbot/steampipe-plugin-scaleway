---
title: "Steampipe Table: scaleway_iam_group - Query Scaleway IAM Groups using SQL"
description: "Allows users to query Scaleway Identity and Access Management (IAM) Groups, providing insights into group membership, special groups and group metadata."
---

# Table: scaleway_iam_group - Query Scaleway IAM Groups using SQL

A Scaleway IAM group gathers users and applications of an Organization. IAM policies attached to a group apply to all its members, which makes group membership the main lever to review who can do what.

## Table Usage Guide

The `scaleway_iam_group` table provides insights into the IAM groups of a Scaleway Organization. As a security analyst, use it to find empty groups, check which groups contain every user, list the groups a given user belongs to, or join it with `scaleway_iam_user` to list the members of each group.

**Important Notes**
- List queries require the `organization_id` config argument and fail without it, unless you query by `id`.
- You can use the optional `name` column as a qualifier to filter the groups by name in the API call. The match is exact and case-sensitive.
- Members of groups with `all_users` or `all_applications` set to true are not listed in `user_ids` or `application_ids`.

## Examples

### Basic info
Explore the groups of your Organization and their creation dates.

```sql+postgres
select
  id,
  name,
  description,
  created_at,
  updated_at
from
  scaleway_iam_group;
```

```sql+sqlite
select
  id,
  name,
  description,
  created_at,
  updated_at
from
  scaleway_iam_group;
```

### List empty groups
Identify groups with neither users nor applications, which can usually be cleaned up.

```sql+postgres
select
  id,
  name,
  created_at
from
  scaleway_iam_group
where
  jsonb_array_length(user_ids) = 0
  and jsonb_array_length(application_ids) = 0
  and not all_users
  and not all_applications;
```

```sql+sqlite
select
  id,
  name,
  created_at
from
  scaleway_iam_group
where
  json_array_length(user_ids) = 0
  and json_array_length(application_ids) = 0
  and not all_users
  and not all_applications;
```

### List groups containing all users
Find the groups that grant their policies to every user of the Organization, to review how broad their permissions are.

```sql+postgres
select
  id,
  name,
  managed,
  editable
from
  scaleway_iam_group
where
  all_users;
```

```sql+sqlite
select
  id,
  name,
  managed,
  editable
from
  scaleway_iam_group
where
  all_users;
```

### List the groups a given user belongs to
Check the groups of a user, for example during an access review or an offboarding. Groups with `all_users` set are not included, as their members are not listed in `user_ids`.

```sql+postgres
select
  g.id,
  g.name
from
  scaleway_iam_group as g
  join scaleway_iam_user as u on g.user_ids ? u.id
where
  u.email = 'jane.doe@example.com';
```

```sql+sqlite
select
  g.id,
  g.name
from
  scaleway_iam_group as g,
  json_each(g.user_ids) as m
  join scaleway_iam_user as u on m.value = u.id
where
  u.email = 'jane.doe@example.com';
```

### List the member emails of each group
Join groups with users to see who is a member of each group.

```sql+postgres
select
  g.name as group_name,
  u.email
from
  scaleway_iam_group as g,
  jsonb_array_elements_text(g.user_ids) as m(user_id)
  join scaleway_iam_user as u on u.id = m.user_id
order by
  g.name,
  u.email;
```

```sql+sqlite
select
  g.name as group_name,
  u.email
from
  scaleway_iam_group as g,
  json_each(g.user_ids) as m
  join scaleway_iam_user as u on u.id = m.value
order by
  g.name,
  u.email;
```

### List groups that are not managed and have applications attached
Review the custom groups that give permissions to applications.

```sql+postgres
select
  id,
  name,
  jsonb_array_length(application_ids) as application_count
from
  scaleway_iam_group
where
  not managed
  and jsonb_array_length(application_ids) > 0;
```

```sql+sqlite
select
  id,
  name,
  json_array_length(application_ids) as application_count
from
  scaleway_iam_group
where
  not managed
  and json_array_length(application_ids) > 0;
```
