import { describe, expect, it } from 'vitest'
import { cdnPayload, cdnSnapshot, formProblems, isPinned, toCdn, toCdnjs, toForm } from './cdns'

const formChanged = (form, saved) => cdnSnapshot(form) !== cdnSnapshot(saved)

const RAW = {
  projectCdnID: '31',
  projectID: '7',
  name: 'Hugging Face Hub',
  status: 'approved',
  aiSystemID: '90',
  meta: {
    hosts: ['https://cdn-lfs.huggingface.co'],
    operator: 'Hugging Face SAS',
    ai: true,
    aiWhy: 'A model that infers a category.',
    assets: [
      { name: 'classifier', version: 'rev 3f9a2c1', kind: 'ONNX model', pin: 'sha256 pinned' },
    ],
    approverID: '5',
    decidedAt: '2026-09-03T10:00:00Z',
  },
  usedBy: [{ kind: 'application', id: '9', name: 'Intake form' }],
  canUpdate: true,
}

describe('toCdn', () => {
  it('reads the server payload', () => {
    const c = toCdn(RAW)
    expect(c).toMatchObject({
      id: '31',
      status: 'approved',
      aiSystemID: '90',
      ai: true,
      approverID: '5',
    })
    expect(c.usedBy).toEqual([{ kind: 'application', id: '9', name: 'Intake form' }])
  })

  it('reads cdnjs as on unless the list says off', () => {
    expect(toCdnjs({}).on).toBe(true)
    expect(
      toCdnjs({ cdnjs: false, cdnjsUsedBy: [{ kind: 'page', id: '3', name: 'Home' }] }),
    ).toEqual({
      on: false,
      usedBy: [{ kind: 'page', id: '3', name: 'Home' }],
    })
  })
})

describe('the form', () => {
  it('opens clean from a saved CDN', () => {
    const c = toCdn(RAW)
    expect(formChanged(toForm(c), toForm(c))).toBe(false)
  })

  it('sees a host written differently as the same host', () => {
    const saved = toForm(toCdn(RAW))
    expect(formChanged({ ...saved, hosts: ['https://CDN-LFS.huggingface.co/'] }, saved)).toBe(false)
    expect(formChanged({ ...saved, hosts: ['https://unpkg.com'] }, saved)).toBe(true)
  })

  it('a new one awaits approval and needs a name and a host', () => {
    expect(toForm(null).status).toBe('awaiting')
    expect(formProblems(toForm(null))).toEqual(['name', 'noHosts'])
  })

  it('refuses a host that is not an exact https origin, and cdnjs', () => {
    const f = { ...toForm(null), name: 'X' }
    expect(formProblems({ ...f, hosts: ['http://unpkg.com'] })).toEqual(['hosts'])
    expect(formProblems({ ...f, hosts: ['https://unpkg.com/react'] })).toEqual(['hosts'])
    expect(formProblems({ ...f, hosts: ['https://*.unpkg.com'] })).toEqual(['hosts'])
    expect(formProblems({ ...f, hosts: ['https://cdnjs.cloudflare.com/'] })).toEqual(['cdnjs'])
  })

  it('a decision names who made it, and a decline why', () => {
    const f = { ...toForm(null), name: 'X', hosts: ['https://unpkg.com'] }
    expect(formProblems({ ...f, status: 'approved' })).toEqual(['approver'])
    expect(formProblems({ ...f, status: 'declined', approverID: '5' })).toEqual(['declineReason'])
    expect(
      formProblems({ ...f, status: 'declined', approverID: '5', declineReason: 'Unpinned' }),
    ).toEqual([])
  })

  it('needs every asset named', () => {
    const f = {
      ...toForm(null),
      name: 'X',
      hosts: ['https://unpkg.com'],
      assets: [{ name: ' ', version: '1', kind: '', pin: '' }],
    }
    expect(formProblems(f)).toEqual(['assets'])
  })
})

describe('cdnPayload', () => {
  it('sends hosts as the server stores them, and drops what the status does not keep', () => {
    const form = toForm(toCdn(RAW))
    form.hosts = ['https://CDN-LFS.huggingface.co/', ' ']
    form.status = 'awaiting'
    form.ai = false
    const p = cdnPayload(form, { projectID: 7, cdn: toCdn(RAW) })
    expect(p).toMatchObject({
      projectID: '7',
      projectCdnID: '31',
      hosts: ['https://cdn-lfs.huggingface.co'],
      aiSystemID: '0',
      approverID: '0',
      declineReason: '',
      status: 'awaiting',
    })
  })
})

describe('isPinned', () => {
  it('tells a pinned asset from an unpinned one', () => {
    expect(isPinned({ pin: 'sha384 pinned' })).toBe(true)
    expect(isPinned({ pin: 'latest (unpinned)' })).toBe(false)
    expect(isPinned({ pin: 'Not pinnable' })).toBe(false)
    expect(isPinned({ pin: '' })).toBe(false)
  })
})
