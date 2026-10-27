import hr from 'hex-rgb'

const isLightThreshold = 100

export const defaultFeedColor = '#E56B5B'

export const rgbaRegex = /^rgba\((\d+),.*?(\d+),.*?(\d+),.*?(\d*\.?\d*)\)$/

const ln = (n: number): number => Math.round(n < 0 ? 255 + n : n > 255 ? n - 255 : n)
export const toRGBA = ([r, g, b, a]: number[]): string => `rgba(${ln(r)}, ${ln(g)}, ${ln(b)}, ${a})`

interface Colors {
  backgroundColor: string
  borderColor: string
  textColor: string
}

/**
 * Helper to determine event's colors
 * @param {String} hex Base color in HEX format; anything else gets the default feed colour
 * @returns {Object} { backgroundColor: String, borderColor: String, isLight: Boolean }
 */
export function makeColors(hex: string): Colors {
  let bg: number[]
  try {
    bg = hr(hex, { format: 'array' })
  } catch {
    bg = hr(defaultFeedColor, { format: 'array' })
  }
  const br = [...bg]
  const isLight =
    bg.slice(0, 3).reduce((acc, cur) => acc + cur, 0) / (bg.length - 1) > isLightThreshold

  return {
    textColor: isLight ? '#000' : '#fff',
    backgroundColor: `rgba(${bg.join(',')})`,
    borderColor: `rgba(${br.join(',')})`,
  }
}

export interface Event {
  groupId?: string
  id: string
  title: string
  start?: string
  end?: string
  allDay: boolean
  backgroundColor: string
  borderColor: string
  textColor: string
  classNames: string[]
  extendedProps: object
}
