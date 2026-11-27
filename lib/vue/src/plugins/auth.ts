import { system } from '@planetcrust/human-js'
import axios, { AxiosInstance } from 'axios'
import type { App } from 'vue'
import { Make } from '../libs/url'

const accessToken = Symbol('accessToken')
const user = Symbol('user')

/**
 * This is an endpoint of an oauth2 authorization-code flow + refresh token exchange
 * for default client.
 *
 * If you are concerned about security, this is not much different to using a dedicated backend
 * for this SPA that only redirects to a set of allowed URIs.
 */
const oauth2FlowURL = '/oauth2/default-client'
const oauth2InfoURL = '/oauth2/info'
const oauth2Scope = 'profile api'

const storeKeyFlowStarted = 'auth.flow-started'
const storeKeyFinalState = 'auth.state.final'
const storeKeyRefreshToken = 'auth.refresh-token'
const storeKeyImpersonation = 'auth.impersonation'

const maxStartAttempts = 5

// The wait before a refresh that could not reach the server is tried again.
const refreshRetryMs = 30000

// How an exchange of the refresh token ended: a new token (ok), the server
// turned the token down (refused), the server could not be asked (failed), or
// there was no token to exchange (none).
type RefreshOutcome = 'ok' | 'refused' | 'failed' | 'none'

// 128 random bits as hex; word characters only, as the state's storage key
// pattern in completeFinalState expects
function randomState(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  return Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('')
}

// signature copied from dom definition

type eventListenerSignature = <K extends keyof WindowEventMap>(
  _type: K,
  // eslint-disable-next-line no-unused-vars
  _listener: (this: Window, _ev: WindowEventMap[K]) => any,
  _options?: boolean | AddEventListenerOptions,
) => void

/**
 * A session acting as another user: its own token, written into the tab's
 * session storage by the tab that opened it, valid until expiresAt, never refreshed
 */
export interface Impersonation {
  jwt: string
  expiresAt: number
  impersonatorID: string

  // the impersonated user's profile; the token's claims do not carry it
  user: ImpersonatedProfile
}

// named as the OAuth2 token response names them
interface ImpersonatedProfile {
  name?: string
  email?: string
  handle?: string
  avatarID?: string
  preferred_language?: string
  language_setting?: string
  theme?: string
  text_direction?: string
  home_application_id?: string
}

interface ImpersonationStart {
  jwt: string
  expiresIn: number
  impersonatorID: string
  user: ImpersonatedProfile
}

interface AuthInfo {
  accessTokenFn: () => string | undefined
  user: system.User
}

interface OAuth2TokenResponse {
  aud: string
  sub: string
  scope: string
  access_token: string
  refresh_token: string
  expires_in: number

  roles?: string[]
  name?: string
  handle?: string
  email?: string
  preferred_language?: string
  language_setting?: string
  avatarID?: string
  theme?: string
  text_direction?: string
  home_application_id?: string
}

interface AuthCtor {
  app: string

  /**
   * when true, use console as a logger, no-op otherwise.
   */
  verbose: boolean

  /**
   * where the auth backend is
   */
  authURL: string

  /**
   * URL we'll be listening to for callbacks
   */
  callbackURL: string

  /**
   * used for redirection
   */
  location: Location

  /**
   * used for storing
   */
  sessionStorage: Storage

  /**
   * used for event listeners
   */
  registerEventListener: eventListenerSignature

  /**
   * Static string with entry-point URL stored at app init
   * so that there is no risk of changes when Vue router gets it's hands on it
   */
  entrypointURL: string

  /**
   * multiply factor for token expiration
   * this will tell internal refresh system how much
   * before the token expiration we'll refresh the access token
   *
   * keep in mind that access token is exchanged on every app load
   */
  refreshFactor: number
}

interface Logger {
  debug(..._data: unknown[]): void
  info(..._data: unknown[]): void
  error(..._data: unknown[]): void
  warn(..._data: unknown[]): void
}

export class Auth {
  /**
   * Access token is only stored here (in-memory)!
   * we do not want to keep it in the local store
   */
  private [accessToken]?: string

  /**
   * Access token is only stored here (in-memory)!
   * we do not want to keep it in the local store
   */
  private [user]?: system.User

  /**
   * Name of the app that is using the auth plugin
   */
  readonly app: string

  readonly refreshFactor: number
  readonly verbose: boolean
  readonly authURL: string
  readonly callbackURL: string
  readonly location: Location
  readonly sessionStorage: Storage
  readonly registerEventListener: eventListenerSignature

  /**
   * Application entrypoint URL
   */
  readonly entrypointURL: string

  /**
   * Keeps track of timeout callback in case we re-run it before it timesout
   * @private
   */
  private refreshTimeout?: number
  private expiresIn: number

  /**
   * Revokes the impersonated session's token on logout; set by the app,
   * which holds the API client
   */
  private impersonationRevoker?: () => Promise<unknown>

  /**
   * What runs as the user signs out, before the page leaves: screens drop
   * what they kept in the browser for this user
   */
  private logoutListeners: Array<() => void> = []

  /**
   * The refresh exchange in flight, shared by every caller of refresh() and
   * by the scheduled refresh: the server retires a refresh token as it is
   * used, so a second exchange of the same one is refused
   */
  private refreshing?: Promise<RefreshOutcome>

  private $emit?: (_event: string, ..._args: unknown[]) => unknown
  private listeners = new Map<string, Set<(..._args: unknown[]) => void>>()

  constructor({
    app,
    verbose,
    authURL,
    callbackURL,
    entrypointURL,
    location,
    sessionStorage,
    refreshFactor,
    registerEventListener,
  }: AuthCtor) {
    if (refreshFactor >= 1 || refreshFactor <= 0) {
      throw new Error('refreshFactor should be between 0 and 1')
    }

    this.app = app
    this.verbose = verbose
    this.authURL = authURL
    this.callbackURL = callbackURL
    this.location = location
    this.sessionStorage = sessionStorage
    this.registerEventListener = registerEventListener
    this.refreshFactor = refreshFactor
    this.entrypointURL = entrypointURL
    this.expiresIn = 0

    this.log.debug('initialized auth plugin', {
      app,
      authURL,
      callbackURL,
      entrypointURL,
    })
  }

  // Vue 3 equivalent - setup emit function
  setupEmitter(_app: App): Auth {
    this.$emit = (event, ...args): void => {
      this.listeners.get(event)?.forEach(listener => listener(...args))
    }
    return this
  }

  on(event: string, listener: (..._args: unknown[]) => void): () => void {
    const set = this.listeners.get(event) ?? new Set<(..._args: unknown[]) => void>()
    set.add(listener)
    this.listeners.set(event, set)

    return () => this.off(event, listener)
  }

  off(event: string, listener: (..._args: unknown[]) => void): void {
    const set = this.listeners.get(event)
    if (!set) {
      return
    }

    set.delete(listener)
    if (set.size === 0) {
      this.listeners.delete(event)
    }
  }

  get axios(): AxiosInstance {
    return axios.create({ baseURL: this.authURL })
  }

  /**
   * wrapper for console (when in debug mode) or a simple no-op obj
   */
  get log(): Logger {
    if (this.verbose) {
      return console
    }

    const noop = (): void => {}

    return {
      debug: noop,
      info: noop,
      error: noop,
      warn: noop,
    }
  }

  /**
   * Returns function that returns current access token
   */
  get accessTokenFn(): () => string | undefined {
    return (): string | undefined => {
      return this[accessToken]
    }
  }

  /**
   * Handles initial authentication check
   *
   * handle function should be called immediately when application is created
   * it checks whether app was requested on an URL with /auth/callback at the end
   * if there is an error or code passed and handles that request appropriately:
   *
   *  .../auth/callback?code=... exchanged authorization code for access token
   *  .../auth/callback?error=... renders an error that we got from the oauth2 provider
   *
   * If handle was called without /auth/callback or without params mentioned above:
   *   if user is not authorized, redirect to the configured path to start oauth2 flow
   *   if user is authorized, continue with execution
   */
  async handle(req: URL = new URL(this.entrypointURL)): Promise<AuthInfo | null> {
    this.log.info('handling authentication')

    // State management
    const dup = this.handleStateManagement()
    if (dup) {
      this.log.debug('duplicate tab: unauthorized')
      throw new Error('Unauthenticated')
    }

    // Handle auth callback requests
    const params = new URLSearchParams(req.search)
    if (this.isCallback(req.pathname) && (params.has('error') || params.has('code'))) {
      if (params.has('error')) {
        throw new Error(params.get('error') || 'authentication flow failed with error')
      }

      this.log.info('handling authentication callback')
      return this.handleCallbackRoute(
        params.get('state'),
        params.has('code') ? (params.get('code') as string) : '',
      )
    }

    // Handle auth from the current system state
    this.log.info('handling authentication from state')
    return this.handleState()
  }

  /**
   * Flagging session storage
   *
   * Challenge with sessions and browser tabs:
   * Each browser tab & window interacts with an isolated session. When user clicks on a link to and wants to open
   * it in a new window or a tab, or when tab is duplicated, session contents are copied!
   *
   * Consequences of that are that two (or more) tabs end up with the same session
   * and the same refresh token, and we need to detect if we're dealing with refresh token in an old or new  session.
   *
   * With this function we start the final state and flag the session. This way we'll
   * know, after the redirection to the final location, if this is a final stage or not and if the refresh token
   * belongs to this session or not.
   */
  handleStateManagement(): boolean {
    // See if this is a duplicate
    const dup = this.sessionStorage.getItem(storeKeyFinalState) !== null
    this.markFinalState()
    return dup
  }

  // pagehide and pageshow only: an unload or beforeunload listener keeps the
  // page out of the browser's back/forward cache
  bindListeners(): void {
    this.registerEventListener('pagehide', () => {
      this.cleanFlags()
    })

    // a page back from the back/forward cache is live again without handle()
    this.registerEventListener('pageshow', ev => {
      if (ev.persisted) {
        this.markFinalState()
      }
    })
  }

  private markFinalState(): void {
    this.sessionStorage.setItem(storeKeyFinalState, Date.now().toString())
  }

  cleanFlags(): void {
    this.sessionStorage.removeItem(storeKeyFinalState)
  }

  /**
   * Called when refresh token is re-fetched.
   *
   * Cleanup aux items in the session store
   */
  completeFinalState(): void {
    this.sessionStorage.removeItem(storeKeyFlowStarted)

    const stateKey = /^auth\.state\.\w+\.location$/
    const stale: string[] = []
    for (let i = 0; i < this.sessionStorage.length; i++) {
      const key = this.sessionStorage.key(i)
      if (key !== null && stateKey.test(key)) {
        stale.push(key)
      }
    }
    stale.forEach(key => this.sessionStorage.removeItem(key))
  }

  /**
   * Exchanges the stored refresh token for a new access token, once for every
   * caller that asks while an exchange runs. Resolves false when there is
   * nothing to refresh with (an impersonated tab, no refresh token) or the
   * exchange failed.
   */
  refresh(): Promise<boolean> {
    return this.exchangeOnce().then(outcome => outcome === 'ok')
  }

  private exchangeOnce(): Promise<RefreshOutcome> {
    if (this.refreshing) {
      return this.refreshing
    }

    const refreshToken = this.sessionStorage.getItem(storeKeyRefreshToken)
    if (this.impersonation || !refreshToken) {
      return Promise.resolve('none')
    }

    this.refreshing = this.exchangeRefresh(refreshToken)
      .then(
        (): RefreshOutcome => 'ok',
        (err): RefreshOutcome => {
          this.log.error('refresh token exchange failed', err)
          const status = err?.response?.status
          const refused = err?.message === 'Unauthenticated' || (status >= 400 && status < 500)
          return refused ? 'refused' : 'failed'
        },
      )
      .finally(() => {
        this.refreshing = undefined
      })

    return this.refreshing
  }

  /**
   * The refresh the token's own timer asks for. A server that could not be
   * reached is asked again later and the person stays where they are; only a
   * token the server turned down, or none to offer, starts the sign-in flow.
   */
  private async scheduledRefresh(): Promise<void> {
    const outcome = await this.exchangeOnce()
    if (outcome === 'ok') {
      return
    }

    if (outcome === 'failed') {
      this.refreshTimeout = window.setTimeout(() => this.scheduledRefresh(), refreshRetryMs)
      return
    }

    this.startAuthenticationFlow()
  }

  /**
   * Exchanges the auth parameters for access & refresh token.
   *
   * If the parameters are correct and exchange is successful, the refresh token
   * gets stored in localStorage for further use, the access token and current user get stored
   * in-memory.
   *
   * Function will throw null when user is unauthenticated
   */
  async handleCallbackRoute(state: string | null, code: string): Promise<AuthInfo | null> {
    let finalLocation = this.entrypointURL

    if (state) {
      const storeKeyStateLocation = `auth.state.${state}.location`
      const tmp = this.sessionStorage.getItem(storeKeyStateLocation)
      if (tmp === null) {
        this.log.warn('state does not match, restarting authentication flow')
        this.startAuthenticationFlow()
        return null
      }

      if (!this.isCallback(tmp)) {
        // if by some coincidence we got callback URL to finalLocation
        // we'll silently ignore it and redirect user back to entrypoint
        finalLocation = tmp
      }

      this.sessionStorage.removeItem(storeKeyStateLocation)
    }

    this.log.info('authorization code received', code)
    const rsp = await this.exchangeCode(code)

    this.log.info('redirecting back to final destination', finalLocation)
    this.cleanFlags()
    this.location.assign(finalLocation)
    return rsp
  }

  /**
   * Checks current auth state; is access token loaded OR do we have a refresh token we can use
   *
   * check uses system API client verify given/current JWT
   *
   * If JWT is valid, it is stored into local storage alongside
   * loaded user.
   *
   * We're explicitly passing systemAPI to minimize plugin initialization complexity
   *
   * Function will throw null when user is unauthenticated
   */
  async handleState(): Promise<AuthInfo | null> {
    this.log.info('checking authentication')

    const imp = this.impersonation
    if (imp && !this[accessToken]) {
      if (imp.expiresAt <= Date.now()) {
        this.log.info('impersonation expired')
        this.endImpersonation()
        throw new Error('Unauthenticated')
      }

      this.log.info('impersonating, using the stored token')
      this[accessToken] = imp.jwt
      this.expiresIn = Math.floor((imp.expiresAt - Date.now()) / 1000)
      this.refreshTimeout = window.setTimeout(() => this.logout(), imp.expiresAt - Date.now())
    }

    if (this[accessToken]) {
      this.log.info('access token found')

      const headers = { Authorization: `Bearer ${this[accessToken]}` }

      this.log.info('fetching authentication info from ' + oauth2InfoURL)

      return this.axios
        .get(oauth2InfoURL, { headers })
        .then(({ data }) => {
          this.log.info('data fetch form info endpoint', { oauth2InfoURL, headers, data })

          const profile = { ...data, ...this.impersonation?.user }
          const authUser = new system.User({
            userID: profile.sub,
            meta: {
              preferredLanguage: profile.preferred_language || 'en',
              languageSetting: profile.language_setting || '',
              avatarID: profile.avatarID,
              theme: profile.theme,
              textDirection: profile.text_direction || '',
              homeApplicationID: profile.home_application_id,
            },
            ...profile,
          })

          this[user] = authUser

          this.bindListeners()
          return data
        })
        .catch(error => {
          this.log.error('data fetch form info endpoint failed', { oauth2InfoURL, headers, error })
          // assume invalid JWT and remove it
          this[accessToken] = undefined
          throw new Error('Unauthenticated')
        })
    }

    const refreshToken = this.sessionStorage.getItem(storeKeyRefreshToken)
    if (refreshToken) {
      this.log.debug('refresh token found', { refreshToken })

      /**
       * Only exchange refresh token if this is the final state (see startFinalState function for more details)
       *
       * If this is a duplicated-session, an error will be thrown and authentication will be (probably)
       * restarted by the caller.
       */
      this.log.info('refreshing token', refreshToken)

      /**
       * Refresh token found in the storage,
       * let's use it to get new access token
       */
      return this.exchangeRefresh(refreshToken).then(r => {
        this.bindListeners()
        return r
      })
    }

    throw new Error('Unauthenticated')
  }

  logout(): void {
    if (this.impersonation) {
      const revoke = this.impersonationRevoker ? this.impersonationRevoker() : Promise.resolve()
      revoke.catch(() => {}).finally(() => this.endImpersonation())
      return
    }

    this.logoutListeners.forEach(fn => {
      try {
        fn()
      } catch {
        // one screen's cleanup must not keep the user signed in
      }
    })
    this.pruneStore()

    this.location.assign(
      Make({
        url: `${this.authURL}/logout`,
        query: { back: this.location.toString() },
      }),
    )
  }

  /**
   * Starts new authentication flow
   *
   * The state is a random value the callback must bring back, and keys the
   * user's before-flow-start location
   */
  startAuthenticationFlow(): void {
    this.log.debug('starting new authentication flow')

    this.cleanFlags()
    this.incFlowCounter()

    const state = randomState()
    this.sessionStorage.setItem(
      `auth.state.${state}.location`,
      this.getRedirect(this.location.toString()),
    )

    this.location.assign(
      Make({
        url: `${this.authURL}` + oauth2FlowURL,
        query: {
          redirect_uri: this.callbackURL,
          scope: oauth2Scope,
          state,
        },
      }),
    )
  }

  getRedirect(url: string): string {
    const u = new URL(url)

    // In case someone started the flow on a callback route, default to the root
    // of the webapp.
    if (this.isCallback(u.pathname)) {
      u.pathname = ''
      u.search = ''
      u.hash = ''
    }

    return u.toString()
  }

  isCallback(url: string): boolean {
    return /\/auth\/callback$/.test(url)
  }

  /**
   * protects against too many tries when we try to auto-fix the "state does not match" error
   * by restarting the aut flow.
   */
  private incFlowCounter(): void {
    const aux = this.sessionStorage.getItem(storeKeyFlowStarted)
    if (aux === null) {
      this.sessionStorage.setItem(storeKeyFlowStarted, '1')
      return
    }

    const count = parseInt(this.sessionStorage.getItem(storeKeyFlowStarted) as string)
    if (count >= maxStartAttempts) {
      // Too many start attempts
      this.sessionStorage.removeItem(storeKeyFlowStarted)
      throw new Error('could not start authentication flow, too many attempts')
    }

    this.sessionStorage.setItem(storeKeyFlowStarted, (count + 1).toString())
  }

  startAutoLogout(): Promise<number> {
    const tkn = this.sessionStorage.getItem(storeKeyRefreshToken) || ''
    return this.exchangeRefresh(tkn)
      .then(() => {
        if (this.refreshTimeout) {
          window.clearTimeout(this.refreshTimeout)
        }

        return this.expiresIn
      })
      .catch(err => {
        this.log.error('refresh token exchange failed', err)
        throw err
      })
  }

  stopAutoLogout(): Promise<AuthInfo | null> {
    const tkn = this.sessionStorage.getItem(storeKeyRefreshToken) || ''
    return this.exchangeRefresh(tkn).catch(err => {
      this.log.error('refresh token exchange failed', err)
      throw err
    })
  }

  /**
   * Exchanges authorization code for access and refresh tokens
   */
  private async exchangeCode(code = ''): Promise<AuthInfo> {
    return this.oauth2token({
      code,
      scope: oauth2Scope,
      redirect_uri: this.callbackURL,
    }).then(oa2tr => this.procTokenResponse(oa2tr))
  }

  /**
   * Exchanges refresh token for new access and new refresh token
   *
   * After successful token exchange, we call response processing function
   * to update internals & stored values
   *
   * @param refreshToken
   */
  private async exchangeRefresh(refreshToken: string): Promise<AuthInfo | null> {
    /**
     * Finalize
     */
    this.completeFinalState()

    return this.oauth2token({
      refresh_token: refreshToken || '',
    })
      .then(oa2tr => this.procTokenResponse(oa2tr))
      .catch(err => {
        const { response: { data: { error = undefined } = {} } = {} } = err
        if (error === 'invalid_grant') {
          this.pruneStore()
          throw new Error('Unauthenticated')
        }
        throw err
      })
  }

  /**
   * Processes fetched token and stores it
   *
   * Access token is stored only to instance of this object
   * Refresh token is stored only to local store
   *
   * @param oa2tkn OAuth2 token response
   * @private
   */
  private procTokenResponse(oa2tkn: OAuth2TokenResponse): AuthInfo {
    this.log.debug('new token', oa2tkn)

    if (this.refreshTimeout) {
      window.clearTimeout(this.refreshTimeout)
    }

    this.expiresIn = oa2tkn.expires_in

    const timeout = this.expiresIn * this.refreshFactor

    this.log.debug('setting up refresh timeout callback', {
      expires_in: this.expiresIn,
      timeout,
    })

    // Schedule next refresh
    this.refreshTimeout = window.setTimeout(() => this.scheduledRefresh(), 1000 * timeout)

    this.sessionStorage.setItem(storeKeyRefreshToken, oa2tkn.refresh_token)

    const u = new system.User({
      userID: oa2tkn.sub,
      meta: {
        preferredLanguage: oa2tkn.preferred_language || 'en',
        languageSetting: oa2tkn.language_setting || '',
        avatarID: oa2tkn.avatarID,
        theme: oa2tkn.theme,
        textDirection: oa2tkn.text_direction || '',
        homeApplicationID: oa2tkn.home_application_id,
      },
      ...oa2tkn,
    })

    this[accessToken] = oa2tkn.access_token
    this[user] = u

    if (this.$emit) {
      this.$emit('auth-token-processed', {
        user: u,
        accessToken: this[accessToken],
      })
    }

    return {
      accessTokenFn: (): string | undefined => {
        return this[accessToken]
      },
      user: u,
    }
  }

  /**
   * oauth2token exchanges authorization code or refresh token for (new) access token
   *
   * @param payload
   * @private
   */
  private async oauth2token(payload: Record<string, string>): Promise<OAuth2TokenResponse> {
    const data = new URLSearchParams()

    this.log.debug('exchanging for token', payload)

    Object.entries(payload).forEach(([key, value]) => {
      data.set(key, value)
    })

    const config = {
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    }

    return this.axios.post(oauth2FlowURL, data, config).then(({ data }) => data)
  }

  /**
   * The impersonation this tab runs as, if any
   */
  get impersonation(): Impersonation | undefined {
    try {
      const raw = this.sessionStorage.getItem(storeKeyImpersonation)
      return raw ? (JSON.parse(raw) as Impersonation) : undefined
    } catch {
      return undefined
    }
  }

  setImpersonationRevoker(fn: () => Promise<unknown>): void {
    this.impersonationRevoker = fn
  }

  /**
   * Registers fn to run when the user signs out; returns what unregisters it
   */
  onLogout(fn: () => void): () => void {
    this.logoutListeners.push(fn)
    return () => {
      this.logoutListeners = this.logoutListeners.filter(l => l !== fn)
    }
  }

  /**
   * Opens a new tab acting as another user. The tab is opened before start()
   * runs so the click still counts as the user's gesture; start() asks the API
   * for the token, which goes into the new tab's own session storage and never
   * into a URL. Clearing it first drops the copy of this tab's storage the
   * browser hands an opened window.
   */
  async openImpersonation(start: () => Promise<ImpersonationStart>, url: string): Promise<void> {
    const win = window.open('', '_blank')
    if (!win) {
      throw new Error('could not open a new tab')
    }

    try {
      const { jwt, expiresIn, impersonatorID, user } = await start()
      const imp: Impersonation = {
        jwt,
        impersonatorID,
        user: {
          name: user?.name,
          email: user?.email,
          handle: user?.handle,
          avatarID: user?.avatarID,
          preferred_language: user?.preferred_language,
          theme: user?.theme,
          home_application_id: user?.home_application_id,
        },
        expiresAt: Date.now() + expiresIn * 1000,
      }

      win.sessionStorage.clear()
      win.sessionStorage.setItem(storeKeyImpersonation, JSON.stringify(imp))
      win.location.href = url
    } catch (err) {
      win.close()
      throw err
    }
  }

  private endImpersonation(): void {
    this.pruneStore()
    window.close()

    // a tab the script did not open stays open, and reloads as its own user
    this.location.assign(this.entrypointURL)
  }

  private pruneStore(): void {
    this[accessToken] = undefined
    this[user] = undefined
    this.sessionStorage.clear()
  }

  get accessToken(): string | undefined {
    return this[accessToken]
  }

  get user(): system.User | undefined {
    return this[user]
  }
}

// Vue 3 Plugin interface
interface Auth2PluginOptions extends Partial<AuthCtor> {
  rootApp?: boolean
}

export default {
  install(app: App, opts: Auth2PluginOptions = {}): void {
    let {
      app: appName = '',
      rootApp = false,
      authURL = '',
      callbackURL = '',
      verbose = undefined,
      refreshFactor = 0.75,
      entrypointURL = window.location.toString(),
      location = window.location,
      sessionStorage = window.sessionStorage,
      registerEventListener = window.addEventListener.bind(window),
    } = opts

    if (!authURL) {
      /**
       * authURL not explicitly set, try to auto-configure from properties set on window variable
       * (most likely through config.js)
       */

      // @ts-ignore
      const { HumanAPI = undefined, HumanAuth = undefined } = window

      switch (true) {
        case !!HumanAuth:
          /**
           * @Human authentication endpoints location is set explicitly:
           */
          authURL = HumanAuth
          break
        case !!HumanAPI && /\/api$/.test(HumanAPI):
          /**
           * @Human API base-url is explicitly set and string ends with /api,
           * do a leap of faith and replace it with /auth, so that
           * human.example.tld/api becomes human.example.tld/auth
           */
          authURL = HumanAPI.replace('/api', '/auth')
          break
        case !!HumanAPI:
          /**
           * @Human API base-url is explicitly set. Since it does not end with /api
           * we will assume api is served directly on root of that domain and we'll just append the /auth suffix
           * so that human.example.tld becomes human.example.tld/auth
           */
          authURL = HumanAPI + '/auth'
          break
        default:
          throw new Error('failed to configure auth authURL')
      }
    }

    if (!callbackURL) {
      if (!appName) {
        throw new Error("can not construct callbackURL; specify 'callbackURL' or 'app' property")
      }

      // @ts-ignore
      const { HumanWebapp = undefined } = window
      const callbackPath = 'auth/callback'

      if (HumanWebapp) {
        // construct redirect URL fallback from configured human webapp
        callbackURL = Make({ url: `${HumanWebapp}` })
      } else {
        // Try to get callbackURL from <base> tag's href value
        const baseTags = document.getElementsByTagName('base')
        if (baseTags.length === 1) {
          callbackURL = baseTags[0].href
        }

        if (!callbackURL) {
          // construct redirect URL fallback from current location
          // note: host contains port, hostname does not!
          const { protocol, host } = location
          callbackURL = `${protocol}//${host}`
        }
      }

      if (!rootApp) {
        callbackURL = callbackURL.replace(/\/$/, '') + `/${appName}`
      }

      callbackURL = callbackURL.replace(/\/$/, '') + `/${callbackPath}`
    }

    if (verbose === undefined) {
      // enable debug (when not expl. disabled on localhost)
      verbose =
        location.hostname === 'localhost' ||
        window.location.search.includes('verboseAuth') ||
        !!window.localStorage.getItem('auth.verbose') ||
        !!window.sessionStorage.getItem('auth.verbose')
    }

    const authInstance = new Auth({
      app: appName,
      verbose,
      authURL,
      callbackURL,
      location,
      sessionStorage,
      entrypointURL,
      refreshFactor,
      registerEventListener,
    }).setupEmitter(app)

    // Vue 3 way: Add to globalProperties for Options API compatibility
    app.config.globalProperties.$Auth = authInstance

    // Vue 3 way: Provide for Composition API
    app.provide('$Auth', authInstance)
  },
}
