import { expect } from 'chai'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { dimensionFunctions } from './util'

/**
 * The fixture is shared with the server (server/compose/agentic), which builds
 * the same group expression for the sample rows in its chart tool replies.
 */
const FIXTURE_PATH = resolve(
  __dirname,
  '../../../../../../server/compose/agentic/testdata/chart_dimension_modifiers.json',
)

const { field, expressions }: { field: string; expressions: { [modifier: string]: string } } =
  JSON.parse(readFileSync(FIXTURE_PATH, 'utf8'))

describe('dimension modifiers match the shared fixture', () => {
  for (const [modifier, expression] of Object.entries(expressions)) {
    it(`${modifier} groups by ${expression}`, () => {
      expect(dimensionFunctions.convert({ field, modifier } as any)).to.equal(expression)
    })
  }

  it('covers every modifier the chart editor offers', () => {
    expect(dimensionFunctions.map(f => f.value).sort()).to.deep.equal(
      Object.keys(expressions).sort(),
    )
  })
})
