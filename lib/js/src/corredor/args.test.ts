import { describe, it } from 'mocha'
import { expect } from 'chai'
import { Args } from './args'
import { HumanTypes } from './args-human'
import { Module } from '../compose/types/module'
import { Template } from '../system/types/template'

describe('args', () => {
  it('should provide getter for a given arg', () => {
    const args = new Args({ foo: 'bar' })
    expect(args).to.haveOwnProperty('foo')
    expect(args).property('foo').eq('bar')
  })

  it('should not have undefined property', () => {
    const args = new Args({})
    expect(args).not.to.haveOwnProperty('foo')
  })

  it('should use caster', () => {
    const module = { moduleID: '42' }
    const args = new Args({ module }, HumanTypes)
    expect(args).to.haveOwnProperty('$module')
    expect(args).to.haveOwnProperty('rawModule')
    expect(args).property('$module').instanceOf(Module)
    expect(args).property('rawModule').to.deep.eq(module)
  })

  it('gives a template as $template, the way it gives a user or role', () => {
    const template = { templateID: '7', handle: 'welcome' }
    const args = new Args({ template }, HumanTypes)
    expect(args).property('$template').instanceOf(Template)
    expect(args).property('$template').property('handle').eq('welcome')
    expect(args).property('rawTemplate').to.deep.eq(template)
  })

  it('should properly handle pre-casted variables', () => {
    const module = new Module({ moduleID: '42' })
    const args = new Args({ module }, HumanTypes)
    expect(args).to.haveOwnProperty('$module')
    expect(args).to.haveOwnProperty('rawModule')
    expect(args).property('$module').instanceOf(Module)
    expect(args).property('rawModule').to.deep.eq(module)
  })
})
