// Opens a tab on the click that asked for it, then sends it to `href()`
// once that resolves; a tab opened after an await is one browsers block.
// The tab closes again when `href()` fails, and the failure is rethrown.
export async function openInNewTab(href) {
  const tab = window.open('', '_blank')
  try {
    const url = await href()
    if (tab) tab.location.href = url
    else window.open(url, '_blank')
    return url
  } catch (err) {
    tab?.close()
    throw err
  }
}
