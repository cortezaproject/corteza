import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia } from 'pinia'
import CTypingLine from './CTypingLine.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      general: {
        typing: {
          one: '{name} is typing',
          two: '{first} and {second} are typing',
          more: '{first}, {second} and one other are typing | {first}, {second} and {count} others are typing',
        },
      },
    },
  },
})

const mountLine = (names: string[]) =>
  mount(CTypingLine, {
    props: { people: names.map((name, i) => ({ id: String(i + 1), name })) },
    global: {
      plugins: [i18n, createPinia()],
      directives: { tooltip: {} },
      provide: {
        $SystemAPI: { baseURL: 'http://api', userList: vi.fn().mockResolvedValue({ set: [] }) },
      },
    },
  })

const text = (names: string[]) => mountLine(names).find('[data-typing-part="text"]').text()

describe('CTypingLine', () => {
  it('says who is typing, naming two and counting the rest', () => {
    expect(text(['Ana'])).toBe('Ana is typing')
    expect(text(['Ana', 'Bo'])).toBe('Ana and Bo are typing')
    expect(text(['Ana', 'Bo', 'Cy'])).toBe('Ana, Bo and one other are typing')
    expect(text(['Ana', 'Bo', 'Cy', 'Di'])).toBe('Ana, Bo and 2 others are typing')
    expect(mountLine(['Ana', 'Bo']).findAll('[data-avatar-part="person"]')).toHaveLength(2)
  })

  it('keeps its place but shows nothing when nobody is typing', () => {
    const w = mountLine([])
    expect(w.find('[data-test-id="typing-line"]').exists()).toBe(true)
    expect(w.find('[data-typing-part="text"]').exists()).toBe(false)
  })
})
