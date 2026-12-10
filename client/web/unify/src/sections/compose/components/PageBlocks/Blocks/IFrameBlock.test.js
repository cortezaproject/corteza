import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

import IFrameBlock from './IFrameBlock.vue'

function frameSrc(options, record) {
  const w = mount(IFrameBlock, {
    props: { block: { title: 'Frame', options }, record },
    global: { mocks: { $t: k => k }, provide: { $Auth: { user: { userID: '1' } } } },
  })
  const frame = w.find('iframe')
  return frame.exists() ? frame.attributes('src') : null
}

const recordWith = link => ({ recordID: '7', values: { link } })

describe('IFrameBlock source field', () => {
  it('loads the URL in the record field', () => {
    expect(
      frameSrc(
        { srcField: 'link', src: 'https://fallback.test' },
        recordWith('https://field.test'),
      ),
    ).toBe('https://field.test')
  })

  it('falls back to the URL when the record field is empty', () => {
    expect(frameSrc({ srcField: 'link', src: 'https://fallback.test' }, recordWith(''))).toBe(
      'https://fallback.test',
    )
  })
})

describe('IFrameBlock URL', () => {
  it('reads a URL without a scheme as a host', () => {
    expect(frameSrc({ src: 'example.com/page' })).toBe('http://example.com/page')
  })

  it('keeps an http(s) URL', () => {
    expect(frameSrc({ src: 'https://example.com/a?b=1' })).toBe('https://example.com/a?b=1')
  })

  for (const link of [
    'javascript:alert(document.cookie)',
    'JavaScript://%0aalert(1)',
    ' javascript:alert(1)',
    'data:text/html,<script>alert(1)</script>',
    'vbscript:msgbox(1)',
  ]) {
    it(`never loads ${JSON.stringify(link)} from a record field`, () => {
      const src = frameSrc({ srcField: 'link' }, recordWith(link))
      expect(src === null || /^https?:\/\//.test(src)).toBe(true)
    })
  }
})

describe('IFrameBlock in the builder preview', () => {
  function frameWrap(preview) {
    const w = mount(IFrameBlock, {
      props: { block: { title: 'Frame', options: { src: 'https://site.test' } } },
      global: {
        mocks: { $t: k => k },
        provide: { $Auth: { user: { userID: '1' } }, ...(preview ? { blockPreview: true } : {}) },
      },
    })
    return w.find('[data-test-id="iframe-block-frame"]')
  }

  it('shows the embedded page without letting it be reached', () => {
    expect(frameWrap(true).classes()).toContain('pointer-events-none')
  })

  it('lets it be used on a page', () => {
    expect(frameWrap(false).classes()).not.toContain('pointer-events-none')
  })
})
