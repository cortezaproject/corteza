---
kind: file
covers: Index.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/vue
touched-by: []
tests: []
---

# Settings Index view

## Intention

Edit all authentication settings on one page: internal auth, password
constraints, MFA, mail, invite email, auto-logout, external providers. The
sign-in screen's background image and CSS (`auth.ui.*`) are Appearance's;
the declared encryption (`encryption.*`) is Admin › Projects'.

## UX capabilities

- Panels of switches/inputs bound directly to flat `auth.*` setting keys;
  one Save persists everything at once.
- External providers table (SAML, dynamic OIDC, standard OAuth) edited in a
  dialog that embeds the `auth/` sub-forms (ExternalOIDC/SAML/Security/Std —
  governed by the folder doc); dialog edits a clone, applied on confirm.
- OIDC providers can be marked deleted/undeleted before saving; disabling
  MFA also clears its "enforced" flag.
- Invite email: the switch that has the server email an invitation to every
  account added for a person, with who is and is not emailed in its hint;
  Valid for is always shown, since a hand-sent invitation uses it too, with
  the server's 72-hour fallback as its placeholder; an attention note links
  to Admin › Email while `smtp.servers` holds no host.

## Routes

- `system.settings` → `/system/settings`. No sub-routes; no create/edit split.

## When changing this

- The flat-key mapping (`prepareExternal`/`getExternalChanges`) is the real
  contract: deleting an OIDC provider must write `null` for every key, and
  only changed external keys are submitted (diff vs the loaded snapshot).
- Only `auth.`-prefixed settings are loaded, minus `auth.ui.*`, and Save
  writes back everything loaded — a key left in the load is overwritten from
  here, so a panel touching another prefix must extend the load. No unsaved-changes guard exists here.
- `smtp.servers` is read on its own for the Invite email note and never
  written from here; a read that fails counts as set up.
