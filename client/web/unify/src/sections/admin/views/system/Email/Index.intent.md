---
kind: file
covers: Index.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests:
  - client/web/unify/src/sections/admin/views/system/Email/Index.mentions.test.js
---

# Email Index view

## Intention

Configure the platform's outgoing SMTP server and verify the configuration
actually works before the platform depends on it for invites, resets, and
notifications.

## UX capabilities

- Edit host:port, username/password, from address, TLS server name, and
  TLS-insecure toggle on a single panel; explicit Save persists.
- The Mention emails switch is about comment mentions: whether a mention in
  Messaging is emailed is Admin › Messaging's, which shares the delay and the
  template set here, and the section says so.
- A Mention emails section: a switch that turns mention emails off for the
  whole instance (the bell is unaffected), and while it is on the minutes a
  mention stays unread before it is emailed (an unset value shows the server
  default of 10, written only by Save) and the template the email body is
  rendered with — any non-partial HTML template. An empty pick means the
  provisioned `notification_mention_content`, which the picker shows as chosen
  without writing it, and picking it again saves an empty value. A link beside
  the picker opens the template shown in the template editor.
- Test button runs the SMTP configuration checker against the values
  currently in the form (not the saved ones) and reports success or
  per-field warnings. The server's fields are `SmtpServerFields.vue` and the
  check is `smtp.js`'s `checkSmtpServer`.

## Routes

- `system.email` → `/system/email`; single page, links nowhere else.

## When changing this

- Settings contract is the `smtp.servers` key holding an array of server
  objects; only the first entry is read and written — keep that shape.
- The server reads `port` as a string and ignores a number (SMTP then has no
  port): `serverToSetting` writes it as one, `serverFromSetting` reads it back
  for the number input.
- The checker must keep testing live form values, and the `from` address
  doubles as the test recipient.
- Save writes `smtp.servers` and the `notification.mention-email-delay`,
  `notification.mention-emails-disabled` and
  `notification.mention-email-template-id` settings in one `settingsUpdate`.
- The password field is plain settings-backed (round-trips on load); avoid
  logging or echoing it anywhere new.
