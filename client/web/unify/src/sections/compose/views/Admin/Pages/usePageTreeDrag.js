import { NoID } from '@planetcrust/human-js'
import { computed, inject, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { dropPlan, projectDrop } from './pageTreeDrop'

// Carrying a page through a page tree drawn by PageTreeBranch, and saving
// where it lands. A page is carried by its grip. The rows stay where they
// are; a line shows where the page will land, and the tree changes only on
// release. Pointer events, so a finger works the same as a mouse.
//
// `nodes` is the tree of visible pages ({ key, label, data, children }),
// `persist(node, plan)` saves one landing and `reload()` reads the tree back
// from the server, after a save and after a failure alike. A plan is
// dropPlan's (the new parent when it changed, then the order of the level),
// with `show` when a hidden page lands in the tree, or `{ hide: true }` for a
// page let go over the hidden section (`hiddenEl`), which has no rows to land
// among: it only takes the page out of the navigation. With no row in the tree
// the page goes to the top level, and `rootTarget` says so in place of a line.
export const DRAG_THRESHOLD = 5
// The parent rows of the hidden section carry; they are no place to land
export const HIDDEN_PARENT = 'hidden'
// The child indent: the branch's 1rem margin plus 15px padding; the gap
// between rows
export const INDENT = 30
export const GAP = 12
export const AUTOSCROLL_EDGE = 48
// The menu's card and the hidden pages' card both page trees draw
export const PAGE_TREE_CARD =
  'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'

export function findNode(nodes, key) {
  for (const node of nodes) {
    if (node.key === key) return node
    const found = findNode(node.children || [], key)
    if (found) return found
  }
  return undefined
}

// The tree ignores a hidden page: it is left out and its sub-pages take its
// place, the same rule going on through them. The hidden pages themselves
// come back flat, in tree order, with no sub-pages of their own.
export function splitHidden(nodes) {
  const hidden = []
  const walk = list =>
    list.flatMap(node => {
      if (!node.data.visible) hidden.push({ ...node, children: [] })
      const children = walk(node.children)
      return node.data.visible ? [{ ...node, children }] : children
    })
  return { visible: walk(nodes), hidden }
}

export function usePageTreeDrag({ nodes, persist, reload }) {
  const { t } = useI18n()
  const $toast = inject('$toast', null)

  const treeEl = ref()
  const hiddenEl = ref()
  const drag = ref(null)
  const carriedKey = computed(() => drag.value?.node.key ?? null)
  const targetKey = computed(() => drag.value?.spot?.intoKey ?? null)
  const hideTarget = computed(() => !!drag.value?.spot?.hide)
  const rootTarget = computed(() => !!drag.value?.spot?.root)

  // One save per drop: the new parent when it changed, then the order of the
  // level the page landed in. The level it left keeps its weights, in order
  // with one gap. A drop where the page already is saves nothing, and so does
  // a hidden page let go in the hidden section.
  async function applyDrop(node, spot) {
    let plan
    if (spot.hide) {
      if (!node.data.visible) return
      plan = { hide: true }
    } else {
      const childrenOf = key =>
        (key === NoID ? nodes.value : (findNode(nodes.value, key)?.children ?? [])).map(n => n.key)
      plan = dropPlan(spot, node.key, childrenOf)
      const unchanged =
        node.data.visible &&
        node.data.selfID === plan.parentKey &&
        JSON.stringify(childrenOf(plan.parentKey)) === JSON.stringify(plan.pageIDs)
      if (unchanged) return
      if (!node.data.visible) plan.show = true
    }

    try {
      await persist(node, plan)
    } catch (e) {
      console.error('Failed to move page:', e)
      $toast?.toastErrorHandler(t('page.pageMoveFailed'))(e)
    }
    await reload()
  }

  // A press on a grip, until the pointer has travelled far enough to be a drag
  let pending = null
  let scrollFrame = 0

  function onGripDown(event, node) {
    if (event.pointerType === 'mouse' && event.button !== 0) return
    pending = {
      node,
      x: event.clientX,
      y: event.clientY,
      pointerId: event.pointerId,
      grip: event.currentTarget,
    }
    try {
      event.currentTarget.setPointerCapture?.(event.pointerId)
    } catch {
      // an already-released pointer; the drag still works without capture
    }
    document.addEventListener('pointermove', onPointerMove)
    document.addEventListener('pointerup', onPointerUp)
    document.addEventListener('pointercancel', stopDrag)
    document.addEventListener('keydown', onDragKey)
  }

  function onPointerMove(event) {
    if (pending && !drag.value) {
      if (Math.hypot(event.clientX - pending.x, event.clientY - pending.y) < DRAG_THRESHOLD) return
      startDrag(pending, event)
    }
    if (!drag.value) return
    drag.value.x = event.clientX
    drag.value.y = event.clientY
    project()
    autoscroll()
  }

  function startDrag(from, event) {
    const rect = from.grip.closest('.page-row').getBoundingClientRect()
    drag.value = {
      node: from.node,
      x: event.clientX,
      y: event.clientY,
      offsetX: from.x - rect.left,
      offsetY: from.y - rect.top,
      width: rect.width,
      spot: null,
      lineStyle: null,
      landing: false,
    }
    // The lib's carry state: no text selection while a page is carried
    document.body.classList.add('c-dragging')
  }

  // The rows on screen, top to bottom, without the carried page's own block
  function visibleRows() {
    const carried = new Set()
    const collect = node => {
      carried.add(node.key)
      node.children.forEach(collect)
    }
    collect(drag.value.node)

    return [...treeEl.value.querySelectorAll('.page-row')]
      .filter(el => !carried.has(el.dataset.key) && el.dataset.parent !== HIDDEN_PARENT)
      .map(el => {
        const r = el.getBoundingClientRect()
        return {
          key: el.dataset.key,
          parentKey: el.dataset.parent,
          depth: Number(el.dataset.depth),
          top: r.top,
          bottom: r.bottom,
        }
      })
  }

  // Over the hidden section the page is about to be hidden, and there is no
  // line to draw. Elsewhere the carried card's left edge says how deep the
  // page goes.
  function project() {
    const d = drag.value
    const host = treeEl.value.getBoundingClientRect()
    const zone = hiddenEl.value?.getBoundingClientRect()
    if (zone && d.y >= zone.top && d.y <= zone.bottom && d.x >= zone.left && d.x <= zone.right) {
      d.spot = { hide: true, parentKey: null, afterKey: null, depth: 0, lineY: 0, intoKey: null }
      d.lineStyle = null
      return
    }

    const rows = visibleRows()
    if (!rows.length) {
      d.spot = { root: true, parentKey: NoID, afterKey: null, depth: 0, lineY: 0, intoKey: null }
      d.lineStyle = null
      return
    }

    const base = treeEl.value.querySelector('.tree-root > .page-node > .page-row')
    const baseX = base ? base.getBoundingClientRect().left : host.left
    const spot = projectDrop(rows, d.x - d.offsetX, d.y, {
      indent: INDENT,
      baseX,
      gap: GAP,
    })
    d.spot = spot
    d.lineStyle = {
      top: `${spot.lineY - host.top}px`,
      left: `${baseX + spot.depth * INDENT - host.left}px`,
      width: `${d.width}px`,
    }
  }

  // Near the top or bottom of the scrolling container, the tree scrolls on
  // its own
  function autoscroll() {
    const host = treeEl.value.closest('.overflow-auto, .overflow-y-auto')
    globalThis.cancelAnimationFrame?.(scrollFrame)
    if (!host) return
    const r = host.getBoundingClientRect()
    const y = drag.value.y
    const pull =
      y < r.top + AUTOSCROLL_EDGE
        ? y - (r.top + AUTOSCROLL_EDGE)
        : y > r.bottom - AUTOSCROLL_EDGE
          ? y - (r.bottom - AUTOSCROLL_EDGE)
          : 0
    if (!pull) return
    const step = () => {
      if (!drag.value) return
      host.scrollTop += Math.sign(pull) * Math.min(24, Math.abs(pull) / 2)
      project()
      scrollFrame = requestAnimationFrame(step)
    }
    scrollFrame = requestAnimationFrame(step)
  }

  // On release the card flies to where the line was and stays there while the
  // page is saved and the tree reloaded with it in that place; then it fades
  // under the real row. Let go over the hidden section or an empty tree it
  // stays where it is.
  async function onPointerUp() {
    const d = drag.value
    if (!d?.spot || !(d.lineStyle || d.spot.hide || d.spot.root)) return stopDrag()
    unlisten()
    d.landing = true
    if (d.lineStyle) {
      const host = treeEl.value.getBoundingClientRect()
      d.x = host.left + parseFloat(d.lineStyle.left) + d.offsetX
      d.y = host.top + parseFloat(d.lineStyle.top) + GAP / 2 + d.offsetY
      d.lineStyle = null
    }
    await applyDrop(d.node, d.spot)
    if (drag.value === d) drag.value = null
  }

  function onDragKey(event) {
    if (event.key === 'Escape') stopDrag()
  }

  function unlisten() {
    try {
      pending?.grip.releasePointerCapture?.(pending.pointerId)
    } catch {
      // never captured
    }
    pending = null
    globalThis.cancelAnimationFrame?.(scrollFrame)
    document.body.classList.remove('c-dragging')
    document.removeEventListener('pointermove', onPointerMove)
    document.removeEventListener('pointerup', onPointerUp)
    document.removeEventListener('pointercancel', stopDrag)
    document.removeEventListener('keydown', onDragKey)
  }

  function stopDrag() {
    unlisten()
    drag.value = null
  }

  onBeforeUnmount(stopDrag)

  return {
    treeEl,
    hiddenEl,
    drag,
    carriedKey,
    targetKey,
    hideTarget,
    rootTarget,
    onGripDown,
    applyDrop,
    stopDrag,
  }
}
