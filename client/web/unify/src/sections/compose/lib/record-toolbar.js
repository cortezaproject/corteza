// A record page's toolbar buttons, as the layout's `config.buttons` and the
// global `compose.ui.record-toolbar` setting allow them: each is shown unless
// either one turns it off.
const BUTTONS = {
  back: 'hideBack',
  delete: 'hideDelete',
  clone: 'hideClone',
  new: 'hideNew',
  edit: 'hideEdit',
  submit: 'hideSubmit',
}

export function recordToolbarButtons(layoutButtons, setting) {
  const b = layoutButtons || {}
  const s = setting || {}
  return Object.fromEntries(
    Object.entries(BUTTONS).map(([key, hide]) => [key, (b[key]?.enabled ?? true) && !s[hide]]),
  )
}
