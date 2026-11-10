/** The camera a capture dialog asks for first: the rear one, else whichever exists. */
export const PREFERRED_CAMERA: MediaTrackConstraints = { facingMode: { ideal: 'environment' } }

/** Constraints for one camera, by device id, or the preferred one when none is named. */
export function cameraConstraints(deviceId?: string): MediaStreamConstraints {
  return { video: deviceId ? { deviceId: { exact: deviceId } } : PREFERRED_CAMERA, audio: false }
}

/** The file name a photo taken at `at` is staged under. */
export function photoName(at: Date): string {
  return `webcam-${at.toISOString().replace(/[:.]/g, '-')}.jpg`
}

/** The video's current frame as a JPEG file. */
export function frameToFile(video: HTMLVideoElement, at: Date = new Date()): Promise<File> {
  const canvas = document.createElement('canvas')
  canvas.width = video.videoWidth
  canvas.height = video.videoHeight
  canvas.getContext('2d')?.drawImage(video, 0, 0, canvas.width, canvas.height)

  return new Promise((resolve, reject) => {
    canvas.toBlob(
      blob => {
        if (!blob) return reject(new Error('the camera frame could not be encoded'))
        resolve(new File([blob], photoName(at), { type: 'image/jpeg' }))
      },
      'image/jpeg',
      0.9,
    )
  })
}

/** Stops every track of a camera stream, releasing the camera. */
export function stopStream(stream?: MediaStream | null): void {
  stream?.getTracks().forEach(track => track.stop())
}
