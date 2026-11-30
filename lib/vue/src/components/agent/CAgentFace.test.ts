import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CAgentFace from './CAgentFace.vue'
import { ASSISTANT_LOGO_URL, agentFace } from './agentFace'

describe('CAgentFace', () => {
  it('draws the shipped assistant as the @ logo', () => {
    const w = mount(CAgentFace, { props: { system: 'human_assistant' } })
    expect(w.attributes('data-agent-face')).toBe('logo')
    expect(w.find('img').attributes('src')).toBe(ASSISTANT_LOGO_URL)
    expect(decodeURIComponent(ASSISTANT_LOGO_URL)).toContain('fill="#E56B5B"')
  })

  it('draws another agent in its own icon and colour', () => {
    const w = mount(CAgentFace, { props: { icon: 'pi pi-briefcase', color: 'teal' } })
    expect(w.attributes('data-agent-face')).toBe('own')
    expect(w.find('i').classes()).toContain('pi-briefcase')
    expect(w.classes().join(' ')).toContain('teal')
    expect(w.find('img').exists()).toBe(false)
  })

  it("draws an agent that picked nothing in the agent kind's sparkle", () => {
    const w = mount(CAgentFace, { props: { system: '', icon: '' } })
    expect(w.attributes('data-agent-face')).toBe('kind')
    expect(w.find('i').classes()).toContain('pi-sparkles')
    expect(w.classes().join(' ')).toContain('violet')
  })

  it('is square unless asked round, as among people in Messaging', () => {
    expect(mount(CAgentFace, { props: { system: 'human_assistant' } }).classes()).not.toContain(
      '!rounded-full',
    )
    expect(
      mount(CAgentFace, { props: { system: 'human_assistant', round: true } }).classes(),
    ).toContain('!rounded-full')
    expect(mount(CAgentFace, { props: { icon: 'pi pi-send', round: true } }).classes()).toContain(
      '!rounded-full',
    )
  })

  it('reads a face off an agent record', () => {
    expect(agentFace({ meta: { system: 'human_assistant' } })).toEqual({
      system: 'human_assistant',
      icon: '',
      color: '',
    })
    expect(agentFace(null)).toEqual({ system: '', icon: '', color: '' })
  })
})
