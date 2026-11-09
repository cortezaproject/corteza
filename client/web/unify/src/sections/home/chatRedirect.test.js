import { describe, expect, it } from 'vitest'
import home from './index'

const beforeEnter = home.routes.find(r => r.name === 'home').beforeEnter

describe('home route', () => {
  it('sends the old in-page conversation to the Assistant page', () => {
    expect(beforeEnter({ query: { chat: '1', denied: 'x' } })).toEqual({
      path: '/assistant',
      query: { denied: 'x' },
    })
  })

  it('leaves any other visit to Home alone', () => {
    expect(beforeEnter({ query: {} })).toBe(true)
    expect(beforeEnter({ query: { chat: '0' } })).toBe(true)
  })
})
