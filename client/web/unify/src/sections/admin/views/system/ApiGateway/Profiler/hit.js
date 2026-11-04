// A hit as the profiler API returns it (ID, http_status_code, time_start),
// under the names the profiler views read.
export function normalizeHit(hit) {
  if (!hit) return hit

  return {
    ...hit,
    hitID: hit.ID,
    status: Number(hit.http_status_code) || 0,
    ts: hit.time_start,
  }
}
