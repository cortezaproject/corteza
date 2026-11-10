import { describe, it, expect } from 'vitest'
import { recordToolbarButtons } from './record-toolbar'

const all = { back: true, delete: true, clone: true, new: true, edit: true, submit: true }

describe('recordToolbarButtons', () => {
  it('shows every button with no layout and no setting', () => {
    expect(recordToolbarButtons(undefined, undefined)).toEqual(all)
  })

  it.each([
    ['back', 'hideBack'],
    ['delete', 'hideDelete'],
    ['clone', 'hideClone'],
    ['new', 'hideNew'],
    ['edit', 'hideEdit'],
    ['submit', 'hideSubmit'],
  ])('the global setting hides %s', (key, flag) => {
    expect(recordToolbarButtons({}, { [flag]: true })).toEqual({ ...all, [key]: false })
  })

  it('the layout hides a button the setting leaves on', () => {
    expect(recordToolbarButtons({ edit: { enabled: false } }, {})).toEqual({ ...all, edit: false })
  })

  it('the layout cannot show a button the setting hides', () => {
    expect(recordToolbarButtons({ new: { enabled: true } }, { hideNew: true }).new).toBe(false)
  })
})
