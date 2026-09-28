// Built section bodies, by stage and section key. A section missing here
// renders its placeholder.
const BODIES = {}

export const sectionBody = (stage, section) => BODIES[stage]?.[section] || null
