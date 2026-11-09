import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../shell'
import flow, {
  addField,
  addStep,
  adminsOf,
  applySteps,
  buildStep,
  chatbotPayload,
  conversationProblem,
  fieldName,
  finalIdentity,
  guessType,
  handleProblem,
  isAdminRole,
  journeyProblem,
  messageHtml,
  mixHex,
  originsOf,
  originsProblem,
  paletteColors,
  parseOrigin,
  patchField,
  pickPreset,
  projectInk,
  rebaseDraft,
  removeField,
  removeStep,
  renameStep,
  resolve,
  resultNote,
  retypeStep,
  runAsWarning,
  seedDraft,
  setMessage,
} from './chatbots'

// The English bundle, so assertions read what a person reads.
const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const t = (key, params = {}, count) => {
  const raw = key
    .split('.')
    .slice(1)
    .reduce((node, k) => node?.[k], locale)
  if (typeof raw !== 'string') throw new Error(`missing ${key}`)
  let text = raw
  if (raw.includes(' | ')) {
    const forms = raw.split(' | ')
    const n = count ?? params.count
    text = forms.length === 3 ? forms[Math.min(n, 2)] : forms[n === 1 ? 0 : 1]
  }
  return text
    .replace(/\{'@'\}/g, '@')
    .replace(/\{(\w+)\}/g, (_, k) => String(params[k] ?? (k === 'n' ? count : '')))
}

const live = (extra = {}) => ({
  chatbots: [],
  agents: [
    { agentID: '70', meta: { short: 'Question Agent' } },
    { agentID: '71', handle: 'lookup' },
  ],
  taqs: [
    { automationID: '700', meta: { short: 'Open a case' } },
    { automationID: '701', handle: 'notify-team' },
  ],
  admins: ['1', 1, '9'],
  ink: '#1f6feb',
  ...extra,
})

const draftOf = (changes = {}, extra = {}) => ({ ...seedDraft(live(extra)), ...changes })

// A draft whose steps all pass their gates.
const filled = (changes = {}, extra = {}) => {
  let d = draftOf({ preset: 'qualify', ...changes }, extra)
  d = { ...d, ...setMessage(d, t, 0, 'Hello there.\nWe answer within a day.\n\nRead on.') }
  d = { ...d, ...addField(d, t, 1, 'Email address') }
  d = { ...d, ...patchField(d, t, 1, 0, { type: 'email', required: true }) }
  d = { ...d, ...addField(d, t, 1, 'Case reference') }
  return d
}

describe('seeding', () => {
  it('opens on the first preset and the first agent, running as nobody', () => {
    const d = seedDraft(live())
    const r = resolve(d, t)
    expect(r.preset).toBe('answer')
    expect(r.name).toBe('Support assistant')
    expect(r.handle).toBe('support_assistant')
    expect(r.agent).toEqual({ id: '70', name: 'Question Agent' })
    expect(r.runAs).toBe('')
    expect(r.runAsName).toBe('')
    expect(r.runAsAdmin).toBe(false)
    expect(d.admins).toEqual(['1', '9'])
    expect(d.taqs).toEqual([
      { id: '700', name: 'Open a case' },
      { id: '701', name: 'notify-team' },
    ])
  })

  it('keeps earlier choices, forgets an agent or a TAQ that is gone and an earlier attempt', () => {
    const d = seedDraft(live({ agents: [], taqs: [{ automationID: '700' }] }), {
      name: 'Kept',
      agentID: '70',
      before: '701',
      after: '700',
      tried: ['kept'],
    })
    expect(d.name).toBe('Kept')
    expect(d.agentID).toBeUndefined()
    expect(d.before).toBeUndefined()
    expect(d.after).toBe('700')
    expect(d.tried).toBeUndefined()
  })
})

describe('presets', () => {
  it('seed the journey, the handoff, the TTL and the name', () => {
    const r = resolve(draftOf({ preset: 'qualify' }), t)
    expect(r.steps.map(s => [s.name, s.type])).toEqual([
      ['Welcome', 'static_message'],
      ['Your details', 'form'],
      ['Conversation', 'conversation'],
    ])
    expect(r.steps[1].submitLabel).toBe('Continue')
    expect([r.handoff, r.ttl, r.name]).toEqual([true, '2h', 'Front desk'])
    const announce = resolve(draftOf({ preset: 'announce' }), t)
    expect([announce.handoff, announce.ttl, announce.name, announce.hasConversation]).toEqual([
      false,
      '24h',
      'Notice bot',
      false,
    ])
    expect(resolve(draftOf({ preset: 'collect' }), t).ttl).toBe('8h')
  })

  it('picking one resets what it seeds, and keeps the rest', () => {
    const d = draftOf({ preset: 'qualify', name: 'Mine', ttl: '1h', handoff: false, brief: 'b' })
    const edited = { ...d, ...removeStep(d, t, 0), ...pickPreset('collect') }
    const r = resolve(edited, t)
    expect(r.name).toBe('Intake assistant')
    expect(r.ttl).toBe('8h')
    expect(r.handoff).toBe(true)
    expect(r.steps.length).toBe(2)
    expect(r.brief).toBe('b')
  })

  it('tag each card with its step count, and show no idea chips', () => {
    const s = buildStep(1, { draft: draftOf(), set: () => {}, t })
    expect(s.kind).toBe('prompt')
    expect(s.props.cards.map(c => c.tag)).toEqual(['1 step', '3 steps', '2 steps', '2 steps'])
    expect(s.props.ideas).toBeUndefined()
  })
})

describe('identity', () => {
  const taken = [{ chatbotID: '1', handle: 'front_desk', name: 'Front desk' }]

  it('derives the handle from the name, numbered past other chatbots', () => {
    const r = resolve(draftOf({ preset: 'qualify' }, { chatbots: taken }), t)
    expect(r.handle).toBe('front_desk_2')
  })

  it('validates a typed handle', () => {
    const d = draftOf({}, { chatbots: taken })
    expect(handleProblem(resolve({ ...d, handle: '' }, t), d.chatbots)).toBe('required')
    expect(handleProblem(resolve({ ...d, handle: '1bad' }, t), d.chatbots)).toBe('invalid')
    expect(handleProblem(resolve({ ...d, handle: 'a' }, t), d.chatbots)).toBe('invalid')
    expect(handleProblem(resolve({ ...d, handle: 'Front_Desk' }, t), d.chatbots)).toBe('taken')
    expect(handleProblem(resolve({ ...d, handle: 'front.desk_2' }, t), d.chatbots)).toBe('')
  })

  it('appends " 2" to a name that is taken, and moves a derived handle with it', () => {
    const r = resolve(draftOf({ name: 'front desk' }, { chatbots: taken }), t)
    expect(finalIdentity(r, taken)).toEqual({ name: 'front desk 2', handle: 'front_desk_2' })
    const typed = resolve(draftOf({ name: 'Front desk', handle: 'desk' }, { chatbots: taken }), t)
    expect(finalIdentity(typed, taken)).toEqual({ name: 'Front desk 2', handle: 'desk' })
  })

  it('gates on a missing name, a bad handle and unusable origins', () => {
    const gate = changes => buildStep(2, { draft: draftOf(changes), set: () => {}, t })
    expect(gate({}).gate).toBe(false)
    expect(gate({ name: ' ' }).gateNote).toBe('Give the chatbot a name.')
    expect(gate({ handle: '-x' }).gateNote).toMatch(/^A handle starts with a letter/)
    expect(gate({ origins: 'these' }).gateNote).toBe(
      'Add at least one site, or choose another option for allowed origins.',
    )
    expect(gate({ origins: 'these', originList: ['example.com/shop'] }).gateNote).toBe(
      'Not an origin: example.com/shop. Write each one as https://host, with no path.',
    )
    expect(gate({ origins: 'these', originList: ['example.com'] }).gate).toBe(false)
    expect(gate({ origins: 'these', originList: ['https://example.com'] }).gate).toBe(false)
  })

  it('shows the sites field only for These sites', () => {
    const keys = changes =>
      buildStep(2, { draft: draftOf(changes), set: () => {}, t }).props.fields.map(f => f.key)
    expect(keys({})).toEqual(['name', 'handle', 'enabled', 'ttl', 'origins'])
    expect(keys({ origins: 'these' })).toContain('originList')
  })
})

describe('origins', () => {
  it('reads a site as its origin', () => {
    expect(parseOrigin('https://Example.com/')).toBe('https://example.com')
    expect(parseOrigin('http://localhost:8080')).toBe('http://localhost:8080')
    expect(parseOrigin('https://example.com:443')).toBe('https://example.com')
  })

  it('reads a bare domain as its https origin', () => {
    expect(parseOrigin('example.com')).toBe('https://example.com')
    expect(parseOrigin(' Shop.Example.com/ ')).toBe('https://shop.example.com')
    expect(parseOrigin('shop.example.com:8443')).toBe('https://shop.example.com:8443')
  })

  it('refuses what is not an http(s) origin', () => {
    for (const bad of [
      'shop',
      'example.com/path',
      'ftp://example.com',
      'https://example.com/path',
      'https://example.com?q=1',
      'https://user:pw@example.com',
      'https://',
      '*',
    ])
      expect(parseOrigin(bad)).toBeNull()
  })

  it('maps each choice onto the allowed origins', () => {
    expect(originsOf('none', ['https://a.com'])).toEqual({ allowed: [], invalid: [] })
    expect(originsOf('any')).toEqual({ allowed: ['*'], invalid: [] })
    expect(originsOf('these', ['https://a.com/', 'HTTPS://A.COM', 'a.com', 'b.com/x'])).toEqual({
      allowed: ['https://a.com'],
      invalid: ['b.com/x'],
    })
  })

  it('normalises what is typed as it is added', () => {
    const changes = []
    const s = buildStep(2, {
      draft: draftOf({ origins: 'these' }),
      set: c => changes.push(c),
      t,
    })
    s.on.change('originList', ['https://Shop.example.com/', 'shop'])
    expect(changes[0]).toEqual({ originList: ['https://shop.example.com', 'shop'] })
    expect(originsProblem(resolve(draftOf({ origins: 'these', originList: ['x'] }), t))).toBe(
      'invalid',
    )
  })
})

describe('the journey', () => {
  it('guesses a new step’s type from its name', () => {
    expect(guessType('Case reference')).toBe('form')
    expect(guessType('Confirm')).toBe('form')
    expect(guessType('Live chat')).toBe('conversation')
    expect(guessType('Talk it over')).toBe('conversation')
    expect(guessType('Goodbye')).toBe('static_message')
  })

  it('adds, renames, retypes and removes steps, starting from the preset’s', () => {
    let d = draftOf({ preset: 'answer' })
    d = { ...d, ...addStep(d, t, 'Your reference') }
    d = { ...d, ...renameStep(d, t, 0, 'Chat') }
    d = { ...d, ...retypeStep(d, t, 1, 'static_message') }
    d = { ...d, ...retypeStep(d, t, 1, 'nonsense') }
    const r = resolve(d, t)
    expect(r.steps.map(s => [s.key, s.name, s.type])).toEqual([
      ['s1', 'Chat', 'conversation'],
      ['s2', 'Your reference', 'static_message'],
    ])
    d = { ...d, ...removeStep(d, t, 0) }
    expect(resolve(d, t).steps.map(s => s.key)).toEqual(['s2'])
  })

  it('makes a field’s name from its label once, unique within the form', () => {
    expect(fieldName('Email address')).toBe('email_address')
    expect(fieldName('  ')).toBe('field')
    expect(fieldName('1st choice')).toBe('field_1st_choice')
    expect(fieldName('Email', [{ name: 'email' }, { name: 'email_2' }])).toBe('email_3')
    let d = draftOf({ preset: 'collect' })
    d = { ...d, ...addField(d, t, 0, 'Email') }
    d = { ...d, ...addField(d, t, 0, 'email') }
    d = { ...d, ...patchField(d, t, 0, 0, { label: 'Work email' }) }
    const fields = resolve(d, t).steps[0].fields
    expect(fields.map(f => [f.key, f.name, f.label])).toEqual([
      ['f1', 'email', 'Work email'],
      ['f2', 'email_2', 'email'],
    ])
    d = { ...d, ...removeField(d, t, 0, 0) }
    expect(resolve(d, t).steps[0].fields.map(f => f.name)).toEqual(['email_2'])
  })

  it('gates on no steps, a nameless step, a message without text and a form without fields', () => {
    const problem = d => journeyProblem(resolve(d, t).steps)
    const d = draftOf({ preset: 'qualify' })
    expect(problem(d)).toEqual({ problem: 'message', n: 1 })
    const texted = { ...d, ...setMessage(d, t, 0, 'Hi') }
    expect(problem(texted)).toEqual({ problem: 'fields', n: 2 })
    const asked = { ...texted, ...addField(texted, t, 1, 'Name') }
    expect(problem(asked)).toBeNull()
    expect(problem({ ...asked, ...patchField(asked, t, 1, 0, { label: ' ' }) })).toEqual({
      problem: 'fieldLabel',
      n: 2,
    })
    expect(problem({ ...asked, ...renameStep(asked, t, 2, '') })).toEqual({ problem: 'name', n: 3 })
    expect(problem({ ...d, steps: [] })).toEqual({ problem: 'empty', n: 0 })
    const s = buildStep(3, { draft: d, set: () => {}, t })
    expect(s.kind).toBe('journey')
    expect(s.gateNote).toBe('Step 1 is a Message with no text yet — write what it says.')
    expect(s.props.rows[0].error).toBe(s.gateNote)
    expect(buildStep(3, { draft: asked, set: () => {}, t }).gate).toBe(false)
  })

  it('writes a message’s text as paragraphs, escaped', () => {
    expect(messageHtml('Hi <b>you</b>\nline two\n\n  Second & last  ')).toBe(
      '<p>Hi &lt;b&gt;you&lt;/b&gt;<br>line two</p><p>Second &amp; last</p>',
    )
    expect(messageHtml('   ')).toBe('')
  })
})

describe('the conversation', () => {
  it('is skipped, with a note, when the journey has no conversation', () => {
    const s = buildStep(4, { draft: draftOf({ preset: 'announce' }), set: () => {}, t })
    expect(s.gate).toBe(false)
    expect(s.props.fields).toEqual([])
    expect(s.blurb).toMatch(/^This journey has no Conversation step/)
  })

  it('gates on no agents, no agent picked and no one to run as', () => {
    const none = draftOf({}, { agents: [] })
    expect(conversationProblem(resolve(none, t), none.agents)).toBe('noAgents')
    const s = buildStep(4, { draft: none, set: () => {}, t })
    expect(s.gate).toBe(true)
    expect(s.props.notes[0]).toMatch(/^This project has no agents yet/)
    const d = draftOf()
    expect(conversationProblem(resolve({ ...d, agentID: 'gone' }, t), d.agents)).toBe('agent')
    expect(conversationProblem(resolve({ ...d, runAs: '' }, t), d.agents)).toBe('runAs')
    expect(conversationProblem(resolve({ ...d, runAs: '12' }, t), d.agents)).toBe('')
  })

  it('picks nobody to run as, and stays gated until someone is picked', () => {
    const d = draftOf()
    expect(conversationProblem(resolve(d, t), d.agents)).toBe('runAs')
    const s = buildStep(4, { draft: d, set: () => {}, t })
    expect(s.gate).toBe(true)
    expect(s.gateNote).toBe('Choose the person the agent runs as.')
    expect(s.props.fields.find(f => f.key === 'runAs')).toMatchObject({
      value: '',
      error: 'Choose the person the agent runs as.',
    })
    const earlier = seedDraft(live(), { preset: 'qualify' })
    expect(resolve(earlier, t).runAs).toBe('')
    const picked = buildStep(4, {
      draft: { ...d, runAs: '12', runAsName: 'Ana' },
      set: () => {},
      t,
    })
    expect(picked.gate).toBe(false)
  })

  it('warns, without gating, when the account holds an administrator role', () => {
    const admin = draftOf({ runAs: '9', runAsName: 'Dev Agent' })
    const r = resolve(admin, t)
    expect(r.runAsAdmin).toBe(true)
    const s = buildStep(4, { draft: admin, set: () => {}, t })
    expect(s.gate).toBe(false)
    expect(s.props.warning).toEqual({
      text: "Visitors to the website would see whatever Dev Agent can see — including other projects' data. Pick an account that only holds this project's end-user roles.",
      note: 'No such account yet? Create a low-access one in Build › End-users.',
    })
    const review = buildStep(7, { draft: admin, set: () => {}, t }).props.rows
    const row = review.find(x => x.key === 'runAsAdmin')
    expect(row).toMatchObject({ label: 'Visitor access', step: 4, warn: true })
    expect(row.value).toBe(`${s.props.warning.text} ${s.props.warning.note}`)
    expect(review.findIndex(x => x.key === 'runAsAdmin')).toBe(
      review.findIndex(x => x.key === 'conversation') + 1,
    )
  })

  it('does not warn about an account without an administrator role, or with no conversation', () => {
    const plain = draftOf({ runAs: '12', runAsName: 'Ana Novak' })
    expect(resolve(plain, t).runAsAdmin).toBe(false)
    expect(buildStep(4, { draft: plain, set: () => {}, t }).props.warning).toBeNull()
    const rows = buildStep(7, { draft: plain, set: () => {}, t }).props.rows
    expect(rows.some(x => x.key === 'runAsAdmin' || x.warn)).toBe(false)
    const announce = draftOf({ preset: 'announce', runAs: '9' })
    expect(runAsWarning(t, resolve(announce, t))).toBeNull()
    expect(runAsWarning(t, resolve(draftOf(), t))).toBeNull()
  })

  it('counts bypass roles and the platform administrator role, not project roles', () => {
    expect(isAdminRole({ handle: 'super-admin' })).toBe(true)
    expect(isAdminRole({ handle: 'admin', projectID: '0' })).toBe(true)
    expect(isAdminRole({ handle: 'my-bypass', isBypass: true })).toBe(true)
    expect(isAdminRole({ handle: 'admin', projectID: '55' })).toBe(false)
    expect(isAdminRole({ handle: 'security-admin' })).toBe(false)
    expect(isAdminRole({ handle: 'authenticated' })).toBe(false)
  })

  it('reads who holds an administrator role, and nobody when it cannot', async () => {
    const systemAPI = {
      roleList: vi.fn(async () => ({
        set: [
          { roleID: '1', handle: 'super-admin', isBypass: true },
          { roleID: '2', handle: 'admin' },
          { roleID: '3', handle: 'authenticated' },
          { roleID: '4', handle: 'admin', projectID: '55' },
        ],
      })),
      roleMemberList: vi.fn(async ({ roleID }) => ({ 1: ['9', '10'], 2: ['10', 11] })[roleID]),
    }
    expect(await adminsOf(systemAPI)).toEqual(['9', '10', '11'])
    expect(systemAPI.roleMemberList.mock.calls.map(c => c[0])).toEqual([
      { roleID: '1' },
      { roleID: '2' },
    ])
    expect(await adminsOf({ roleList: vi.fn().mockRejectedValue(new Error('denied')) })).toEqual([])
  })

  it('keeps the picked person’s name, and maps None to no TAQ', () => {
    const changes = []
    const s = buildStep(4, { draft: draftOf(), set: c => changes.push(c), t })
    expect(s.props.fields.map(f => [f.key, f.type])).toEqual([
      ['agentID', 'select'],
      ['runAs', 'user'],
      ['placeholder', 'text'],
      ['before', 'select'],
      ['after', 'select'],
    ])
    s.on.change('runAs', '12')
    s.on.change('runAs', '12', 'Ana Novak')
    s.on.change('runAs', null)
    s.on.change('before', '700')
    s.on.change('after', 'none')
    expect(changes).toEqual([
      { runAs: '12', runAsName: '12' },
      { runAs: '12', runAsName: 'Ana Novak' },
      { runAs: '', runAsName: '' },
      { before: '700' },
      { after: '' },
    ])
  })
})

describe('the handoff', () => {
  it('offers its automations only while it is on', () => {
    const keys = d => buildStep(5, { draft: d, set: () => {}, t }).props.fields.map(f => f.key)
    expect(keys(draftOf())).toEqual(['handoff', 'onRequested', 'onAccepted'])
    expect(keys(draftOf({ preset: 'announce' }))).toEqual(['handoff'])
  })
})

describe('the palette', () => {
  it('is the project’s colour, or @Human’s navy', () => {
    expect(projectInk({ meta: { color: 'teal' } })).toBe('#0d9488')
    expect(projectInk({ meta: { color: 'nope' } })).toBe('#09344E')
    expect(projectInk({})).toBe('#09344E')
  })

  it('mixes colours', () => {
    expect(mixHex('#000000', '#ffffff', 0.5)).toBe('#808080')
    expect(mixHex('#0d9488', '#000000', 0)).toBe('#0d9488')
    expect(mixHex('#fff', '#000', 1)).toBe('#000000')
  })

  it('sets every colour of each palette', () => {
    const ink = '#0d9488'
    expect(paletteColors('ink', ink)).toEqual({
      header: ink,
      headerText: '#ffffff',
      background: '#ffffff',
      text: '#111827',
      userBubble: ink,
      agentBubble: '#f4f4f5',
      primary: ink,
      primaryText: '#ffffff',
    })
    const inverse = paletteColors('inverse', ink)
    expect(inverse.background).toBe(ink)
    expect(inverse.text).toBe('#ffffff')
    expect(inverse.primaryText).toBe(ink)
    expect(inverse.header).toBe(mixHex(ink, '#000000', 0.3))
    expect(paletteColors('contrast', ink).header).toBe('#000000')
    for (const p of ['ink', 'inverse', 'contrast'])
      expect(Object.keys(paletteColors(p, ink)).sort()).toEqual(
        [
          'agentBubble',
          'background',
          'header',
          'headerText',
          'primary',
          'primaryText',
          'text',
          'userBubble',
        ].sort(),
      )
  })
})

describe('the create payload', () => {
  it('maps every choice onto the chatbot', () => {
    const d = filled({
      name: 'Desk',
      ttl: '8h',
      enabled: false,
      origins: 'these',
      originList: ['https://shop.example.com/'],
      agentID: '71',
      runAs: '12',
      runAsName: 'Ana',
      placeholder: ' Ask about your order ',
      before: '700',
      onAccepted: '701',
      palette: 'contrast',
      heading: 18,
      textSize: 13,
      position: 'bottom-left',
      shape: 'square',
      size: 64,
      startOpen: true,
    })
    const r = resolve(d, t)
    const p = chatbotPayload(r, { projectID: 5, ...finalIdentity(r, []) })
    expect(p).toEqual({
      projectID: '5',
      name: 'Desk',
      handle: 'desk',
      enabled: false,
      sessionTTL: '8h',
      allowedOrigins: ['https://shop.example.com'],
      handoff: {
        enabled: true,
        automation: {
          onRequested: { automation: '', async: false },
          onAccepted: { automation: 'corteza::automation:ng-automation/701', async: false },
        },
      },
      styling: {
        fontSizes: { heading: '18px', base: '13px', small: '12px' },
        colors: paletteColors('contrast', '#1f6feb'),
        launcher: {
          iconVisible: true,
          label: 'Desk',
          size: '64px',
          shape: 'square',
          position: 'bottom-left',
          startOpen: true,
        },
      },
      scenarios: [
        {
          id: 'step_1',
          name: 'Welcome',
          type: 'static_message',
          config: {
            message: '<p>Hello there.<br>We answer within a day.</p><p>Read on.</p>',
            autoAdvanceMs: 500,
          },
          automation: {
            before: { automation: '', async: false },
            after: { automation: '', async: false },
          },
        },
        {
          id: 'step_2',
          name: 'Your details',
          type: 'form',
          config: {
            fields: [
              { name: 'email_address', label: 'Email address', type: 'email', required: true },
              { name: 'case_reference', label: 'Case reference', type: 'text', required: false },
            ],
            submitLabel: 'Continue',
          },
          automation: {
            before: { automation: '', async: false },
            after: { automation: '', async: false },
          },
        },
        {
          id: 'step_3',
          name: 'Conversation',
          type: 'conversation',
          agentID: '71',
          runAs: '12',
          config: { placeholder: 'Ask about your order' },
          automation: {
            before: { automation: 'corteza::automation:ng-automation/700', async: false },
            after: { automation: '', async: false },
          },
        },
      ],
    })
  })

  it('writes the allowed origins of each choice, a typed title, and no hooks with handoff off', () => {
    const payload = changes => {
      const r = resolve(filled(changes), t)
      return chatbotPayload(r, { projectID: '5', ...finalIdentity(r, []) })
    }
    expect(payload({}).allowedOrigins).toEqual([])
    expect(payload({ origins: 'any' }).allowedOrigins).toEqual(['*'])
    expect(payload({ title: 'Help' }).styling.launcher.label).toBe('Help')
    expect(payload({ title: ' ' }).styling.launcher.label).toBe('Front desk')
    expect(payload({}).styling.colors.header).toBe('#1f6feb')
    expect(
      payload({ handoff: false, onRequested: '700' }).handoff.automation.onRequested.automation,
    ).toBe('')
  })
})

describe('applying', () => {
  const project = { projectID: '5' }
  const api = (listed = []) => ({
    chatbotCreate: vi.fn(async p => ({ chatbotID: '300', ...p })),
    chatbotUpdate: vi.fn(async p => p),
    chatbotList: vi.fn(async () => ({ set: listed })),
  })

  it('creates the chatbot in one call', async () => {
    const systemAPI = api()
    const d = filled()
    const steps = applySteps(d, { project, systemAPI, t })
    expect(steps.map(s => s.label)).toEqual(['Create the chatbot Front desk'])
    const result = await runSteps(steps)
    expect(result.ok).toBe(true)
    expect(systemAPI.chatbotCreate).toHaveBeenCalledTimes(1)
    expect(systemAPI.chatbotList).not.toHaveBeenCalled()
    expect(systemAPI.chatbotCreate.mock.calls[0][0].handle).toBe('front_desk')
  })

  it('remembers the handle a failed create tried, and updates what it made on the retry', async () => {
    const d = filled()
    const failed = await runSteps(
      applySteps(d, {
        project,
        systemAPI: { chatbotCreate: vi.fn().mockRejectedValue(new Error('gateway')) },
        t,
      }),
    )
    expect(failed.ok).toBe(false)
    const rebased = rebaseDraft(d, t, failed)
    expect(rebased.tried).toEqual(['front_desk'])
    expect(flow.rebase(d, { t }, failed).tried).toEqual(['front_desk'])

    const systemAPI = api([{ chatbotID: '300', handle: 'front_desk' }])
    const retried = await runSteps(applySteps(rebased, { project, systemAPI, t }))
    expect(retried.ok).toBe(true)
    expect(systemAPI.chatbotList).toHaveBeenCalledWith({
      projectID: '5',
      handle: 'front_desk',
      limit: 5,
    })
    expect(systemAPI.chatbotCreate).not.toHaveBeenCalled()
    expect(systemAPI.chatbotUpdate).toHaveBeenCalledTimes(1)
    expect(systemAPI.chatbotUpdate.mock.calls[0][0]).toMatchObject({
      chatbotID: '300',
      name: 'Front desk',
      handle: 'front_desk',
    })
  })

  it('creates on the retry when the failed attempt made nothing', async () => {
    const d = { ...filled(), tried: ['front_desk'] }
    const systemAPI = api([])
    await runSteps(applySteps(d, { project, systemAPI, t }))
    expect(systemAPI.chatbotCreate).toHaveBeenCalledTimes(1)
    expect(systemAPI.chatbotUpdate).not.toHaveBeenCalled()
  })

  it('never takes over a chatbot the draft already knew', async () => {
    const known = [{ chatbotID: '1', handle: 'front_desk', name: 'Front desk' }]
    const d = { ...filled({}, { chatbots: known }), tried: ['front_desk'] }
    const systemAPI = api(known)
    await runSteps(applySteps(d, { project, systemAPI, t }))
    expect(systemAPI.chatbotUpdate).not.toHaveBeenCalled()
    expect(systemAPI.chatbotCreate.mock.calls[0][0]).toMatchObject({
      name: 'Front desk 2',
      handle: 'front_desk_2',
    })
  })

  it('leaves a draft alone when nothing failed at the chatbot', () => {
    const d = filled()
    expect(rebaseDraft(d, t, { ok: false, failed: { type: 'other' } })).toBe(d)
  })
})

describe('the banner', () => {
  it('reads like the design', () => {
    expect(resultNote(t, filled())).toBe(
      'Front desk created · 3 journey steps · enabled · handoff on.',
    )
    const announce = { ...draftOf({ preset: 'announce', enabled: false }) }
    expect(resultNote(t, announce)).toBe(
      'Notice bot created · 2 journey steps · disabled · no handoff.',
    )
    const one = draftOf({}, { chatbots: [{ chatbotID: '1', name: 'Support assistant' }] })
    expect(resultNote(t, one)).toBe(
      'Support assistant 2 created · 1 journey step · enabled · handoff on.',
    )
  })
})

describe('review', () => {
  it('has a row per decision, each going back to its step', () => {
    const d = filled({
      brief: 'Help shoppers',
      origins: 'these',
      originList: ['https://shop.example.com'],
      placeholder: 'Ask away',
      onRequested: '700',
    })
    const s = buildStep(7, {
      draft: { ...d, runAs: '12', runAsName: 'Ana Novak' },
      set: () => {},
      t,
    })
    expect(s.kind).toBe('review')
    const rows = Object.fromEntries(s.props.rows.map(r => [r.key, [r.value, r.step]]))
    expect(rows).toEqual({
      purpose: ['Qualify, then hand to a human · Help shoppers', 1],
      identity: ['Front desk · front_desk · enabled', 2],
      widget: ['Session 2h · origins: https://shop.example.com', 2],
      journey: [
        '1. Welcome (Message: “Hello there. We answer within a day. Read on.”) → 2. Your details (Form: Email address, Case reference · Continue) → 3. Conversation (Conversation)',
        3,
      ],
      conversation: [
        'Question Agent · runs as Ana Novak · “Ask away” · before: None · after: None',
        4,
      ],
      handoff: ['Talk to human, on every step · requested: Open a case · accepted: None', 5],
      styling: [
        'Front desk · project ink on white · 16/14 px · circle launcher 56 px, bottom right · starts collapsed',
        6,
      ],
    })
  })

  it('says what is not there', () => {
    const s = buildStep(7, { draft: draftOf({ preset: 'announce' }), set: () => {}, t })
    const rows = Object.fromEntries(s.props.rows.map(r => [r.key, r.value]))
    expect(rows.widget).toBe('Session 24h · no allowed origins yet')
    expect(rows.conversation).toBe('No conversation step')
    expect(rows.handoff).toBe('No handoff')
    expect(s.props.empties).toContain('No conversation step')
  })
})

describe('the flow', () => {
  it('is 3.5 on Build › Chatbots, offered on a draft', () => {
    expect([flow.key, flow.stage, flow.section]).toEqual(['3.5', 'build', 'chatbots'])
    expect(flow.steps.map(s => t(s.label))).toEqual([
      'Purpose',
      'Identity',
      'Journey',
      'Conversation',
      'Handoff',
      'Styling',
      'Review',
    ])
    expect(t(flow.applyLabel)).toBe('Create the chatbot')
    expect(flow.available({ editable: true })).toBe(true)
    expect(flow.available({ editable: false })).toBe(false)
  })

  it('seeds from the project’s chatbots, agents, TAQs, the administrators and its colour', async () => {
    const systemAPI = {
      chatbotList: vi.fn(async () => ({ set: [{ chatbotID: '1', handle: 'support_assistant' }] })),
      agentList: vi.fn(async () => ({ set: [{ agentID: '70', handle: 'qa' }] })),
      roleList: vi.fn(async () => ({
        set: [{ roleID: '1', handle: 'super-admin', isBypass: true }],
      })),
      roleMemberList: vi.fn(async () => ['9']),
      userRead: vi.fn(async () => ({ name: 'Read Name' })),
    }
    const automationAPI = {
      ngAutomationList: vi.fn(async () => ({ set: [{ automationID: '700', handle: 'x' }] })),
    }
    const consoleStore = { currentUserID: '9', userById: () => null }
    const d = await flow.seed(
      {
        project: { projectID: '5', meta: { color: 'red' } },
        systemAPI,
        automationAPI,
        consoleStore,
      },
      undefined,
    )
    expect(systemAPI.chatbotList).toHaveBeenCalledWith({ projectID: '5', limit: 1000 })
    expect(systemAPI.agentList).toHaveBeenCalledWith({ projectID: '5', limit: 1000 })
    expect(automationAPI.ngAutomationList).toHaveBeenCalledWith({
      projectID: '5',
      disabled: 1,
      limit: 1000,
    })
    expect(d.admins).toEqual(['9'])
    expect(d.me).toBeUndefined()
    expect(resolve(d, t).runAs).toBe('')
    expect(systemAPI.userRead).not.toHaveBeenCalled()
    expect(d.ink).toBe('#e6413a')
    expect(resolve(d, t).handle).toBe('support_assistant_2')
  })
})
