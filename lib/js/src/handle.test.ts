import { expect } from 'chai'
import { handleFrom, uniqueHandle } from './handle'

describe('handleFrom', () => {
  it('joins the words of a name in lower snake case', () => {
    expect(handleFrom('Due date')).to.equal('due_date')
    expect(handleFrom('  Support   Assistant (EU) ')).to.equal('support_assistant_eu')
  })

  it('drops accents', () => {
    expect(handleFrom('Größe der Bestellung')).to.equal('grosse_der_bestellung')
    expect(handleFrom('Café crème')).to.equal('cafe_creme')
  })

  it('gives the fallback for a name with no usable characters', () => {
    expect(handleFrom('', 'field')).to.equal('field')
    expect(handleFrom('—!?', 'agent')).to.equal('agent')
    expect(handleFrom(undefined, 'module')).to.equal('module')
  })

  it('puts the fallback in front of what is not a handle on its own', () => {
    expect(handleFrom('2nd copy', 'field')).to.equal('field_2nd_copy')
    expect(handleFrom('A', 'agent')).to.equal('agent_a')
  })
})

describe('uniqueHandle', () => {
  it('keeps a free handle', () => {
    expect(uniqueHandle('due_date', ['name'])).to.equal('due_date')
  })

  it('numbers a taken one, comparing without case', () => {
    expect(uniqueHandle('due_date', ['Due_Date'])).to.equal('due_date_2')
    expect(uniqueHandle('due_date', ['due_date', 'due_date_2'])).to.equal('due_date_3')
  })

  it('skips handles the caller refuses', () => {
    expect(uniqueHandle('id', [], h => h === 'id')).to.equal('id_2')
  })
})
