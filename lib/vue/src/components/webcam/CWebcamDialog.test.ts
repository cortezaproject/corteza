import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CWebcamDialog from './CWebcamDialog.vue'

let shot = 0
vi.mock('./capture', async orig => ({
  ...(await orig<typeof import('./capture')>()),
  frameToFile: vi.fn(
    async () => new File(['jpeg'], `webcam-${shot++}.jpg`, { type: 'image/jpeg' }),
  ),
}))

function fakeStream(deviceId: string) {
  const track = { stop: vi.fn(), getSettings: () => ({ deviceId }) }
  return {
    track,
    stream: { getTracks: () => [track], getVideoTracks: () => [track] },
  }
}

let getUserMedia: ReturnType<typeof vi.fn>
let streams: ReturnType<typeof fakeStream>[]

beforeEach(() => {
  streams = []
  getUserMedia = vi.fn(async (c: MediaStreamConstraints) => {
    const v = c.video as MediaTrackConstraints
    const s = fakeStream((v.deviceId as { exact?: string })?.exact || 'rear')
    streams.push(s)
    return s.stream
  })
  Object.defineProperty(navigator, 'mediaDevices', {
    configurable: true,
    value: {
      getUserMedia,
      enumerateDevices: async () => [
        { kind: 'videoinput', deviceId: 'rear' },
        { kind: 'videoinput', deviceId: 'front' },
        { kind: 'audioinput', deviceId: 'mic' },
      ],
    },
  })
  URL.createObjectURL = vi.fn(() => 'blob:shot')
  URL.revokeObjectURL = vi.fn()
})

async function open(props: Record<string, unknown> = {}) {
  const wrapper = mount(CWebcamDialog, {
    props: { visible: true, ...props },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

const byId = (id: string) => document.body.querySelector(`[data-test-id="${id}"]`) as HTMLElement

describe('CWebcamDialog', () => {
  it('opens the rear camera first', async () => {
    await open()
    expect(getUserMedia).toHaveBeenCalledWith({
      video: { facingMode: { ideal: 'environment' } },
      audio: false,
    })
  })

  it('offers a switch with two cameras and moves to the other one', async () => {
    await open()
    byId('webcam-switch').click()
    await flushPromises()
    expect(streams[0].track.stop).toHaveBeenCalled()
    expect(getUserMedia).toHaveBeenLastCalledWith({
      video: { deviceId: { exact: 'front' } },
      audio: false,
    })
  })

  it('keeps every shot on a multi-file field and hands them over as JPEGs', async () => {
    const wrapper = await open({ multiple: true })
    byId('webcam-capture').click()
    await flushPromises()
    byId('webcam-capture').click()
    await flushPromises()
    expect(byId('webcam-shots').querySelectorAll('img')).toHaveLength(2)

    byId('webcam-add').click()
    await flushPromises()
    const [files] = wrapper.emitted('add')![0] as [File[]]
    expect(files).toHaveLength(2)
    files.forEach(f => expect(f.type).toBe('image/jpeg'))
    expect(wrapper.emitted('update:visible')!.at(-1)).toEqual([false])
  })

  it('keeps only the latest shot on a single-file field', async () => {
    const wrapper = await open({ multiple: false })
    byId('webcam-capture').click()
    await flushPromises()
    byId('webcam-capture').click()
    await flushPromises()
    byId('webcam-add').click()
    await flushPromises()
    expect((wrapper.emitted('add')![0] as [File[]])[0]).toHaveLength(1)
  })

  it('drops a shot with its remove button', async () => {
    const wrapper = await open({ multiple: true })
    byId('webcam-capture').click()
    await flushPromises()
    ;(byId('webcam-shots').querySelector('button') as HTMLElement).click()
    await flushPromises()
    expect(byId('webcam-shots')).toBeNull()
    expect((byId('webcam-add') as HTMLButtonElement).disabled).toBe(true)
    expect(wrapper.emitted('add')).toBeUndefined()
  })

  it('releases the camera when closed', async () => {
    const wrapper = await open()
    await wrapper.setProps({ visible: false })
    await flushPromises()
    expect(streams[0].track.stop).toHaveBeenCalled()
  })

  it('says so when the camera cannot be opened', async () => {
    getUserMedia.mockRejectedValueOnce(new Error('NotAllowedError'))
    await open()
    expect(byId('webcam-error')).not.toBeNull()
    expect((byId('webcam-capture') as HTMLButtonElement).disabled).toBe(true)
  })
})
