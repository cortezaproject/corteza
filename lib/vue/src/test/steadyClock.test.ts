import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { steadyNow } from '@planetcrust/human-test-utils/src/clock/index'

// A wall clock read as the given times, then as the last of them.
const clock = (...times: number[]) => {
  let i = 0
  return () => times[Math.min(i++, times.length - 1)]
}

const Counter = defineComponent({
  setup() {
    const n = ref(0)
    return () => h('button', { onClick: () => n.value++ }, String(n.value))
  },
})

describe('steadyNow', () => {
  afterEach(() => vi.restoreAllMocks())

  it('follows a clock that runs forwards', () => {
    const now = steadyNow(clock(100, 105, 130))
    expect([now(), now(), now()]).toEqual([100, 105, 130])
  })

  it('never goes back, and keeps the pace after a backward step', () => {
    const now = steadyNow(clock(1000, 1010, 400, 420, 450))
    expect([now(), now(), now(), now(), now()]).toEqual([1000, 1010, 1010, 1030, 1060])
  })

  // What the guard is for: Vue ignores an event older than its listener.
  it('keeps a click made after the system clock stepped back', async () => {
    const stepped = () => clock(5000, 5000, 4400)

    vi.spyOn(Date, 'now').mockImplementation(stepped())
    const lost = mount(Counter)
    await lost.trigger('click')
    expect(lost.text()).toBe('0')

    vi.spyOn(Date, 'now').mockImplementation(steadyNow(stepped()))
    const kept = mount(Counter)
    await kept.trigger('click')
    expect(kept.text()).toBe('1')
  })
})
