// How each pairing state looks, as CPill tone and icon.
export const statusLook = {
  pending: { tone: 'slate', icon: 'pi pi-clock' },
  pair_requested: { tone: 'amber', icon: 'pi pi-arrow-right-arrow-left' },
  paired: { tone: 'green', icon: 'pi pi-check-circle' },
  failed: { tone: 'red', icon: 'pi pi-times-circle' },
}

// The pairing action due for a node in each state: 'generate', 'confirm' or null.
export function pairingAction(status) {
  switch (status) {
    case 'pending':
    case 'failed':
      return 'generate'
    case 'pair_requested':
      return 'confirm'
    default:
      return null
  }
}
