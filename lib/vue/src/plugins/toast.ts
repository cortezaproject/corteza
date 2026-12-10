import type { App } from 'vue'

export const ToastPlugin = {
  install(app: App) {
    const primeToast = app.config.globalProperties.$toast

    const addToast = (options: any) => {
      primeToast?.add(options)
    }

    const toastSuccess = (message: string, title = 'Success') => {
      addToast({
        severity: 'success',
        summary: title,
        detail: message,
        life: 7000,
      })
    }

    const toastWarning = (message: string, title = 'Warning') => {
      addToast({
        severity: 'warn',
        summary: title,
        detail: message,
        life: 7000,
      })
    }

    const toastInfo = (message: string, title = 'Info') => {
      addToast({
        severity: 'info',
        summary: title,
        detail: message,
        life: 7000,
      })
    }

    const toastDanger = (message: string, title = 'Error') => {
      addToast({
        severity: 'error',
        summary: title,
        detail: message,
        life: 7000,
      })
    }

    // An error's own text: a plain object without a message has none
    const errorText = (err: any): string => {
      if (typeof err === 'string') return err
      if (typeof err?.message === 'string') return err.message
      const text = err?.toString?.()
      return text && text !== '[object Object]' ? text : ''
    }

    const toastErrorHandler = (prefix = 'Error', title = 'Error') => {
      return (err: any = {}) => {
        const message = errorText(err) || 'Unknown error'
        const msg = prefix ? `${prefix}: ${message}` : message
        // an error raised by a workflow error step may carry its own title
        toastDanger(msg, (err && err.meta && err.meta.title) || title)
        return message
      }
    }

    const toastService = {
      add: addToast,
      addToast,
      toastSuccess,
      toastWarning,
      toastInfo,
      toastDanger,
      toastErrorHandler,
    }

    // PrimeVue declares its own shape for $toast; ours replaces it.
    app.config.globalProperties.$toast = toastService as never
    app.provide('$toast', toastService)
  },
}
