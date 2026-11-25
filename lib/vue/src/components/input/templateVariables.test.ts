import { describe, expect, it } from 'vitest'
import {
  loadIncludes,
  partialSources,
  templateVariables,
  withoutServerFilled,
} from './templateVariables'

describe('templateVariables across includes', () => {
  const partials = {
    header: '<h1>{{.company}}</h1><img src="{{.System.Logo}}">',
    footer: '<p>{{.customer.email}}</p>',
    address: '{{.street}}, {{.city}} {{$.zip}}',
    line: '{{.title}} x{{.qty}}',
  }

  it('reads a partial called with the same data', () => {
    const v = templateVariables(
      '{{template "header" .}}<p>{{.customer.name}}</p>{{template "footer" .}}',
      { partials },
    )
    expect(v.fields).toEqual(['System.Logo', 'company', 'customer.email', 'customer.name'])
  })

  it('prefixes a partial called with part of the data, and $ is the partial’s own data', () => {
    const v = templateVariables('{{template "address" .customer.home}}', { partials })
    expect(v.fields).toEqual(['customer.home.city', 'customer.home.street', 'customer.home.zip'])
  })

  it('follows a partial inside with, range and $', () => {
    const v = templateVariables(
      '{{with .order}}{{template "address" .}}{{end}}' +
        '{{range .items}}{{template "line" .}}{{end}}' +
        '{{with .x}}{{template "footer" $}}{{end}}',
      { partials },
    )
    expect(v).toEqual({
      fields: ['customer.email', 'order.city', 'order.street', 'order.zip'],
      lists: { items: ['qty', 'title'] },
    })
  })

  it('follows partials that call partials, and stops on a cycle', () => {
    const v = templateVariables('{{template "a" .}}', {
      partials: {
        a: '{{.one}}{{template "b" .}}',
        b: '{{.two}}{{template "a" .}}{{template "c" .deep}}',
        c: '{{.three}}{{template "c" .more}}',
      },
    })
    expect(v.fields).toContain('one')
    expect(v.fields).toContain('two')
    expect(v.fields).toContain('deep.three')
  })

  it('reads several sources rendered with the same data, keeping only leaves', () => {
    const v = templateVariables(['{{.customer}}', '{{.customer.name}}', '', '{{.page}}'])
    expect(v.fields).toEqual(['customer.name', 'page'])
  })

  it('leaves a call it cannot follow as it was', () => {
    const v = templateVariables('{{template "missing" .customer}}{{template "header" $x}}', {
      partials,
    })
    expect(v.fields).toEqual(['customer'])
  })

  it('drops what the server fills', () => {
    const v = withoutServerFilled(
      templateVariables('{{template "header" .}}{{.Logo}}{{range .System.Items}}{{.a}}{{end}}', {
        partials,
      }),
    )
    expect(v).toEqual({ fields: ['company'], lists: {} })
  })
})

describe('partialSources', () => {
  it('maps partials by handle and by the name they define, leaving out the one skipped', () => {
    const out = partialSources(
      [
        { templateID: '1', handle: 'h', partial: true, template: '{{.a}}' },
        {
          templateID: '2',
          handle: 'wrapped',
          partial: true,
          template: '{{define "inner"}}x{{end}}',
        },
        { templateID: '3', handle: 'self', partial: true, template: '{{.b}}' },
        { templateID: '4', handle: 'body', partial: false, template: '{{.c}}' },
      ],
      '3',
    )
    expect(Object.keys(out).sort()).toEqual(['h', 'inner', 'wrapped'])
  })
})

describe('loadIncludes', () => {
  it('loads partials and the Header and Footer sources', async () => {
    const api = {
      templateList: async () => ({
        set: [{ templateID: '1', handle: 'p', partial: true, template: '{{.a}}' }],
      }),
      templateRead: async ({ templateID }) => ({ template: `{{.from${templateID}}}` }),
    }
    const out = await loadIncludes(api, {
      templateID: '9',
      headerTemplateID: '5',
      footerTemplateID: '0',
    })
    expect(out).toEqual({ partials: { p: '{{.a}}' }, header: '{{.from5}}', footer: '' })
  })

  it('leaves what cannot be read empty', async () => {
    const out = await loadIncludes({}, { headerTemplateID: '5' })
    expect(out).toEqual({ partials: {}, header: '', footer: '' })
  })
})
