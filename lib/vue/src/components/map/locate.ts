/**
 * Why the browser could not give a position, as the key of its message under
 * field.kind.geometry.location: denied, insecure, timeout or unavailable.
 */
export function locationErrorReason(err?: { code?: number } | null): string {
  if (err?.code === 1) {
    // Browsers refuse every request from a page that is not served over HTTPS.
    return window.isSecureContext === false ? 'insecure' : 'denied'
  }
  return err?.code === 3 ? 'timeout' : 'unavailable'
}

/** How long a location message stays on screen. */
export const LOCATION_MESSAGE_MS = 8000

/** The options every "show / use my location" request is made with. */
export const LOCATE_OPTIONS = { enableHighAccuracy: true, timeout: 10000, maximumAge: 30000 }
