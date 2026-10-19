import { describe, expect, it } from 'vitest'
import { injectionPreview } from './injection'

describe('injectionPreview', () => {
  it('lists external and inline scripts with what they carry', () => {
    const { scripts, ignored } = injectionPreview(`
      <script async src="https://cdn.example.com/a.js" data-site="x" onload="go()"></script>
      <script type="module">
        one()
        two()
      </script>
    `)

    expect(scripts).toEqual([
      {
        src: 'https://cdn.example.com/a.js',
        host: 'cdn.example.com',
        inline: false,
        lines: 0,
        type: '',
        async: true,
        defer: false,
        dropped: ['onload'],
      },
      {
        src: '',
        host: '',
        inline: true,
        lines: 2,
        type: 'module',
        async: false,
        defer: false,
        dropped: [],
      },
    ])
    expect(ignored).toEqual([])
  })

  it('names what the server drops: other elements and loose text', () => {
    const { scripts, ignored } = injectionPreview(`
      <link rel="stylesheet" href="x.css">
      <div id="widget"><script>w()</script></div>
      <div></div>
      console.log('no tag')
    `)

    expect(scripts).toHaveLength(1)
    expect(ignored).toEqual([
      { tag: 'link', count: 1 },
      { tag: 'div', count: 2 },
      { tag: '#text', count: 1 },
    ])
  })

  it('gives a host only to a src on another site', () => {
    const hosts = injectionPreview(`
      <script src="/local.js"></script>
      <script src="//cdn.example.net/x.js"></script>
    `).scripts.map(s => s.host)
    expect(hosts).toEqual(['', 'cdn.example.net'])
  })

  it('finds nothing in empty code', () => {
    expect(injectionPreview('')).toEqual({ scripts: [], ignored: [] })
    expect(injectionPreview(undefined)).toEqual({ scripts: [], ignored: [] })
  })
})
