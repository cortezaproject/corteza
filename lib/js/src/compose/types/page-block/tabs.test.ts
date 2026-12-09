import { describe, it } from 'mocha'
import { expect } from 'chai'
import { PageBlockMaker } from './index'
import { PageBlockTab } from './tabs'

const TABS = [{ blockID: '2', title: 'Details', lazy: true }]

const make = (style?: Record<string, string>) =>
  PageBlockMaker<PageBlockTab>({
    kind: 'Tabs',
    options: style ? { tabs: TABS, style } : { tabs: TABS },
  } as { kind: string })

describe('compose/types/page-block tabs', () => {
  it('starts a block with no stored style at the left, its tabs as wide as their labels', () => {
    expect(make().options.style).to.deep.equal({
      appearance: 'tabs',
      alignment: 'left',
      justify: 'none',
      orientation: 'horizontal',
      position: 'start',
    })
  })

  it('keeps a stored Justify and alignment', () => {
    const { style } = make({ justify: 'justify', alignment: 'center' }).options

    expect(style.justify).to.equal('justify')
    expect(style.alignment).to.equal('center')
  })

  it('fills only the keys a stored style leaves out', () => {
    const { style } = make({ appearance: 'pills', orientation: 'vertical' }).options

    expect(style).to.deep.equal({
      appearance: 'pills',
      alignment: 'left',
      justify: 'none',
      orientation: 'vertical',
      position: 'start',
    })
  })
})
