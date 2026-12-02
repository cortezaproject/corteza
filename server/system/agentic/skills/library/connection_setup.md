---
name: connection_setup
description: Setting up a third-party connection — the order, what only a person can do (secrets and sign-in), and how an active connection is used in automations.
triggers:
  - system_connection_lookup
  - system_connection_install
  - system_connection_resync
  - system_configured_connection_lookup
  - system_configured_connection_create
  - system_configured_connection_update
  - system_configured_connection_delete
  - system_configured_connection_check
  - system_configured_connection_enable
  - system_project_connection_lookup
  - system_project_connection_permit
  - system_project_connection_unpermit
---

# Connections

A **connector** is the definition of one third-party service, such as Google
Sheets: how it signs in, the operations automations can call, the events they
can start on. A **connection** is one configured use of a connector, with its
own settings and its own sign-in. Automations call the service through an
active connection, never through the connector.

Every connector answers for itself. `system_connection_lookup` with
`connection` returns its `guide`: the sign-in methods, the settings a create
takes, each operation as an automation step, each event as a trigger, what a
person does at the provider first, and `howTo`, the order for this connector.
**Read the guide before creating anything, and follow its `howTo`.** What is
below is what holds for all of them.

## The order

1. **Find the connector**: `system_connection_lookup`. One with `installed`
   false is installed with `system_connection_install`.
2. **Read its guide**, and tell the person what they will need: which sign-in,
   and what `providerSetup` asks of them at the provider.
3. **Create the connection** as a draft: `system_configured_connection_create`
   with a name, the sign-in method when the connector offers more than one, and
   its settings.
4. **Hand over the `url`** the create returns. The person signs in there, or
   enters the secret values. Wait for them to say it is done.
5. **Check it**: `system_configured_connection_check`. A failure names its
   cause; `missing` lists what was never entered, and `next` says whether the
   person does it at the `url` (a secret, the sign-in) or you do it with
   `system_configured_connection_update` (a setting).
6. **Enable it**: `system_configured_connection_enable`. It is now active. A
   connection that still lacks something is refused.
7. **Register its webhooks** when the connector's events are pushed: the
   active connection's `webhooks` give each event's address, which the person
   registers at the provider as `providerSetup.webhooks` says.
8. **Use it** in an automation, as below.

## What only a person can do

A credential never passes through a tool. That covers an API key, a service
account key, a password, a client secret, and the browser sign-in of an OAuth
method.

- Never ask the person to paste a secret into the conversation, and never put
  one in `params`: it is refused, and it would stay in the transcript.
- The `url` in a create, lookup or check result is the connection's own screen.
  Give that link; say exactly what to do there, in the guide's words.
- A sign-in method whose `registered` is false cannot be used yet: an
  administrator registers the provider's sign-in first, at `registerAt`, with
  the steps in `providerSetup.oauthApp`. Say so rather than creating a
  connection nobody can complete; offer another sign-in method if the guide
  lists one.
- `providerSetup.credentials` and `providerSetup.webhooks` are the provider's
  own steps; `webhooks` is there only when the provider pushes an event. Walk the person through them one at a time; do not summarise them
  away.

## A draft and an active connection

- Only a draft can be changed (`system_configured_connection_update`). An
  active connection is replaced by deleting it and creating a new one, and a
  delete is permanent: automations naming it stop working.
- Enabling does not test anything. Check first, enable second.
- A project's connections are reached through the project's tools only; the
  instance tools refuse them.
- A connector's steps and triggers are in the construct library only while it
  has an active connection. Looking for `conn_` refs before enabling finds
  none.

## Using it in automations

- **A step**: the guide's `steps` give each operation's `ref`
  (`conn_<connectionID>_<operation>`). In a TAQ, a function step names that
  ref, sets the argument `configurationID` to the connection's
  `configuredConnectionID`, and gives the operation's own arguments.
  `automation_taq_construct_lookup` with the `ref` returns the exact argument
  names and types, and `connections`: the connections that step may name.
- **A trigger**: a connector's events start TAQs, not workflows. The trigger
  goes in the `triggers` of the TAQ, with the `resourceType` and `eventType`
  from the guide's `triggers` and its `constraints` as typed values. Give
  every constraint the guide marks `required`: `configurationID` keeps the
  trigger to one connection, and a polled event whose trigger leaves a
  required one out (a spreadsheet, a folder) is never polled. An event with
  delivery `polled` needs nothing at the provider; one with delivery `webhook`
  arrives only after `providerSetup.webhooks` is done there.
- An agent reaches a connection only through a TAQ or workflow it is granted
  that contains such a step.

## In a project

- A project uses only connectors it permits: `system_project_connection_lookup`
  lists them, `system_project_connection_permit` permits one and installs it if
  nobody has, when the person may create connectors. Which third parties a project reaches is a governance decision:
  permit what the person asked for, nothing more.
- A project's connections are its own
  (`system_project_configured_connection_create` and the rest), made in a
  draft version, and only that project's automations can name them. Pass
  `projectID` to `automation_taq_construct_lookup` to see them.
- A connection sends the project's data to a third party. After creating or
  enabling one, review what the project's Policies and Risk must now cover, as
  the result says.
