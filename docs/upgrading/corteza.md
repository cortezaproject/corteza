---
title: Upgrading from Corteza
description: Move a Corteza installation to @Human by swapping the image on the same database, and what changes when you do.
---

# Upgrading from Corteza

@Human is built on Corteza and runs on an existing Corteza database. You
upgrade by pointing your Docker Compose file at the @Human image; @Human
upgrades the database the first time it starts.

## Before you start

- Corteza **2026.9.x**, or **2024.9.x**, on **PostgreSQL**. Other Corteza
  versions are not supported, and neither is a Corteza on MySQL, SQL Server or
  SQLite: @Human runs on PostgreSQL only (see
  [Database and server](/get-started/quickstart#database-and-server)).
- One server on that database. If several Corteza servers share it, stop them
  all and start a single @Human server in their place.
- A backup of the database and of the volume mounted at `/data`, which holds
  uploaded files:

  ```sh
  docker compose stop server
  docker compose exec db pg_dump -U corteza -Fc corteza > corteza.dump
  cp -a ./data/server ./data/server.backup
  ```

  Use your own service, user and database names.

## Switch the image

Change the image of the server service and keep everything else: the
database settings, the `/data` volume and `AUTH_JWT_SECRET`.

```yaml
services:
  server:
    image: planetcrust/human:latest # was cortezaproject/corteza:2024.9
```

The image keeps its files under `/human` rather than `/corteza`. If you mount
anything into `/corteza/…`, such as your own provisioning files, mount it under
`/human/…` instead.

Then start it with `docker compose up -d server`.

## Settings that changed

| Corteza                    | @Human                                                                          |
| -------------------------- | ------------------------------------------------------------------------------- |
| `DISCOVERY_CORTEZA_DOMAIN` | `DISCOVERY_HUMAN_DOMAIN`. The old name is still read when the new one is unset. |
| `HTTP_WEBAPP_LIST`         | Removed: @Human serves one webapp. The setting is ignored.                      |

### Showing the webapp inside another site

@Human lets only its own address show the webapp or its sign-in pages inside
a frame. If another site of yours embeds either (an intranet portal, for
example), list that site in
[`HTTP_WEBAPP_FRAME_ANCESTORS`](/reference/environment#HTTP_WEBAPP_FRAME_ANCESTORS),
or the frame stays empty:

```yaml
HTTP_WEBAPP_FRAME_ANCESTORS: https://portal.example.com
```

### HTTPS

@Human does not send a `Strict-Transport-Security` header. Set it on the
proxy or load balancer that terminates HTTPS in front of @Human, once every
address on the domain is served over HTTPS.

## What happens on first boot

- @Human adds the tables and columns it needs. Nothing is dropped: records,
  files, settings, passwords, roles and workflows stay as they were, and so do
  the permissions you set, apart from the change below.
- It adds its own roles, such as Administrator, Owner and Project member, with
  their permissions, the applications on its home screen, and the
  `human-webapp` sign-in client.
- **Logged-in users no longer read compose data by default.** Corteza lets
  every logged-in user read every namespace, module, record, page and chart
  through the Authenticated role. @Human denies those permissions to that role,
  so access comes from the roles you grant it to. Before you let users in,
  allow these operations to the roles that need them, under **Admin Area →
  Compose → Permissions** (see the
  [permissions reference](/reference/permissions/)):
  - `namespaces.search` on Compose;
  - `read` on namespaces, modules, records, pages, page layouts and charts;
  - `records.search` on modules;
  - `record.value.read` on module fields.

  A user whose roles allow reading a module but not its fields sees its
  records without values.

- **Corteza's Reporter is removed.** @Human has no reports and no API for
  them, so the upgrade deletes them: the reports table and every report in
  it, the permissions on reports and the **Create report** and **List
  reports** permissions, report translations, and the Reporter application.
  Before you upgrade, rebuild any report you still need as charts on a page.
  A YAML file or bundle that still holds
  `reports` is refused on import, with a message naming the key to remove.
- Corteza's Privacy and Jitsi applications are disabled and unlisted, because
  @Human does not serve them. If you serve Jitsi elsewhere, enable it again
  under **Admin Area → System → Applications**; it stays enabled. The Privacy
  application cannot be used with @Human, which has no API for it.
- **Data sensitivity levels and data privacy requests are no longer
  supported.** Their tables and rows stay in the database, untouched, but
  @Human does not read them:
  - A sensitivity level set on a connection, module or field is ignored, so
    @Human no longer stops a module from being stored on a connection with a
    lower level. Before you upgrade, check that no sensitive module relies on
    that check.
  - Privacy requests and their comments, and the Data Privacy Officer role's
    access to them, are kept for your records only. @Human has no screen or
    API for them. GDPR Art. 12(3) gives one month to answer a request, so
    before you upgrade, close or export the open ones, and re-file any still
    running as a **Privacy request** in the project's **Manage** stage.
  - The usage disclosure written on a module or field stays in its stored
    configuration but is no longer read or returned. Record what the data is
    used for as the purpose of an entry in the project's **Policies and Risk
    → Sensitive Data Registry**.

## Check that it worked

1. Run `docker compose logs server` and look for lines with
   `"level":"error"`.
2. Sign in as an administrator, open a namespace, and open a record with an
   uploaded file.
3. Sign in as a user without administrator rights and check that they see the
   namespaces and records they should.

## Roll back

Stop @Human, restore the database and the `/data` volume from your backup, and
switch the image back. Corteza also starts on the upgraded database without a
restore, but it then keeps @Human's roles, permissions and applications,
including the denied default read access.

If you set `CREDENTIALS_ENCRYPTION_KEY`, Corteza cannot read the credentials
@Human encrypted, such as external sign-in links, two-factor secrets and
connection tokens. Before switching back without a restore, start @Human once
with the key moved to `CREDENTIALS_ENCRYPTION_KEY_PREVIOUS` and
`CREDENTIALS_ENCRYPTION_KEY` unset; see
[Stored credentials](/platform/administration#stored-credentials).

## Corredor

Corredor runs automation scripts. Your scripts need no changes: the script API,
the events scripts bind to and every `CORREDOR_*` environment variable keep
their Corteza names and defaults. What changes is the container around them.

### 1. Switch the image

Replace `cortezaproject/corteza-server-corredor` with
`planetcrust/human-corredor`. Keep the service named `corredor`: the @Human
server looks for it at `corredor:80`, as Corteza did.

### 2. Point Corredor at the @Human server

The Corredor image expects the @Human server to be the `human` service in the
same Compose file. Corteza named it `server`. Either rename the service to
`human`, or keep `server` and set this on the `corredor` service:

```yaml
CORREDOR_EXEC_CSERVERS_API_BASEURL_TEMPLATE: http://server/api/{service}
```

Without one of the two, scripts cannot call the API.

### 3. Mount your scripts

Mount the folder that holds your extensions at `/corredor/usr`. Corredor loads
every extension in it, each with its scripts under `server-scripts/` and
`client-scripts/`:

```txt
scripts/
  my-extension/
    server-scripts/
    client-scripts/
```

You no longer need to list the extension in `CORREDOR_EXT_SEARCH_PATHS`, so
you can remove that line from your `.env`. If you keep it, it still works: it
replaces the default search path.

When an extension has a `package.json`, Corredor installs its dependencies
with npm as it starts, and again whenever the file changes. npm does not read
`yarn.lock`, so versions resolve from the ranges in `package.json`. Pin exact
versions there, or add a `package-lock.json`, if you need the ones your
`yarn.lock` holds.

### 4. Move client scripts for other webapps

Corteza had a separate webapp for each area. @Human has one, and it loads
client scripts only from these folders under `client-scripts/`:

| Folder     | Holds scripts for                               |
| ---------- | ----------------------------------------------- |
| `compose/` | Namespaces, pages and records                   |
| `admin/`   | The Admin Area                                  |
| `unify/`   | Scripts that belong to no single part of @Human |

Scripts in any other folder, such as one written for Corteza's workflow
webapp, are not loaded. Move them into one of the three.

### 5. Enable Corredor on the server

Set `CORREDOR_ENABLED=true` on the @Human server, as in Corteza.

### Example

The `corredor` service and the setting it needs on the server, with your
scripts in a `scripts` folder next to `docker-compose.yml`:

```yaml
services:
  human:
    image: planetcrust/human:latest
    environment:
      CORREDOR_ENABLED: 'true'
      # … your other settings

  corredor:
    image: planetcrust/human-corredor:latest
    restart: unless-stopped
    environment:
      CORREDOR_EXEC_CTX_FRONTEND_BASEURL: https://your-human-domain.example
    volumes:
      - ./scripts:/corredor/usr
```

### Check that it worked

Run `docker compose restart corredor`, then `docker compose logs corredor`.
Corredor logs a `processed` line for server scripts and one for client
scripts. Each gives `valid` and `total` counts. When a script fails to parse,
the two counts differ.
