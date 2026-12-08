import { describe, expect, it } from 'vitest'
import { decorateLinks, internalLinks, internalPath, linkifyEscaped } from './links'

const ORIGIN = 'https://human.example'
const REC = `${ORIGIN}/compose/namespace/crm/pages/12/records/34`
const word = (kind: string) =>
  ({ 'compose:record': 'Record', 'compose:page': 'Page' })[kind] || 'Link'

describe('linkifyEscaped', () => {
  it('makes each web address a link and leaves the punctuation after it', () => {
    expect(linkifyEscaped('see https://a.example/x?y=1&amp;z=2, then')).toBe(
      'see <a href="https://a.example/x?y=1&amp;z=2">https://a.example/x?y=1&amp;z=2</a>, then',
    )
  })

  it('ends an address at an escaped angle bracket or quote', () => {
    expect(linkifyEscaped('see &lt;http://a.example/x&gt; and &quot;http://b.example&quot;')).toBe(
      'see &lt;<a href="http://a.example/x">http://a.example/x</a>&gt; and &quot;<a href="http://b.example">http://b.example</a>&quot;',
    )
  })

  it('leaves text without one as it is', () => {
    expect(linkifyEscaped('no &lt;b&gt;links&lt;/b&gt; here')).toBe(
      'no &lt;b&gt;links&lt;/b&gt; here',
    )
  })
})

describe('internalPath', () => {
  it('is the path of a link on the webapp origin, null elsewhere', () => {
    expect(internalPath(REC, ORIGIN)).toBe('/compose/namespace/crm/pages/12/records/34')
    expect(internalPath('/projects/1', ORIGIN)).toBe('/projects/1')
    expect(internalPath('https://other.example/projects/1', ORIGIN)).toBeNull()
    expect(internalPath('javascript:alert(1)', ORIGIN)).toBeNull()
  })
})

describe('internalLinks', () => {
  it('finds links and written addresses into @Human, each once', () => {
    const html = `<p><a href="${REC}">x</a> and ${REC} and https://other.example/a</p>`
    expect(internalLinks(html, ORIGIN)).toEqual([REC])
  })
})

describe('decorateLinks', () => {
  it('draws a link the reader may read as its kind, name and place', () => {
    const out = decorateLinks(
      `<p>see ${REC}.</p>`,
      ORIGIN,
      () => ({
        url: REC,
        kind: 'compose:record',
        readable: true,
        label: 'Broken <b>export</b>',
        context: 'Case',
      }),
      word,
    )
    const a = new DOMParser().parseFromString(out, 'text/html').querySelector('a')!
    expect(a.getAttribute('href')).toBe(REC)
    expect(a.className).toBe('link-chip')
    expect(a.querySelector('.link-chip-label')!.textContent).toBe('Broken <b>export</b>')
    expect(a.querySelector('b')).toBeNull()
    expect(a.querySelector('.link-chip-context')!.textContent).toBe('· Case')
    expect(a.querySelector('i')!.className).toBe('pi pi-table')
    expect(out.endsWith('</a>.</p>')).toBe(true)
  })

  // TL;DR: a record's chip carries its status as a small pill, as text, in
  // its option's colours; a status whose option sets none is left out.
  it('adds the status of what the reader may read, in its colours', () => {
    const chip = (readable: boolean, statusStyle?: object) =>
      new DOMParser()
        .parseFromString(
          decorateLinks(
            `<p>${REC}</p>`,
            ORIGIN,
            () => ({
              url: REC,
              kind: 'compose:record',
              readable,
              label: 'Deal',
              status: '<i>Won</i>',
              statusStyle,
            }),
            word,
          ),
          'text/html',
        )
        .querySelector('a')!
    const won = { backgroundColor: '#e3f4ee', textColor: '#2f8f72' }
    const pill = chip(true, won).querySelector<HTMLElement>('.link-chip-status')!
    expect(pill.textContent).toBe('<i>Won</i>')
    expect(pill.querySelector('i')).toBeNull()
    expect(pill.style.backgroundColor).toBe('rgb(227, 244, 238)')
    expect(pill.style.color).toBe('rgb(47, 143, 114)')
    expect(chip(true).querySelector('.link-chip-status')).toBeNull()
    expect(chip(false, won).querySelector('.link-chip-status')).toBeNull()
  })

  it('draws one the reader may not read as its kind alone, muted', () => {
    const out = decorateLinks(
      `<p>${REC}</p>`,
      ORIGIN,
      () => ({ url: REC, kind: 'compose:record', readable: false }),
      word,
    )
    const a = new DOMParser().parseFromString(out, 'text/html').querySelector('a')!
    expect(a.className).toBe('link-chip link-chip-muted')
    expect(a.textContent).toBe('Record')
    expect(a.querySelector('.link-chip-context')).toBeNull()
  })

  it('shows only the kind of something not readable, whatever else the preview holds', () => {
    const out = decorateLinks(
      `<p>${REC}</p>`,
      ORIGIN,
      () => ({ url: REC, kind: 'compose:record', label: 'Secret', context: 'Case' }),
      word,
    )
    const a = new DOMParser().parseFromString(out, 'text/html').querySelector('a')!
    expect(a.textContent).toBe('Record')
  })

  it('names a readable record without a text value by its module', () => {
    const out = decorateLinks(
      `<p>${REC}</p>`,
      ORIGIN,
      () => ({ url: REC, kind: 'compose:record', readable: true, context: 'Case' }),
      word,
    )
    expect(new DOMParser().parseFromString(out, 'text/html').querySelector('a')!.textContent).toBe(
      'Case',
    )
  })

  it('keeps a link not yet named plain, and opens every link in a new tab', () => {
    const out = decorateLinks(
      `<p>${REC} https://other.example/a</p>`,
      ORIGIN,
      () => undefined,
      word,
    )
    const [inside, outside] = new DOMParser()
      .parseFromString(out, 'text/html')
      .querySelectorAll('a')
    expect(inside.className).toBe('')
    expect(inside.getAttribute('target')).toBe('_blank')
    expect(inside.getAttribute('rel')).toBe('noopener')
    expect(outside.getAttribute('target')).toBe('_blank')
    expect(outside.getAttribute('rel')).toContain('noopener')
  })
})
