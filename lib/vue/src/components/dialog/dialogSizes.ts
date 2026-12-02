// CDialog's widths; `full` takes 90% of the screen both ways, and `fit` is as
// wide as its content, from 32rem up to 95% of the screen each way.
export type DialogSize = 'sm' | 'md' | 'lg' | 'xl' | 'full' | 'fit'

export const DIALOG_WIDTHS: Record<Exclude<DialogSize, 'full' | 'fit'>, string> = {
  sm: '32rem',
  md: '42rem',
  lg: '56rem',
  xl: '72rem',
}
