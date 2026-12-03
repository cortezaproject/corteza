// Resolves once an element that has just been inserted is at rest: after the
// slide a Vue <Transition> starts on it, and every other animation then
// running on it, has finished. A drawer that slides in is measured after
// this, never mid-slide.
//
// A <Transition> starts its enter classes two frames after insertion; a hook
// run in the same flush (a child's onMounted) may have asked for its frames
// first, so a third frame is the first one that is surely past that start.
export async function afterSlide(el: HTMLElement | null | undefined): Promise<void> {
  if (typeof requestAnimationFrame === 'function') {
    await new Promise<void>(resolve =>
      requestAnimationFrame(() =>
        requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
      ),
    )
  }
  const running = el && typeof el.getAnimations === 'function' ? el.getAnimations() : []
  await Promise.all(running.map(a => a.finished.catch(() => undefined)))
}
