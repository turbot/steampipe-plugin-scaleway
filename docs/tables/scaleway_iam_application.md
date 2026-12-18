---
title: "Steampipe Table: scaleway_iam_application - Query Scaleway IAM Applications using SQL"
description: "Allows users to query Scaleway IAM Applications, the non-human identities that own API keys, with their key count, tags and management status."
---

# Table: scaleway_iam_application - Query Scaleway IAM Applications using SQL

A Scaleway IAM application is a non-human identity, typically used by a program or a pipeline. It owns API keys and receives permissions through IAM policies.

## Table Usage Guide

The `scaleway_iam_application` table provides insights into the IAM applications of a Scaleway Organization. As a security analyst, use it to find unused applications, review which applications hold API keys, or spot applications that have not been maintained for a long time. Join it with `scaleway_iam_api_key` to inspect the keys of each application.

**Important Notes**
- List queries require the `organization_id` config argument and fail without it, unless you query by `id`.
- The `name` and `editable` columns are optional key columns: they are passed to the API when used in the `where` clause.
- The `name` filter is an exact, case-sensitive match.

## Examples

### Basic info
Explore the applications of your Organization with their creation date and number of API keys.

```sql+postgres
select
  id,
  name,
  created_at,
  nb_api_keys
from
  scaleway_iam_application;
```

```sql+sqlite
select
  id,
  name,
  created_at,
  nb_api_keys
from
  scaleway_iam_application;
```

### List applications without API keys
Find applications that own no API key, which are likely unused and candidates for removal. Applications managed by Scaleway are excluded.

```sql+postgres
select
  id,
  name,
  created_at,
  updated_at
from
  scaleway_iam_application
where
  nb_api_keys = 0
  and not managed;
```

```sql+sqlite
select
  id,
  name,
  created_at,
  updated_at
from
  scaleway_iam_application
where
  nb_api_keys = 0
  and not managed;
```

### List applications with their API keys
Review the API keys held by each application, including their expiration date.

```sql+postgres
select
  a.name as application,
  k.access_key,
  k.created_at,
  k.expires_at
from
  scaleway_iam_application as a
  join scaleway_iam_api_key as k on k.application_id = a.id;
```

```sql+sqlite
select
  a.name as application,
  k.access_key,
  k.created_at,
  k.expires_at
from
  scaleway_iam_application as a
  join scaleway_iam_api_key as k on k.application_id = a.id;
```

### List applications not managed by Scaleway
Identify the applications created by your own teams, as opposed to the ones managed by Scaleway.

```sql+postgres
select
  id,
  name,
  description,
  nb_api_keys
from
  scaleway_iam_application
where
  not managed;
```

```sql+sqlite
select
  id,
  name,
  description,
  nb_api_keys
from
  scaleway_iam_application
where
  not managed;
```

### List applications not updated for more than a year
Find applications that have not been modified for a long time and may need a review.

```sql+postgres
select
  id,
  name,
  updated_at,
  nb_api_keys
from
  scaleway_iam_application
where
  updated_at < now() - interval '365 days';
```

```sql+sqlite
select
  id,
  name,
  updated_at,
  nb_api_keys
from
  scaleway_iam_application
where
  updated_at < datetime('now', '-365 days');
```
