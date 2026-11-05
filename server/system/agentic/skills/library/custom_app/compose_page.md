# On a compose page

A Custom block puts the page on a compose page, with `compose_page_create` or
`compose_page_update` — read `compose_page_block_schema` with kind `Custom` for
its options. It takes one of two sources:

- `{"applicationID": "<id>"}` — an application already deployed as above. It
  shows only to people allowed to open that application, and carries nothing
  else: what it reads is the application's declaration.
- `{"source": "<the HTML>", "modules": [...], "writes": [...], "deletes": [...], "origins": [...],
"automations": [...], "chatbots": [...], "params": {...}}` — the page
  written into the block. It always reads the namespace of the page it is on,
  so it names no namespace; every module must exist there.

Saving the page holds an inline source to the same rules as
`system_application_source_set`, and refuses the whole save with the block's
number and what to write instead. Prefer an application when the same page
belongs on several pages or in the app selector, and the block's own source
when it belongs to this page alone.

`params` is the block's own settings object, read with `human.context().params`
— one page used by several blocks, each with its own module filter, title or
colour. A block alone on a page fills it, which is how a page becomes a custom
page; on a record page, put it beside the Record block and read the record
from `human.context().recordID`.

A block's height is the grid's, not the page's: `human.resize` does nothing in
a block. Lay the page out to scroll inside whatever height it is given.
