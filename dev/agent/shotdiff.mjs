// Before/after screenshot comparison for verify-ui.mjs.
//
// Decoding and comparing run inside a browser page through canvas, so no image
// library is needed. compareRGBA and cluster are self-contained on purpose:
// they are injected into that page as source, and unit-tested in node on
// synthetic pixels.

// compareRGBA marks the cells of a cell×cell grid holding a pixel that differs
// by more than threshold (summed over r, g, b). Anything outside one image but
// inside the other counts as changed.
export function compareRGBA(a, aw, ah, b, bw, bh, cell = 16, threshold = 48) {
  const w = Math.max(aw, bw)
  const h = Math.max(ah, bh)
  const cols = Math.ceil(w / cell)
  const rows = Math.ceil(h / cell)
  const cells = new Uint8Array(cols * rows)
  let changed = 0
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      let differs
      if (x >= aw || y >= ah || x >= bw || y >= bh) differs = true
      else {
        const i = (y * aw + x) * 4
        const j = (y * bw + x) * 4
        differs =
          Math.abs(a[i] - b[j]) + Math.abs(a[i + 1] - b[j + 1]) + Math.abs(a[i + 2] - b[j + 2]) >
          threshold
      }
      if (differs) {
        changed++
        cells[Math.floor(y / cell) * cols + Math.floor(x / cell)] = 1
      }
    }
  }
  return { width: w, height: h, changed, total: w * h, cells, cols, rows }
}

// cluster joins marked cells that touch, or sit within gap cells of each
// other, into boxes in pixels, largest first.
export function cluster(cells, cols, rows, cell = 16, gap = 1) {
  const seen = new Uint8Array(cells.length)
  const boxes = []
  for (let start = 0; start < cells.length; start++) {
    if (!cells[start] || seen[start]) continue
    let minC = cols,
      minR = rows,
      maxC = -1,
      maxR = -1,
      count = 0
    const stack = [start]
    seen[start] = 1
    while (stack.length) {
      const k = stack.pop()
      const c = k % cols
      const r = (k - c) / cols
      count++
      if (c < minC) minC = c
      if (c > maxC) maxC = c
      if (r < minR) minR = r
      if (r > maxR) maxR = r
      for (let dr = -gap - 1; dr <= gap + 1; dr++) {
        for (let dc = -gap - 1; dc <= gap + 1; dc++) {
          const nr = r + dr
          const nc = c + dc
          if (nr < 0 || nc < 0 || nr >= rows || nc >= cols) continue
          const n = nr * cols + nc
          if (cells[n] && !seen[n]) {
            seen[n] = 1
            stack.push(n)
          }
        }
      }
    }
    boxes.push({
      x: minC * cell,
      y: minR * cell,
      w: (maxC - minC + 1) * cell,
      h: (maxR - minR + 1) * cell,
      cells: count,
    })
  }
  return boxes.sort((p, q) => q.w * q.h - p.w * p.h)
}

// diffShots compares two PNG files in a scratch page of the given browser and
// returns the changed share, the changed regions and a diff image (the after
// shot dimmed, changes in red, regions boxed) as PNG bytes.
export async function diffShots(browser, beforePng, afterPng) {
  const page = await browser.newPage()
  try {
    await page.addScriptTag({ content: `${compareRGBA}\n${cluster}` })
    const out = await page.evaluate(
      async ([before, after]) => {
        const load = src =>
          new Promise((ok, fail) => {
            const img = new Image()
            img.onload = () => ok(img)
            img.onerror = () => fail(new Error('not a PNG'))
            img.src = 'data:image/png;base64,' + src
          })
        const pixels = img => {
          const c = document.createElement('canvas')
          c.width = img.width
          c.height = img.height
          const g = c.getContext('2d')
          g.drawImage(img, 0, 0)
          return g.getImageData(0, 0, c.width, c.height).data
        }
        const [a, b] = [await load(before), await load(after)]
        const cmp = compareRGBA(pixels(a), a.width, a.height, pixels(b), b.width, b.height)
        const regions = cluster(cmp.cells, cmp.cols, cmp.rows)

        const c = document.createElement('canvas')
        c.width = cmp.width
        c.height = cmp.height
        const g = c.getContext('2d')
        g.fillStyle = '#fff'
        g.fillRect(0, 0, c.width, c.height)
        g.globalAlpha = 0.25
        g.drawImage(b, 0, 0)
        g.globalAlpha = 1
        g.fillStyle = 'rgba(255,0,0,0.35)'
        g.strokeStyle = '#e00'
        g.lineWidth = 2
        for (const r of regions) {
          g.fillRect(r.x, r.y, r.w, r.h)
          g.strokeRect(r.x + 1, r.y + 1, r.w - 2, r.h - 2)
        }
        return {
          before: { width: a.width, height: a.height },
          after: { width: b.width, height: b.height },
          changed: cmp.changed,
          total: cmp.total,
          regions,
          image: c.toDataURL('image/png').split(',')[1],
        }
      },
      [beforePng.toString('base64'), afterPng.toString('base64')],
    )
    return { ...out, image: Buffer.from(out.image, 'base64') }
  } finally {
    await page.close()
  }
}

// describeRegions names what the live page shows in each region: the element
// under five points across it (centre and inner quarters), each as tag, test
// id or class, and its own text, label or icon, distinct ones joined.
export async function describeRegions(page, regions) {
  return page.evaluate(boxes => {
    const label = el => {
      for (let n = el; n && n !== document.body; n = n.parentElement) {
        const text = (n.innerText || '').replace(/\s+/g, ' ').trim()
        const named = n.getAttribute('aria-label') || n.getAttribute('title')
        const icon = [...(n.querySelector('.pi')?.classList || [])].find(c => c.startsWith('pi-'))
        if (!text && !named && !icon) continue
        const id = n.getAttribute('data-testid') || n.getAttribute('data-test-id')
        const cls = [...n.classList].find(c => !c.startsWith('p-')) || n.classList[0]
        const tag = n.tagName.toLowerCase() + (id ? `[${id}]` : cls ? `.${cls}` : '')
        const what = text
          ? `"${text.slice(0, 60)}${text.length > 60 ? '…' : ''}"`
          : named
            ? `"${named}"`
            : icon
        return `${tag} ${what}`
      }
      return el ? el.tagName.toLowerCase() : 'nothing'
    }
    return boxes.map(r => {
      const at = [
        [0.5, 0.5],
        [0.25, 0.25],
        [0.75, 0.25],
        [0.25, 0.75],
        [0.75, 0.75],
      ]
      const seen = at.map(([fx, fy]) =>
        label(
          document.elementFromPoint(
            r.x + r.w * fx - window.scrollX,
            r.y + r.h * fy - window.scrollY,
          ),
        ),
      )
      return [...new Set(seen)].slice(0, 3).join(' · ')
    })
  }, regions)
}

// A stylesheet that stops what moves on its own between two captures.
export const STILL_CSS = `*, *::before, *::after {
  animation: none !important;
  transition: none !important;
  caret-color: transparent !important;
}`
