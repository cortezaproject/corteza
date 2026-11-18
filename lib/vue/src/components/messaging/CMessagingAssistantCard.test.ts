import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CMessagingAssistantCard from './CMessagingAssistantCard.vue'
import { htmlToText, textToHTML } from './rooms'
import { ASSISTANT, ASSISTANT_PICK, mentionChip, mentionIDs } from '../../utils/mentions'

const render = (reply: any, body = '') =>
  mount(CMessagingAssistantCard, {
    props: {
      reply: { name: '@Human Assistant', ...reply },
      body,
      askedBy: 'Ana',
      createdAt: new Date().toISOString(),
      time: '3:02 PM',
    },
  })

const steps = [
  { tool: 'compose_record_lookup', title: 'Look up records', status: 'done' },
  { tool: 'compose_record_read', title: 'Read a record', status: 'running' },
]

describe('CMessagingAssistantCard', () => {
  // TL;DR: while the assistant works, the room sees each step and no answer.
  // Example: two tool calls in, the card lists both and says it is working.
  it('lists the steps as they happen while it works', () => {
    const w = render({ status: 'working', steps })
    expect(w.find('[data-testid="messaging-assistant-card"]').attributes('data-status')).toBe(
      'working',
    )
    expect(w.findAll('[data-test-id="chat-trail-step"]')).toHaveLength(2)
    expect(w.find('.pi-spinner').exists()).toBe(true)
    expect(w.find('[data-testid="messaging-assistant-working"]').exists()).toBe(true)
    expect(w.find('[data-testid="messaging-assistant-answer"]').exists()).toBe(false)
    expect(w.text()).toContain('@Human Assistant')
    expect(w.text()).toContain('messaging.assistant.askedBy')
  })

  // TL;DR: a finished answer folds its steps behind how long it took.
  // Example: "Worked for 9s · 2 steps" opens the two steps on a click.
  it('folds the steps of a finished answer behind its summary', async () => {
    const done = steps.map(s => ({ ...s, status: 'done' }))
    const w = render({ status: 'done', steps: done, durationMs: 9000 }, '<p>Two are **open**.</p>')
    expect(w.find('[data-testid="messaging-assistant-steps"]').exists()).toBe(false)
    const summary = w.find('[data-testid="messaging-assistant-summary"]')
    expect(summary.text()).toContain('messaging.assistant.workedFor')
    expect(summary.text()).toContain('messaging.assistant.steps')
    expect(summary.attributes('aria-expanded')).toBe('false')

    await summary.trigger('click')
    expect(w.findAll('[data-test-id="chat-trail-step"]')).toHaveLength(2)
    expect(summary.attributes('aria-expanded')).toBe('true')
  })

  // TL;DR: the answer is Markdown kept as text; it is drawn formatted and
  // nothing in it runs.
  // Example: a list with a bold word and a script tag shows the list, the
  // bold word, and the script as text.
  it('renders the answer as Markdown and nothing that runs', () => {
    const markdown =
      'Two are **open**:\n\n- Broken export\n- Pricing copy\n\n<script>alert(1)</script>'
    const w = render({ status: 'done', durationMs: 1200 }, textToHTML(markdown))
    const answer = w.find('[data-testid="messaging-assistant-answer"]')
    expect(answer.find('strong').text()).toBe('open')
    expect(answer.findAll('li')).toHaveLength(2)
    expect(answer.find('script').exists()).toBe(false)
    // an answer with no steps has no fold to open
    expect(w.find('[data-testid="messaging-assistant-summary"]').exists()).toBe(false)
  })

  it('keeps Markdown whole through the stored message', () => {
    const markdown = 'One:\n\n- a\n- b\n\n```\nx = 1\n\ny = 2\n```'
    expect(htmlToText(textToHTML(markdown))).toBe(markdown)
  })

  // TL;DR: a run that failed says why, and shows no answer.
  it('says why a failed run has no answer', () => {
    for (const reason of ['failed', 'denied', 'unavailable', 'interrupted', 'something-new']) {
      const w = render({ status: 'failed', reason })
      expect(w.find('[data-testid="messaging-assistant-failed"]').text()).not.toBe('')
      expect(w.find('[data-testid="messaging-assistant-answer"]').exists()).toBe(false)
      expect(w.find('[data-testid="messaging-assistant-working"]').exists()).toBe(false)
    }
  })
})

describe('@Human as a mention', () => {
  // TL;DR: a picked @Human is sent as the chip the server answers.
  it('is sent as a chip naming the assistant', () => {
    const html = textToHTML('@Human what is open?', [ASSISTANT_PICK])
    expect(html).toContain(mentionChip(ASSISTANT_PICK))
    expect(html).toContain('data-id="human"')
    expect(mentionIDs(html)).toEqual([ASSISTANT])
    // typed without picking, it is text
    expect(textToHTML('@Human what is open?')).not.toContain('data-type="mention"')
  })
})
