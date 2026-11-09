import { createContext, runInContext } from 'node:vm'
import { JSDOM } from 'jsdom'
import { describe, expect, it, vi } from 'vitest'
import { BRIDGE_SCRIPT } from './bridge'
import {
  consentGate,
  inOwnProject,
  cspInner,
  navigationTarget,
  allowModule,
  describeField,
  downloadName,
  MAX_DOWNLOAD,
  BRIDGE_VERSION,
  bridgeVersion,
  buildOuterDocument,
  dispatch,
  hostScriptSource,
  INERT_NAVIGATION,
  linkTarget,
  MAX_LINK,
  NO_PEER_CONNECTIONS,
  REPORT_FAILURE,
  reshapeRecord,
} from './host'

const META = { namespace: 'agent-sandbox', modules: ['agent-contact'] }

const context = (meta = META) => ({
  compose: {
    recordList: vi.fn().mockResolvedValue({ set: [], filter: {} }),
    recordRead: vi.fn(),
    recordReport: vi.fn(),
  },
  meta,
  namespaceID: '1',
  moduleIDs: { 'agent-contact': '2' },
})

describe('record reshaping', () => {
  it('keys values by field name', () => {
    expect(
      reshapeRecord({
        recordID: '1',
        ownedBy: '7',
        createdAt: 'then',
        values: [
          { name: 'name', value: 'Alice Novak' },
          { name: 'company', value: 'Acme' },
        ],
      }),
    ).toEqual({
      recordID: '1',
      ownedBy: '7',
      createdAt: 'then',
      values: { name: 'Alice Novak', company: 'Acme' },
    })
  })

  it('collects a repeated field into an array', () => {
    const { values } = reshapeRecord({
      values: [
        { name: 'tag', value: 'one' },
        { name: 'tag', value: 'two' },
        { name: 'tag', value: 'three' },
      ],
    })
    expect(values).toEqual({ tag: ['one', 'two', 'three'] })
  })

  it('leaves a field with nothing in it out entirely', () => {
    // The app-facing shape has no empty strings in it: a field the record does
    // not carry and one carrying '' read the same to a page.
    const { values } = reshapeRecord({
      values: [
        { name: 'name', value: 'Alice Novak' },
        { name: 'company', value: '' },
        { name: 'email', value: null },
      ],
    })
    expect(values).toEqual({ name: 'Alice Novak' })
  })
})

describe('module allowlist', () => {
  it('admits a module the source declares', () => {
    expect(allowModule(META, 'agent-contact')).toBeNull()
  })

  it('refuses one it does not, naming it', () => {
    expect(allowModule(META, 'Lead')).toBe('module "Lead" is not declared for this app')
  })

  it('refuses everything when the source declares nothing', () => {
    expect(allowModule(undefined, 'agent-contact')).toBe(
      'module "agent-contact" is not declared for this app',
    )
  })
})

describe('operation dispatch', () => {
  it('refuses an operation that is not in the table', async () => {
    const ctx = context()
    await expect(dispatch('records.purge', {}, ctx)).rejects.toThrow(
      'operation "records.purge" is not available to an app',
    )
  })

  it('answers context with where the host shows the app, and nothing where it says nothing', async () => {
    const where = { namespaceID: '1', pageID: '2', recordID: '3' }
    expect(await dispatch('context', {}, { ...context(), context: () => where })).toEqual(where)
    expect(await dispatch('context', {}, context())).toEqual({})
  })

  // The API calls the field a report groups by `dimension`, which is what an
  // author reading the tools is shown; a bridge taking only the plural dropped
  // it silently and the server answered "field dimensions is empty".
})

describe('outer document', () => {
  const build = source =>
    buildOuterDocument({
      source,
      bridgeScript: BRIDGE_SCRIPT,
      hostScript: hostScriptSource({ origin: 'https://human.test' }),
    })

  it('gives the app its own address as base, and cancels navigation before any app script runs', () => {
    const doc = buildOuterDocument({
      source: '<script>app()</script>',
      hostScript: '',
      bridgeScript: 'BRIDGE',
    })
    const inner = JSON.parse(
      doc.match(/window.__humanInner = (".*?")<\/script>/s)[1].replace(/<\\\//g, '</'),
    )
    expect(inner).toContain('<base href="about:srcdoc">')
    expect(inner.indexOf(INERT_NAVIGATION)).toBeGreaterThan(-1)
    expect(inner.indexOf(INERT_NAVIGATION)).toBeLessThan(inner.indexOf('BRIDGE'))
    expect(inner.indexOf('BRIDGE')).toBeLessThan(inner.indexOf('app()'))
  })

  // A page that throws draws its headings and stops, which reads as a working
  // page with no data in it. The reporter has to be first, or it misses the
  // very errors that stop the page before anything else runs.
  it('carries a failure reporter ahead of everything the page runs', () => {
    const doc = buildOuterDocument({
      source: '<script>boom()</script>',
      hostScript: '',
      bridgeScript: 'BRIDGE',
    })
    const inner = JSON.parse(
      doc.match(/window.__humanInner = (".*?")<\/script>/s)[1].replace(/<\\\//g, '</'),
    )
    expect(inner).toContain(REPORT_FAILURE)
    expect(inner.indexOf(REPORT_FAILURE)).toBeLessThan(inner.indexOf(INERT_NAVIGATION))
    expect(inner.indexOf(REPORT_FAILURE)).toBeLessThan(inner.indexOf('boom()'))
  })

  it('takes peer connections away before the bridge or any app script runs', () => {
    const doc = buildOuterDocument({
      source: '<script>app()</script>',
      hostScript: '',
      bridgeScript: 'BRIDGE',
    })
    const inner = JSON.parse(
      doc.match(/window.__humanInner = (".*?")<\/script>/s)[1].replace(/<\\\//g, '</'),
    )
    expect(inner.indexOf(REPORT_FAILURE)).toBeLessThan(inner.indexOf(NO_PEER_CONNECTIONS))
    expect(inner.indexOf(NO_PEER_CONNECTIONS)).toBeLessThan(inner.indexOf('BRIDGE'))
    expect(inner.indexOf(NO_PEER_CONNECTIONS)).toBeLessThan(inner.indexOf('app()'))
  })

  it('leaves the window no peer connection constructor', () => {
    const sandbox = {
      RTCPeerConnection() {},
      webkitRTCPeerConnection() {},
      RTCSessionDescription() {},
    }
    sandbox.window = sandbox
    runInContext(NO_PEER_CONNECTIONS, createContext(sandbox))
    expect('RTCPeerConnection' in sandbox).toBe(false)
    expect('webkitRTCPeerConnection' in sandbox).toBe(false)
  })

  it('denies itself child frames, which is what pins the app in place', () => {
    expect(build('<p>hello</p>')).toContain(
      `<meta http-equiv="Content-Security-Policy" content="frame-src 'none'">`,
    )
  })

  it('escapes a closing script tag in the source it carries', () => {
    const doc = build('<script>alert(1)</script>')
    expect(doc).not.toContain('alert(1)</script>')
    expect(doc).toContain(String.raw`alert(1)<\/script>`)
  })
})

describe('in-page bridge', () => {
  it('leaves one object however many copies of it the page runs', () => {
    // An app written to the MCP skill pastes the snippet itself and we prefix
    // it too, so a second evaluation has to be a no-op rather than a
    // SyntaxError that takes the page with it.
    const sandbox = {
      setTimeout: () => 0,
      clearTimeout: () => {},
      addEventListener: () => {},
      parent: { postMessage: () => {} },
    }
    sandbox.window = sandbox
    createContext(sandbox)

    runInContext(BRIDGE_SCRIPT, sandbox)
    const first = sandbox.human
    runInContext(BRIDGE_SCRIPT, sandbox)

    expect(first).toBeTypeOf('object')
    expect(sandbox.human).toBe(first)
  })

  it('outside @Human, answers from the sample data the page provides', async () => {
    // No port ever arrives: the handshake goes unanswered and its timer runs out.
    const sandbox = {
      setTimeout: fn => fn(),
      clearTimeout: () => {},
      addEventListener: () => {},
      parent: { postMessage: () => {} },
    }
    sandbox.window = sandbox
    sandbox.SAMPLE = {
      'records.list': () =>
        Promise.resolve({ records: [{ recordID: 's1', values: { name: 'sample row' } }] }),
    }
    createContext(sandbox)
    runInContext(BRIDGE_SCRIPT, sandbox)

    expect(await sandbox.human.ready).toBe(false)
    const list = await sandbox.human.records.list({ module: 'e2e_probes' })
    expect(list.records[0].values.name).toBe('sample row')
    await expect(sandbox.human.records.read({ module: 'e2e_probes' })).rejects.toThrow(
      'not connected',
    )
  })
})

describe('theme in the page', () => {
  const page = theme => {
    const props = {}
    const attrs = {}
    let onMessage = null
    const sandbox = {
      setTimeout: () => 0,
      clearTimeout: () => {},
      addEventListener: (type, fn) => {
        if (type === 'message') onMessage = fn
      },
      document: {
        documentElement: {
          style: { setProperty: (k, v) => (props[k] = v) },
          setAttribute: (k, v) => (attrs[k] = v),
        },
      },
      __humanTheme: theme,
    }
    sandbox.window = sandbox
    sandbox.parent = { postMessage: () => {} }
    createContext(sandbox)
    runInContext(BRIDGE_SCRIPT, sandbox)
    // Connects the page the way the outer frame does, and returns its port.
    const connect = () => {
      const port = { postMessage: () => {} }
      onMessage({ source: sandbox.parent, data: { type: 'human:port' }, ports: [port] })
      return port
    }
    return { props, attrs, connect }
  }

  it("sets @Human's colours on the root before the app draws", () => {
    const { props, attrs } = page({
      dark: true,
      vars: { '--human-bg': '#27272a', '--human-text': '#fafafa' },
    })
    expect(props).toEqual({ '--human-bg': '#27272a', '--human-text': '#fafafa' })
    expect(attrs['data-human-theme']).toBe('dark')
  })

  it('follows a switch between light and dark', () => {
    const { props, attrs, connect } = page({ dark: false, vars: { '--human-text': '#18181b' } })
    const port = connect()
    port.onmessage({
      data: { event: 'theme', payload: { dark: true, vars: { '--human-text': '#fafafa' } } },
    })
    expect(props['--human-text']).toBe('#fafafa')
    expect(attrs['data-human-theme']).toBe('dark')
  })

  it('leaves a page with no theme untouched', () => {
    const { props, attrs } = page(null)
    expect(props).toEqual({})
    expect(attrs).toEqual({})
  })

  it('is written into the page ahead of the bridge', () => {
    const doc = buildOuterDocument({
      source: '<p>app</p>',
      hostScript: '',
      bridgeScript: 'BRIDGE',
      theme: { dark: true, vars: { '--human-bg': '#000' } },
    })
    const inner = JSON.parse(
      doc.match(/window.__humanInner = (".*?")<\/script>/s)[1].replace(/<\\\//g, '</'),
    )
    expect(inner).toContain('window.__humanTheme = {"dark":true')
    expect(inner.indexOf('__humanTheme')).toBeLessThan(inner.indexOf('BRIDGE'))
  })
})

describe('bridge contract version', () => {
  it('reads the number the handshake in the page sends', () => {
    expect(bridgeVersion(`parent.postMessage({ type: 'human:hello', v: 1 }, '*')`)).toBe(1)
    expect(bridgeVersion(`parent.postMessage({ type: "human:hello", v:2 }, '*')`)).toBe(2)
  })

  it('treats a handshake that names no number as the first contract', () => {
    expect(bridgeVersion(`parent.postMessage({ type: 'human:hello' }, '*')`)).toBe(1)
  })

  it('gives a page with no bridge of its own the current contract', () => {
    expect(bridgeVersion('<h1>hi</h1>')).toBe(BRIDGE_VERSION)
  })

  it('ships the copy the shell prefixes at the current contract', () => {
    expect(bridgeVersion(BRIDGE_SCRIPT)).toBe(BRIDGE_VERSION)
  })
})

describe('typed values (contract 2)', () => {
  const fields = [
    { name: 'active', kind: 'Bool' },
    { name: 'archived', kind: 'Bool' },
    { name: 'amount', kind: 'Number' },
    { name: 'scores', kind: 'Number', multi: true },
    { name: 'name', kind: 'String' },
  ]
  const record = {
    recordID: '1',
    values: [
      { name: 'active', value: '1' },
      { name: 'archived', value: null },
      { name: 'amount', value: '12.50' },
      { name: 'scores', value: '3' },
      { name: 'scores', value: '4' },
      { name: 'name', value: 'Alice' },
    ],
  }

  it('makes a Bool true or false and always present, and a Number a number', () => {
    expect(reshapeRecord(record, fields, 2).values).toEqual({
      active: true,
      archived: false,
      amount: 12.5,
      scores: [3, 4],
      name: 'Alice',
    })
  })

  it('gives a Bool the store holds nothing for false, not absent', () => {
    expect(reshapeRecord({ values: [] }, fields, 2).values).toEqual({
      active: false,
      archived: false,
    })
  })

  it('leaves the first contract exactly as it was', () => {
    expect(reshapeRecord(record, fields, 1).values).toEqual({
      active: '1',
      amount: '12.50',
      scores: ['3', '4'],
      name: 'Alice',
    })
  })
})

describe('handing the viewer a file', () => {
  it('keeps the app to one file name', () => {
    expect(downloadName('leads.csv')).toBe('leads.csv')
    expect(downloadName('../../etc/passwd')).toBe('-..-etc-passwd')
    expect(downloadName('  ')).toBe('download.txt')
    expect(downloadName('.bashrc')).toBe('bashrc')
  })

  it('passes the file to the shell, which is the only one that can save it', async () => {
    const ctx = { ...context(), download: vi.fn() }
    await expect(dispatch('download', { name: 'a/b.csv', text: 'x,y' }, ctx)).resolves.toBe(true)
    expect(ctx.download).toHaveBeenCalledWith('a-b.csv', 'x,y')
  })

  it('refuses one too large to be worth handing over', async () => {
    const ctx = { ...context(), download: vi.fn() }
    await expect(
      dispatch('download', { name: 'big.csv', text: 'x'.repeat(MAX_DOWNLOAD + 1) }, ctx),
    ).rejects.toThrow('at most')
    expect(ctx.download).not.toHaveBeenCalled()
  })
})

describe('what the app may read about its modules', () => {
  const fields = [
    { name: 'name', label: 'Full name', kind: 'String' },
    {
      name: 'status',
      kind: 'Select',
      options: { options: [{ value: 'lead', text: 'Lead' }, { value: 'active' }] },
    },
    { name: 'tags', kind: 'String', multi: true },
  ]

  it('describes a field by what it is called and what it may hold', () => {
    expect(describeField(fields[0])).toEqual({
      name: 'name',
      label: 'Full name',
      kind: 'String',
      multi: false,
    })
    // An option with no text of its own is known by its value, and carries its
    // wording under both names — `text` is what the module calls it, `label` is
    // what every other field here is called.
    expect(describeField(fields[1]).options).toEqual([
      { value: 'lead', text: 'Lead', label: 'Lead' },
      { value: 'active', text: 'active', label: 'active' },
    ])
    expect(describeField(fields[2]).multi).toBe(true)
  })
})

describe('sandbox policy', () => {
  it('admits a listed origin for script, style, font and image, never for a network call', () => {
    const csp = cspInner(['https://cdn.jsdelivr.net', 'https://fonts.gstatic.com'])
    expect(csp).toContain(
      "script-src 'unsafe-inline' https://cdnjs.cloudflare.com https://cdn.jsdelivr.net https://fonts.gstatic.com;",
    )
    expect(csp).toContain("style-src 'unsafe-inline' https://cdn.jsdelivr.net")
    expect(csp).toContain('font-src data: https://cdn.jsdelivr.net')
    expect(csp).toContain('img-src data: https://cdn.jsdelivr.net')
    expect(csp).toContain("connect-src 'none'")
  })

  it('drops anything that is not a bare https origin', () => {
    const csp = cspInner([
      'http://plain.test',
      'https://x.test; connect-src *',
      'https://*.test',
      'https://ok.test"',
    ])
    expect(csp).toBe(cspInner())
  })

  it('leaves cdnjs out when its project version has switched it off', () => {
    const csp = cspInner(['https://cdn.jsdelivr.net'], { cdnjs: false })
    expect(csp).toContain("script-src 'unsafe-inline' https://cdn.jsdelivr.net;")
    expect(csp).not.toContain('cdnjs')
    expect(cspInner()).toContain('https://cdnjs.cloudflare.com')
  })
})

describe('navigation', () => {
  it('takes a page, or a module with the record to open', () => {
    expect(navigationTarget({ page: 'board' })).toEqual({ page: 'board', module: '', recordID: '' })
    expect(navigationTarget({ module: 'task', recordID: 42 })).toEqual({
      page: '',
      module: 'task',
      recordID: '42',
    })
  })

  it('refuses what names no single place', () => {
    expect(() => navigationTarget({})).toThrow('needs a page')
    expect(() => navigationTarget({ page: 'a', module: 'b' })).toThrow('not both')
    expect(() => navigationTarget({ module: 'task' })).toThrow('name it with recordID')
    expect(() => navigationTarget({ page: 'a', recordID: '1 or 1' })).toThrow('not a record ID')
  })

  it('hands the target to the shell', async () => {
    const ctx = { ...context(), navigate: vi.fn() }
    await dispatch('navigate', { page: 'board' }, ctx)
    expect(ctx.navigate).toHaveBeenCalledWith({ page: 'board', module: '', recordID: '' })
  })
})

describe('when the viewer is asked', () => {
  const gate = (mode, answer = true) => {
    const ask = vi.fn().mockResolvedValue(answer)
    let current = mode
    const g = consentGate(() => current, ask)
    return { g, ask, set: m => (current = m) }
  }

  it('asks once per open page by default, and keeps a refusal', async () => {
    for (const mode of [undefined, '', 'once']) {
      const { g, ask } = gate(mode)
      expect(await Promise.all([g(), g()])).toEqual([true, true])
      expect(await g()).toBe(true)
      expect(ask).toHaveBeenCalledTimes(1)
    }

    const { g, ask } = gate('once', false)
    expect(await g()).toBe(false)
    expect(await g()).toBe(false)
    expect(ask).toHaveBeenCalledTimes(1)
  })

  it('asks again once the page is built again', async () => {
    const { g, ask } = gate('once')
    await g()
    g.reset()
    await g()
    expect(ask).toHaveBeenCalledTimes(2)
  })

  it('asks before every call when told to always ask', async () => {
    const { g, ask } = gate('always')
    await g()
    await g()
    await g()
    expect(ask).toHaveBeenCalledTimes(3)
  })

  it('agrees without asking when told never to ask', async () => {
    const { g, ask } = gate('never')
    expect(await g()).toBe(true)
    expect(await g()).toBe(true)
    expect(ask).not.toHaveBeenCalled()
  })

  it('follows the declaration as it stands at each call', async () => {
    const { g, ask, set } = gate('never')
    await g()
    set('always')
    await g()
    expect(ask).toHaveBeenCalledTimes(1)
  })
})

describe('page refresh', () => {
  it('tells the host when the app asks for the page to catch up', async () => {
    const changed = vi.fn()
    expect(await dispatch('refresh', {}, { changed })).toBe(true)
    expect(changed).toHaveBeenCalledOnce()
    await dispatch('toast', { message: 'x' }, { changed, toast: vi.fn() })
    expect(changed).toHaveBeenCalledOnce()
  })
})

describe('chatbots', () => {
  const chatCtx = () => ({
    ...context({ ...META, chatbots: ['support'] }),
    openChatbot: vi.fn().mockResolvedValue(undefined),
    closeChatbot: vi.fn(),
  })

  it('opens and closes a declared chatbot through the shell', async () => {
    const ctx = chatCtx()
    expect(await dispatch('chatbot.open', { chatbot: 'support' }, ctx)).toBe(true)
    expect(ctx.openChatbot).toHaveBeenCalledWith('support')
    await dispatch('chatbot.close', { chatbot: 'support' }, ctx)
    expect(ctx.closeChatbot).toHaveBeenCalledWith('support')
  })

  it('refuses a chatbot the app did not declare', async () => {
    const ctx = chatCtx()
    await expect(dispatch('chatbot.open', { chatbot: 'sales' }, ctx)).rejects.toThrow(
      'not declared',
    )
    await expect(dispatch('chatbot.open', {}, ctx)).rejects.toThrow('needs the handle')
    expect(ctx.openChatbot).not.toHaveBeenCalled()
  })
})

describe('shell calls', () => {
  it('shows a toast in the severity asked, and info for anything else', async () => {
    const ctx = { ...context(), toast: vi.fn() }
    await dispatch('toast', { message: 'saved', severity: 'success' }, ctx)
    await dispatch('toast', { message: 'hm', severity: 'shout' }, ctx)
    expect(ctx.toast.mock.calls).toEqual([
      ['success', 'saved', ''],
      ['info', 'hm', ''],
    ])
    await expect(dispatch('toast', {}, ctx)).rejects.toThrow('needs a message')
  })

  it('asks the viewer through @Human and hands back the answer', async () => {
    const ctx = {
      ...context(),
      ask: vi.fn().mockResolvedValueOnce(true).mockResolvedValueOnce('Ana'),
    }
    expect(await dispatch('confirm', { message: 'Sure?' }, ctx)).toBe(true)
    expect(await dispatch('prompt', { message: 'Name?', value: 'A' }, ctx)).toBe('Ana')
    expect(ctx.ask.mock.calls[1]).toEqual(['prompt', { message: 'Name?', title: '', value: 'A' }])
  })

  it('bounds what an app puts in @Human chrome', async () => {
    const ctx = { ...context(), setTitle: vi.fn() }
    await dispatch('title', { text: 'x'.repeat(900) }, ctx)
    expect(ctx.setTitle.mock.calls[0][0]).toHaveLength(500)
  })

  it('opens a record of a declared module only', async () => {
    const ctx = { ...context(), openRecord: vi.fn() }
    await dispatch('records.open', { module: 'agent-contact', recordID: '5' }, ctx)
    expect(ctx.openRecord).toHaveBeenCalledWith({
      module: 'agent-contact',
      recordID: '5',
      edit: false,
    })
    await expect(dispatch('records.open', { module: 'Lead', recordID: '5' }, ctx)).rejects.toThrow(
      'not declared',
    )
    await expect(dispatch('records.open', { module: 'agent-contact' }, ctx)).rejects.toThrow(
      'needs the recordID',
    )
  })
})

describe('links', () => {
  const ORIGIN = 'https://human.test'

  it('opens a full address, and says whether it is @Human, a site or an app', () => {
    expect(linkTarget(' https://example.com/a?b=1 ', ORIGIN)).toEqual({
      url: 'https://example.com/a?b=1',
      kind: 'site',
    })
    expect(linkTarget('http://example.com', ORIGIN).kind).toBe('site')
    expect(linkTarget('https://human.test/compose/ns', ORIGIN).kind).toBe('human')
    expect(linkTarget('mailto:ana@example.com', ORIGIN).kind).toBe('app')
    expect(linkTarget('TEL:+38612345', ORIGIN)).toEqual({ url: 'tel:+38612345', kind: 'app' })
  })

  it('refuses anything that is not a full web, mail or phone address', () => {
    for (const bad of [
      'details.html',
      '//example.com',
      'javascript:alert(1)',
      'data:text/html,x',
      'ftp://example.com',
      '',
      undefined,
    ]) {
      expect(() => linkTarget(bad, ORIGIN), String(bad)).toThrow('not a link @Human opens')
    }
    expect(() => linkTarget(`https://example.com/${'a'.repeat(MAX_LINK)}`, ORIGIN)).toThrow(
      `at most ${MAX_LINK}`,
    )
  })

  it('opens nothing unless the app allows links', async () => {
    const openLink = vi.fn()
    const ctx = { ...context(), origin: ORIGIN, openLink }
    await expect(dispatch('open', { url: 'https://example.com' }, ctx)).rejects.toThrow(
      'does not allow links',
    )
    expect(openLink).not.toHaveBeenCalled()
  })

  it('hands the shell what to open and answers whether it opened', async () => {
    const openLink = vi.fn().mockResolvedValueOnce(true).mockResolvedValueOnce(false)
    const ctx = { ...context({ ...META, links: true }), origin: ORIGIN, openLink }
    expect(await dispatch('open', { url: 'https://example.com' }, ctx)).toBe(true)
    expect(await dispatch('open', { url: 'https://example.com' }, ctx)).toBe(false)
    expect(openLink).toHaveBeenCalledWith({ url: 'https://example.com/', kind: 'site' })
    await expect(dispatch('open', { url: 'x.html' }, ctx)).rejects.toThrow('not a link')
    expect(openLink).toHaveBeenCalledTimes(2)
  })

  // The page's own document, with the script that keeps it from navigating.
  function page(body) {
    const dom = new JSDOM(`<!doctype html><body>${body}</body>`, { runScripts: 'outside-only' })
    dom.window.postMessage = vi.fn()
    dom.window.eval(INERT_NAVIGATION)
    const click = async id => {
      const event = new dom.window.MouseEvent('click', { bubbles: true, cancelable: true })
      dom.window.document.getElementById(id).dispatchEvent(event)
      await new Promise(resolve => dom.window.setTimeout(resolve, 5))
      return event
    }
    return { posted: dom.window.postMessage, click, window: dom.window }
  }

  it('hands a clicked link to the shell instead of following it', async () => {
    const { posted, click } = page('<a id="site" href="https://example.com/x">x</a>')
    expect((await click('site')).defaultPrevented).toBe(true)
    expect(posted).toHaveBeenCalledWith({ type: 'human:link', url: 'https://example.com/x' }, '*')
  })

  it('leaves a link alone that the page cancels, and anchors and handlers to the page', async () => {
    const { posted, click, window } = page(`
      <a id="handled" href="https://example.com">h</a>
      <a id="anchor" href="#below">a</a>
      <a id="script" href="javascript:void(0)">s</a>`)
    window.document.getElementById('handled').addEventListener('click', e => e.preventDefault())

    await click('handled')
    expect((await click('anchor')).defaultPrevented).toBe(false)
    expect((await click('script')).defaultPrevented).toBe(true)
    expect(posted).not.toHaveBeenCalled()
  })
})

describe('fields', () => {
  it('reads multi-value from the name the API uses', () => {
    expect(describeField({ name: 'tags', kind: 'String', isMulti: true }).multi).toBe(true)
  })
})

// A record ID is written into the request path, so `../` in one would reach
// another module, the namespace, or any endpoint the viewer may call.
describe('inOwnProject', () => {
  const taqs = [
    { handle: 'make_audit', projectID: '11', id: 'a' },
    { handle: 'make_audit', projectID: '22', id: 'b' },
    { handle: 'make_audit', projectID: '0', id: 'global' },
  ]

  it('picks what a handle names in the app’s own project', () => {
    expect(inOwnProject(taqs, 'make_audit', '22').id).toBe('b')
    expect(inOwnProject(taqs, 'make_audit', '11').id).toBe('a')
  })

  it('keeps an app outside any project to what is outside one', () => {
    expect(inOwnProject(taqs, 'make_audit', '0').id).toBe('global')
    expect(inOwnProject(taqs, 'make_audit', undefined).id).toBe('global')
  })

  it('finds nothing in another project', () => {
    expect(inOwnProject(taqs, 'make_audit', '33')).toBeUndefined()
    expect(inOwnProject(null, 'make_audit', '11')).toBeUndefined()
  })
})
