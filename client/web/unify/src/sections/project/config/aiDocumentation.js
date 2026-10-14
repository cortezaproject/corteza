// Govern › AI Systems › Human oversight and Transparency: the points of the
// EU AI Act each tab records as prose, one string per point in the system's
// meta. Labels and hints resolve under `project.console.aiSystems.<tab>`.

// A point is `long` (a textarea) or short (one line).
const point = (key, long = true) => ({ key, long })

// Art. 14, in the order the tab shows them.
export const OVERSIGHT_POINTS = [
  point('measures'),
  point('who', false),
  point('competence'),
  point('capacity'),
  point('interpret'),
  point('stop'),
  point('override'),
  point('bias'),
  point('twoperson', false),
]

// Art. 13(3) instructions for use, then the Art. 50 notices.
export const TRANSPARENCY_POINTS = [
  point('provider', false),
  point('characteristics'),
  point('risks'),
  point('metrics'),
  point('inputdata'),
  point('oversightinfo'),
  point('lifetime', false),
  point('logs'),
  point('disclosure'),
  point('marking'),
  point('emotion'),
]

// Whether a point holds anything but whitespace.
const isRecorded = v => !!String(v || '').trim()

// How many of the points are recorded, and how many there are.
export const recorded = (bag = {}, points) => ({
  done: points.filter(p => isRecorded(bag[p.key])).length,
  total: points.length,
})

// `done/total`, as the tab's badge shows it.
export const recordedLabel = (bag, points) => {
  const { done, total } = recorded(bag, points)
  return `${done}/${total}`
}

// Whether any point is recorded; a bag with none is left out of the payload.
export const hasRecorded = bag => Object.values(bag || {}).some(isRecorded)
