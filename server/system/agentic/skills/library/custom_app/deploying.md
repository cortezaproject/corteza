# Deploying

When the user is happy with the preview:

1. `system_application_create` with the title and
   `unify: {"kind":"custom","listed":true}`. Leave `url` out — it is set to
   `app/<applicationID>` for you. Pass `enabled: true` for it to reach anyone.
2. `system_application_source_set` with `source` (the file exactly as
   previewed), `namespace` and `modules` — the allowlist the bridge enforces, so
   a module missing here makes the app refuse its own data — plus `writes` if
   the page changes records, `deletes` if it deletes them, and `origins`,
   `automations` and `chatbots` if it uses them. Asked for an app that fills
   the whole window (a kiosk, a wall display), add `fullscreen: true`: its
   page opens without @Human's topbar, so the person has no app menu or
   profile menu there, and the page gives its own way out where one is
   needed (`human.navigate` to Home, say).
3. Compare the returned `size` and `hash` with what you sent, then give the user
   the returned `url`.

## An app for a project

When the app is about a project's data, it belongs to the project: build it
with the project's own tools — `system_project_application_create`, then
`system_project_application_source_set` — on the project's draft version
(`system_project_status` says which version that is). They take `projectID`
instead of a namespace: the app reads the draft's namespace, a published
version cannot be changed, and the app is copied into every later draft and
follows the project when it goes live. An app built with the plain tools
belongs to no project; `system_project_application_link` (or the console's
Build › Custom apps) brings it in, as long as its source declares that
project's namespace. End-users open a project app once a project role is
given `open` on it with `system_project_permission_allow`, alongside `app` →
`open` and `view` on the modules it reads.

To change an app later, read it with `system_application_source_get` (for a
project's app, `system_project_application_source_get`, and patch it with
`system_project_application_source_set`) and send a patch: `old_string`
copied exactly from what came back, with `new_string`. Somebody may have edited the page in @Human since you wrote it, so patch what
the source tool returns rather than what you remember sending.
`old_string` must match exactly once, so include the surrounding lines. Sending
the whole file again is right only for a rewrite.
A page too large for one result comes back in parts: while the result carries
`nextOffset`, call again with `offset` set to it, and join the parts in order.

## Open to the public

When the page is for people who do not sign in — a survey, a sign-up or
contact form, a small portal — deploy it as above, then open it by its public
link. Every visitor runs as one user you choose, within what the page
declares.

1. A user for visitors to run as, made for this page and never a person's own:
   `system_user_create`, a role of its own (`system_role_create`,
   `system_role_member_add`). You may only name a user you may impersonate.
2. `system_application_public_set` with `enabled` true and `run_as`, and the
   limits when the defaults (30 calls and 10 changes per visitor a minute) do
   not fit. The result carries the link, `/p/<key>`.
3. `system_application_public_check`: what that user may do with each declared
   module, checked as them — read, list, create, change, delete — and which
   fields they may fill. A form needs create and every field it sends; it must
   not need read or list, which would let one visitor read everybody's answers.
4. For whatever the check says is missing, show the user the exact rules —
   resource and operation, as `system_permission_grant` takes them — and **ask
   before granting**: a rule granted here reaches anyone with the link. Check
   again afterwards.
5. Give the user the link.

A public page is written like any other, with three differences: there is no
viewer (`human.user()` answers null, so nothing greets or picks by it), no @Human
around it (`records.open` and `navigate` are refused, so the page finishes on
its own, with a thank-you state), and nothing asks before a change (the page's
own button is the visitor's agreement, so its label says what happens).

Everything a visitor sends is owned and created by the run-as user. When the
check reports `ownRead`, `ownUpdate` or `ownDelete`, a contextual role such as
owner or creator lets every visitor reach what other visitors sent: say so to
the user rather than granting around it.

To stop a public app at once, `system_application_public_set` with `enabled`
false — it works on a published project version too — or `regenerate` true to
replace the link everywhere it was shared.

For a project's app the same two tools have a project form,
`system_project_application_public_set` and
`system_project_application_public_check`. Choosing who it runs as is a change
to the draft, carried into the live version when it is published; switching
the link off and on again, replacing it and the limits work on the live
version directly.
