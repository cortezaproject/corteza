// CDialog's widths; `full` takes 90% of the screen both ways.
export type DialogSize = 'sm' | 'md' | 'lg' | 'xl' | 'full'

export const DIALOG_WIDTHS: Record<Exclude<DialogSize, 'full'>, string> = {
  sm: '32rem',
  md: '42rem',
  lg: '56rem',
  xl: '72rem',
}
