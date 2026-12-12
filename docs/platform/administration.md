---
title: Administration
description: The Admin Area — people, roles and the permission model, the application registry, LLM providers, connections, email, templates and the event log.
---

<script setup>
import PermissionOrder from '../.vitepress/theme/components/diagrams/PermissionOrder.vue'
</script>

# Administration

The **Admin Area** is where an instance is configured as a whole: who can sign
in, what they may do, which applications they see, which models and external
services @Human can reach, and what has happened. You find it under **Admin
Area** in the menu.

The Admin Area's sidebar is grouped into **System**, **Compose**,
**Automation**, **Federation** (only when [federation](./federation) is
enabled) and **User interface**. Each person sees only the entries their permissions reach, so an
administrator with a narrow role sees a short menu.

## People

### Users

A **user** is an account that can sign in. Administrators manage its identity
(name, email, handle), its credentials, the roles it is a member of, and its
lifecycle: a user can be suspended, which blocks sign-in without deleting
anything, or deleted and later restored.

The first account to sign up on a new instance gets every administrative role.

### Roles

A **role** is what permissions are granted to. Users are members of roles, and
a user's permissions are the combination of the rules on all of their roles.
Roles can be archived or deleted; the rules of an inactive role stop applying
and come back if it is restored.

Some roles are not assigned by hand:

- **Context roles** apply to a user only in relation to a particular resource.
  @Human ships with **Owner**, **Creator**, **Updater** and **Deleter**, which
  apply to the user who owns, created, last updated or deleted a record,
  and **Agent Creator**, which applies to the agent that created a resource.
  They let you say, for example, "people may edit the records they own".
- **Automatic roles** are given to every signed-in user, or to every anonymous
  visitor. Which roles these are is set by
  [`RBAC_AUTHENTICATED_ROLES`](/reference/environment#RBAC_AUTHENTICATED_ROLES)
  and [`RBAC_ANONYMOUS_ROLES`](/reference/environment#RBAC_ANONYMOUS_ROLES).
  The **Anonymous** role's rules decide what a caller who is not signed in may
  do, such as an integration gateway route and the workflow it runs; such a
  caller holds no other role and belongs to no user group.
- **Bypass roles** skip permission checks entirely: their members may do
  anything. They are set by
  [`RBAC_BYPASS_ROLES`](/reference/environment#RBAC_BYPASS_ROLES).

A role outside a project can be moved to another instance with **Export** in
its menu or on its screen, and **Import** on **Roles**. The file holds the
role and its permission rules, without its members; built-in roles are never
exported. See [Moving a namespace to another instance](./namespaces.md#exporting-one-thing).

### User groups

**User groups** arrange users in a hierarchy, with every user in exactly one
group. Groups are used to organise people and to scope things to them, and a
group can carry roles, which then apply to its members and to the members of
every group above it. Roles that come through a group only add access, and
only ordinary roles count: an archived or deleted role, a context role or a
bypass role held by a group gives nothing.

## The permission model

<Screenshot name="permissions" alt="The permissions grid, with roles as columns and operations as rows" />

A **permission** is one operation on one kind of resource, such as _read_ on a
module or _execute_ on a TAQ. Each role can have a rule for each operation:

| Rule        | Means                                                   |
| ----------- | ------------------------------------------------------- |
| **Allow**   | Members of the role may do it.                          |
| **Deny**    | Members of the role may not do it.                      |
| **Inherit** | No rule; the decision is left to other rules and roles. |

A rule can apply to every resource of a kind (every module) or to one resource
(this module). When @Human checks an operation, it decides like this:

<PermissionOrder />

Permissions are edited as a grid of roles against operations, where clicking a
cell cycles it through allow, deny and inherit. There is one grid per
component: **Admin Area → System → Permissions**, and the **Permissions**
entries under **Compose** and **Automation**. Most resources also have their
own permissions button, for rules that apply to that resource alone. The grid
can also evaluate permissions for a user or a combination of roles, to see
what they would actually be allowed to do. Clicking an evaluated cell shows
what decided it: the roles that were weighed, the rule that counted for each,
the user's groups, and the verdict.

Everything in @Human is checked this way, including what TAQs and agents do:
they act as a user and get that user's permissions. The
[permissions reference](/reference/permissions/) lists every operation.

## Applications

**Applications** is the registry behind the menu on the home screen: each entry
has a name, a logo, a URL, and settings for whether it is **Enabled** and
**Listed**. See [Home and apps](./home#applications).

**Export** in an application's menu or on its screen writes it to a file,
with the namespace and modules its page reads if you choose; **Import** on
**Applications** loads one. Who the application is shared with stays behind.
See [Moving a namespace to another instance](./namespaces.md#exporting-one-thing).

## AI

**LLM Providers** are the connections to model vendors that agents use: an
Anthropic, Mistral or OpenAI-compatible endpoint and its API key. See
[Agents](./agents#llm-providers).

**Assistant** switches the assistant on or off for everyone: off, Home has no
Ask box, the top bar no assistant button, and the Assistant page is closed;
conversations are kept. For **Home's Ask** and for **The Assistant and its
drawer** it sets the agent each starts with (the @Human Assistant unless
another is chosen) and whether people offered more than one agent may pick
another. Where and to whom an agent is offered is set on the agent, under
**Deployment**. Who may use the assistant at all is the Assistant
application's access.

## Connections and data sources

- **Connections** link @Human to external services. A configured connection can
  add its operations as TAQ steps and its webhook events as TAQ triggers, so
  automations can work with that service. See [Automation](./automation).
- **Data Sources** are external databases that module records can be stored
  in, alongside the built-in one. A module's **Data store** setting picks where
  its records live. See [Namespaces and data](./namespaces#modules-and-fields).

## Sign-in and integration

- **Auth Clients** are OAuth2 clients: other applications allowed to
  authenticate against @Human.
- **Auth Settings** covers how people sign in: internal accounts, password
  rules, multi-factor authentication and external identity providers.
- **Integration Gateway** defines custom API endpoints on @Human, each a chain
  of filters that process the request, with a profiler to inspect traffic.
  The profiler records the status each request was answered with and keeps
  the latest 1,000 requests; set to Every request, it also records addresses
  that match no route, with their headers and body.
  An endpoint that cannot be routed, or a filter whose settings do not load,
  is refused when saved; a stored route with a filter that does not load
  answers every call with an error, and one that cannot be routed is skipped.
- **Messaging Queues** configures the message queues used by @Human's event
  bus and automation.

### Stored credentials

@Human keeps the credentials it uses on someone's behalf in its database:
the tokens a connection keeps after someone signs it in, AI provider API
keys, two-factor secrets, links to external sign-in accounts, and the links
in invitation and password reset emails. Passwords are stored as bcrypt
hashes and cannot be read back either way.

These credentials are stored unencrypted unless the server is given a key,
and each start logs a warning while it is not. To encrypt them:

1. Generate a key: `openssl rand -base64 32`. Keep it with your other
   secrets; without it, the stored credentials cannot be read.
2. Set it as `CREDENTIALS_ENCRYPTION_KEY` on every server that uses the
   database, and restart them together, not one by one.
3. On start, @Human encrypts every stored credential. The project's
   **Setup → Encryption** report then shows stored credentials as
   encrypted, and names what the key does not cover.

The key does not cover a secret typed into a connection's own settings,
such as an API key, a service account key, a password or a token: @Human
stores it unencrypted, with or without the key. Nor does it cover the other
secrets set in Admin, such as the mail server password, the client secret
of a sign-in provider (for people signing in, or for connections), a data
source's connection string, or a value written into an Integration Gateway
filter. Protect the database and its backups on their own: encrypt the
disk or storage they live on, and limit who can read the database and its
dumps.

To **change the key**, set the new one as `CREDENTIALS_ENCRYPTION_KEY` and
the old one as `CREDENTIALS_ENCRYPTION_KEY_PREVIOUS`, and restart: the
credentials are encrypted again with the new key, and the old one can then
be removed.

To **stop encrypting**, for example before rolling back to an earlier
version or to Corteza, unset `CREDENTIALS_ENCRYPTION_KEY`, set the key as
`CREDENTIALS_ENCRYPTION_KEY_PREVIOUS` and restart once: the credentials are
stored unencrypted again. An earlier version, or Corteza, cannot read
encrypted credentials.

If a credential is encrypted with a key the server does not have, the log
says so on start and that credential cannot be used until its key is set
again. See the [environment variables](/reference/environment).

## Email and templates

- **Email settings** holds the outgoing mail (SMTP) server, with **Test SMTP
  Server** to check it before relying on it for invitations, password resets
  and notifications. The mail server can also be set with
  [environment variables](/reference/environment#email-sending).
- **Templates** are reusable documents, such as emails and PDFs, built from
  content and partial templates. **Export** writes a template to a file, with
  the header and footer it is laid out with if you choose, and **Import**
  loads one on another instance; see
  [Moving a namespace to another instance](./namespaces.md#exporting-one-thing).
  In an HTML template every value is printed as text: a name holding `<b>`
  shows the characters, not bold type. A value that is markup on purpose,
  such as a rich-text field, is printed with `safeHTML`:

  ```
  {{ .description | safeHTML }}
  ```

  Use it only for markup the template can trust, never for text a person
  typed. A plain-text template, such as an email subject, prints its values as
  they are.

- **Code Snippets** are pieces of code, such as scripts or markup, injected
  into the web app.

## Labels

**Labels** shows every resource that carries a given label, across
namespaces, agents and TAQs, so resources that belong together can be found and
managed in one place.

## Event log

The **Event log** is a read-only audit trail: who did what, to which
resource, and when. It cannot be edited from the web app.

Each event names who acted and, when it happened through one, the agent and
the auth client they acted through, the person a run acted on behalf of, and
the project it belongs to. Expanding an event shows what changed and its
**cause and effect**: every event of the same chain, each under the event that
caused it — a record saved, the TAQ that ran because of it, the agent that TAQ
started, and each tool the agent called. Routine reads in a chain fold away
until asked for.

Filter by time, user, origin, resource type, action and severity ("Warning or
more severe"); click an agent, client or project in a row to see only its
events. Whether the log is kept, and in which database, is set with the
[event log environment variables](/reference/environment#event-log). The API
and the environment variables still call it the action log (`actionlog`).

## The other groups

- **Compose** holds settings and the permission grid for namespaces and
  everything in them.
- **Automation** lists TAQs, workflows and their sessions, and Corredor scripts,
  and holds the automation permission grid.
- **User interface** configures the look of the web app for everyone: theming,
  the navigation chrome, and the map provider used by location fields and map
  blocks.
