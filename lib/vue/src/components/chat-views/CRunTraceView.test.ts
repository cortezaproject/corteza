import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { mount } from '@vue/test-utils'
import { load } from 'js-yaml'
import PrimeVue from 'primevue/config'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import CChatViews from './CChatViews.vue'
import { VIEW_RUN } from './chatViews'
import { type RunStep, duration, foldedSteps, parseRun } from './runTrace'

const ERROR =
  'function "ngEmailSend", arguments: could not evaluate "": expression "approver.email" failed: failed to select \'approver\' on *expr.Vars: no such key \'approver\''

// The Quote approval TAQ's failed test run as the dev server traced it.
const quoteApproval = (extra: object = {}) => ({
  kind: 'taq',
  name: 'Quote approval',
  icon: 'pi pi-bolt',
  color: 'violet',
  url: 'https://human.example/taq/builder/525227905069416449',
  status: 'failed',
  startedAt: '2026-12-03T10:11:46.510Z',
  endedAt: '2026-12-03T10:11:46.516Z',
  startedBy: 'Dev Agent',
  steps: [
    { name: 'Manual', kind: 'trigger', runs: 1, ms: 0 },
    {
      name: 'Tell the deal owner',
      kind: 'function',
      function: 'Send Notification',
      runs: 1,
      ms: 3.6,
    },
    {
      name: 'Email the approver',
      kind: 'function',
      function: 'Send Email',
      runs: 1,
      ms: 0.1,
      error: ERROR,
    },
  ],
  ...extra,
})

const mcpApp = load(
  readFileSync(resolve(__dirname, '../../../../../locale/en/human-webapp/mcpApp.yaml'), 'utf8'),
) as Record<string, unknown>
const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { mcpApp } } })

// The chat keeps the trace the model read as text, and the run beside it.
const draw = (run: object) =>
  mount(CChatViews, {
    props: { views: [{ resource: VIEW_RUN, data: run, result: '{"frames":[]}' }] },
    global: { plugins: [i18n, [PrimeVue, { unstyled: true }]] },
  })

const steps = (w: ReturnType<typeof draw>) => w.findAll('[data-test-id="chat-view-run-step"]')

describe('CRunTraceView', () => {
  // TL;DR: a failed run names its steps, who started it and what each
  // calls, and shows the engine's error word for word under its step.
  it('draws a failed run step by step with its error', () => {
    const w = draw(quoteApproval())
    const rows = steps(w)

    expect(w.find('[data-test-id="chat-view-run-status"]').text()).toBe('Failed')
    expect(w.text()).toContain('Quote approval')
    expect(w.text()).toContain('TAQ')
    expect(rows.map(r => r.attributes('data-state'))).toEqual(['start', 'ok', 'failed'])
    expect(rows[0].text()).toContain('Manual')
    expect(rows[0].text()).toContain('Started by Dev Agent')
    expect(rows[1].text()).toContain('Tell the deal owner')
    expect(rows[1].text()).toContain('Send Notification')
    expect(rows[1].text()).toContain('3.6 ms')
    expect(rows[2].find('[data-test-id="chat-view-run-error"]').text()).toBe(ERROR)
    expect(w.find('[data-test-id="chat-view-run-when"]').text()).toContain('took 6 ms')
    expect(w.find('a').text()).toContain('Open TAQ')
  })

  // TL;DR: a loop's step reads once with how often it ran, nested under the
  // iterator, which counts its rounds.
  it('folds a loop into one row per step', () => {
    const w = draw(
      quoteApproval({
        status: 'completed',
        steps: [
          { name: 'Three rounds', kind: 'iterator', function: 'Count', runs: 1, ms: 1 },
          { name: 'Send Notification', kind: 'function', depth: 1, runs: 3, ms: 9 },
          { name: 'done', kind: 'termination', runs: 1, ms: 0 },
        ],
      }),
    )
    const rows = steps(w)

    expect(w.find('[data-test-id="chat-view-run-status"]').text()).toBe('Completed')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('Count · 3 rounds')
    expect(rows[1].classes()).toContain('ms-7')
    expect(rows[1].text()).toContain('ran 3 times')
    expect(rows[1].text()).not.toContain('Function')
    expect(rows[2].attributes('data-state')).toBe('end')
    expect(rows[2].text()).toContain('Ended here')
  })

  // TL;DR: past twelve steps the run shows its first five and the failed
  // one, and the rest on asking.
  it('folds a long run and keeps the failed step in view', async () => {
    const many: RunStep[] = Array.from({ length: 30 }, (_, i) => ({
      name: `Step ${i + 1}`,
      kind: 'function',
      runs: 1,
      ms: 1,
      ...(i === 20 ? { error: 'boom' } : {}),
    }))
    const w = draw(quoteApproval({ steps: many }))

    expect(steps(w)).toHaveLength(6)
    expect(steps(w)[5].text()).toContain('Step 21')
    const more = w.find('[data-test-id="chat-view-run-more"]')
    expect(more.text()).toBe('Show 24 more steps')

    await more.trigger('click')
    expect(steps(w)).toHaveLength(30)
    expect(w.find('[data-test-id="chat-view-run-more"]').exists()).toBe(false)
  })

  // TL;DR: a run that kept no steps says why, and a workflow step with no
  // name goes by what kind of step it is.
  it('draws a run without steps and an unnamed workflow step', () => {
    const empty = draw(quoteApproval({ status: 'completed', steps: [] }))
    expect(empty.find('[data-test-id="chat-view-run-empty"]').text()).toContain(
      'This run kept no steps',
    )

    const wf = draw(
      quoteApproval({
        kind: 'workflow',
        name: 'Quote flow',
        steps: [{ name: '', kind: 'gateway', runs: 1, ms: 1 }],
      }),
    )
    expect(steps(wf)[0].text()).toContain('Gateway')
    expect(wf.text()).toContain('Workflow')
    expect(wf.find('a').text()).toContain('Open workflow')
  })

  it('draws nothing from a result without a run', () => {
    expect(parseRun({ _meta: { 'human.dev/view': { kind: 'chart' } } })).toBeUndefined()
    expect(parseRun({ _meta: { 'human.dev/view': { kind: 'taq' } } })).toBeUndefined()
    expect(parseRun(undefined)).toBeUndefined()
  })
})

describe('runTrace', () => {
  it('reads a time the way a person does', () => {
    expect(duration(0.1, 'en')).toBe('0.1 ms')
    expect(duration(0.045, 'en')).toBe('< 0.1 ms')
    expect(duration(0, 'en')).toBe('< 0.1 ms')
    expect(duration(3.64, 'en')).toBe('3.6 ms')
    expect(duration(41, 'en')).toBe('41 ms')
    expect(duration(1234, 'en')).toBe('1.2 s')
  })

  it('shows every step of a short run', () => {
    const few = Array.from({ length: 12 }, (_, i) => ({ name: `${i}`, runs: 1, ms: 0 }))
    expect(foldedSteps(few)).toHaveLength(12)
  })
})
