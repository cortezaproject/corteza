/* global VERSION */
// Sends errors that happen in the browser to the Sentry project the server
// names in config.js (SENTRY_WEBAPP_DSN). Without one, nothing is loaded and
// nothing is sent. Errors only: no tracing, no session replay, and nothing
// that identifies the person beyond what Sentry reads from the request.

// How many errors are kept while the reporting library is still loading.
const QUEUE_LIMIT = 20

export function createErrorReporting() {
  // Errors seen before the library is ready; null once it is, or once it
  // turned out there is nowhere to send them.
  let queue = []
  let capture = null

  function reportError(err, context) {
    if (capture) capture(err, context)
    else if (queue && queue.length < QUEUE_LIMIT) queue.push([err, context])
  }

  // Resolves true once errors are being sent, false when they are not.
  function setup(app, options = {}) {
    const {
      dsn = window.SentryDSN,
      release = typeof VERSION === 'undefined' ? undefined : VERSION,
      load = () => import('./sentry'),
      target = window,
    } = options

    if (!dsn) {
      queue = null
      return Promise.resolve(false)
    }

    // A component that throws reaches no window listener: Vue catches it.
    // It is reported, and still logged the way Vue logs it by default.
    app.config.errorHandler = (err, _instance, info) => {
      reportError(err, { info })
      console.error(err)
    }

    const onError = event => reportError(event.error || event.message)
    const onRejection = event => reportError(event.reason)
    target.addEventListener('error', onError)
    target.addEventListener('unhandledrejection', onRejection)
    const stopListening = () => {
      target.removeEventListener('error', onError)
      target.removeEventListener('unhandledrejection', onRejection)
    }

    return load()
      .then(sentry => {
        sentry.init({
          dsn,
          release,
          sendDefaultPii: false,
          // Without the one that reports a session for every page view.
          integrations: defaults => defaults.filter(it => it.name !== 'BrowserSession'),
        })

        // The library listens to the window itself from here on.
        stopListening()
        capture = (err, context) =>
          sentry.captureException(err, context ? { extra: context } : undefined)

        const waiting = queue
        queue = null
        waiting.forEach(([err, context]) => capture(err, context))
        return true
      })
      .catch(() => {
        // Blocked or unreachable: the app runs on without reporting.
        stopListening()
        queue = null
        return false
      })
  }

  return { setup, reportError }
}

const reporting = createErrorReporting()

export const setupErrorReporting = reporting.setup
export const reportError = reporting.reportError
