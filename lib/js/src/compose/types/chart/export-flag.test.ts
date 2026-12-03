import { expect } from 'chai'
import Chart from './chart'

describe('chart export flag', () => {
  it('defaults to false and takes the server value', () => {
    expect(new Chart({}).canExportChart).to.equal(false)
    expect(new Chart({ canExportChart: true }).canExportChart).to.equal(true)
  })
})
