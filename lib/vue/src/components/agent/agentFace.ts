import { SHIPPED_ASSISTANT_HANDLE } from './sidebarAgents'

// The @ of the bundled app icon, on a 16×16 grid.
const AT =
  'M3 9.27483C3 7.58607 3.96026 5.7649 4.92052 4.80464C5.98013 3.76163 7.70196 2.90057 9.10928 2.90057C11.5761 2.90057 13 4.05953 13 6.31131C13 8.04974 11.9901 10.1357 10.4007 10.1357C9.80457 10.1357 9.2583 9.80463 8.91059 9.19209C8.13241 10.0364 7.40391 10.4007 6.82444 10.4007C6.04626 10.4007 5.53307 9.77157 5.53307 8.87744C5.53307 8.49666 5.59935 8.0662 5.83111 7.61928C6.42705 6.44372 7.68535 5.43379 8.7285 5.43379C9.30798 5.43379 9.95359 5.74829 9.95359 6.65888C9.95359 7.12255 9.85424 7.58607 9.85424 8.04974C9.85424 8.51326 9.92052 8.99339 10.4007 8.99339C11.245 8.99339 11.8907 7.40398 11.8907 6.34437C11.8907 4.90398 10.9471 4.00986 9.44039 4.00986C8.03307 4.00986 6.77476 4.63901 5.78144 5.5662C4.88731 6.41065 4.14235 8.08281 4.14235 9.27483C4.14235 10.7484 5.43372 11.9901 6.7417 11.9901C7.86744 11.9901 8.56287 10.9636 9.20863 10.9636C9.49007 10.9636 9.72183 11.0629 9.72183 11.4603C9.72183 11.7087 9.49007 11.9238 9.22509 12.1059C8.48013 12.6027 7.66889 13.0994 6.7583 13.0994C4.72183 13.0994 3 11.3444 3 9.27483ZM8.87752 6.84111C8.87752 6.67548 8.77817 6.55968 8.61255 6.55968C7.93372 6.55968 6.67542 8.03313 6.67542 8.84437C6.67542 9.02646 6.7583 9.3079 6.99007 9.3079C7.85098 9.3079 8.87752 7.43705 8.87752 6.84111Z'

// The shipped assistant's face: the bundled @ on the icon's cream, filling a
// square tile. The same on both themes.
export const ASSISTANT_LOGO_URL =
  'data:image/svg+xml,' +
  encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" fill="#FBF7F4"/><path transform="translate(8 8) scale(.72) translate(-8 -8)" d="${AT}" fill="#E56B5B"/></svg>`,
  )

// The shipped assistant in a mention chip: the same @, larger on its tile, so
// beside the name it reads as the "@" of @Human.
export const ASSISTANT_CHIP_URL =
  'data:image/svg+xml,' +
  encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" fill="#FBF7F4"/><path transform="translate(8 8.4) scale(1.1) translate(-8 -8)" d="${AT}" fill="#E56B5B"/></svg>`,
  )

// How an agent is drawn: the release's marker on a shipped agent, else its
// own icon and colour.
export interface AgentFace {
  system?: string
  icon?: string
  color?: string
}

// Whether a face is the shipped @Human Assistant's, which wears the logo.
export function isShippedFace(face?: AgentFace | null): boolean {
  return face?.system === SHIPPED_ASSISTANT_HANDLE
}

// The face of an agent record.
export function agentFace(agent?: { meta?: AgentFace } | null): AgentFace {
  const m = agent?.meta || {}
  return { system: m.system || '', icon: m.icon || '', color: m.color || '' }
}
