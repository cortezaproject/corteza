// A wall clock that never runs backwards. Where the system clock is corrected
// by stepping it back (a virtual machine resynchronising), Vue drops an event
// stamped earlier than its listener was attached, and a click made right after
// mounting is lost. Each backward step is carried forward as an offset, so
// time keeps moving at the source's own pace.
export function steadyNow(source: () => number = Date.now.bind(Date)): () => number {
  let offset = 0
  let last = -Infinity

  return () => {
    let now = source() + offset
    if (now < last) {
      offset += last - now
      now = last
    }
    last = now
    return now
  }
}

// Makes Date.now steady for the life of the test process.
export function useSteadyClock(): void {
  Date.now = steadyNow()
}
