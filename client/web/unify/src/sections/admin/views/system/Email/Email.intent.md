---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
touched-by:
  - client/web/unify/src/sections/home/components/wizard/EmailStep.vue
tests:
  - client/web/unify/src/sections/admin/views/system/Email/SmtpServerFields.test.js
---

# Email

## Intention

Configure the platform's outgoing email (SMTP) and verify it works before
relying on it for invites, resets, and notifications.

## Data touched

- `$SystemAPI.settingsList` / `settingsUpdate` — the `smtp.servers` setting
  (array of server objects, no resource class) and
  the `notification.mention-*` settings (emails on or off, delay in minutes
  with a server default of 10, the body template's ID);
  `templateList` for that template's options;
  `smtpConfigurationCheckerCheck` for validation.

## Map

- `Index.vue` — the one SMTP settings screen (route target, own sidecar).
- `SmtpServerFields.vue` — one server's fields, edited in place on the object
  given; the home page's setup wizard uses them too, with `fold-tls`, which
  puts the TLS server name and the invalid-certificates toggle behind
  "More options", open from the start when either holds a value.
- `smtp.js` — `checkSmtpServer`: runs the configuration checker on a server's
  current values and returns its problems as text, none when it works.
- `trimServer.js` — trims a server's text fields and turns it into the
  setting's shape (port as a string).

## When changing this

- Setting keys are the server contract; the checker should always test the
  values currently in the form, not the last-saved ones.
