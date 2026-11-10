import { describe, it, expect, vi } from 'vitest'
import { cameraConstraints, photoName, stopStream } from './capture'

describe('webcam capture helpers', () => {
  it('asks for the rear camera when no device is named', () => {
    expect(cameraConstraints()).toEqual({
      video: { facingMode: { ideal: 'environment' } },
      audio: false,
    })
  })

  it('asks for exactly the named device when switching', () => {
    expect(cameraConstraints('cam-2')).toEqual({
      video: { deviceId: { exact: 'cam-2' } },
      audio: false,
    })
  })

  it('names a photo after the moment it was taken, safe for any file system', () => {
    expect(photoName(new Date('2026-11-10T14:05:09.123Z'))).toBe(
      'webcam-2026-11-10T14-05-09-123Z.jpg',
    )
  })

  it('stops every track of a stream', () => {
    const tracks = [{ stop: vi.fn() }, { stop: vi.fn() }]
    stopStream({ getTracks: () => tracks } as unknown as MediaStream)
    tracks.forEach(t => expect(t.stop).toHaveBeenCalled())
    expect(() => stopStream(null)).not.toThrow()
  })
})
