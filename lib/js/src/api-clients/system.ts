// This is a generated file.
// See README.md file for update instructions

import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios'

interface KV {
  [header: string]: unknown
}

interface Headers {
  [header: string]: string
}

interface Ctor {
  baseURL?: string
  accessTokenFn?: () => string | undefined
  headers?: Headers
}

interface HumanErrorDetail {
  kind?: string
  message?: string
  meta?: { [key: string]: unknown }
}

interface HumanError {
  message?: string
  details?: HumanErrorDetail[]
  meta?: { type?: string; [key: string]: unknown }
}

// `type` is the error's stable name ("staleData", "notFound"), the one part
// of the server's meta that survives production masking; the message is
// translated and may be reworded.
export interface HumanApiError extends Error {
  details?: HumanErrorDetail[]
  type?: string
}

interface HumanResponse {
  error?: string | HumanError
  response?: unknown
}

// The API reports failure in the body of a 200, as either a bare string or an
// { message } object. Both reach callers as an Error so that a catch block can
// read .message and stringify to something a user can act on.
//
// `details` rides along where the API sends it: record validation reports one
// entry per issue, each naming the field it belongs to, and the summary message
// on its own ("2 issue(s) found") says nothing a caller can place or act on.
function stdResolve(response: AxiosResponse<HumanResponse>): KV | Promise<never> {
  if (response.data.error) {
    const err = response.data.error
    if (typeof err === 'string') {
      return Promise.reject(new Error(err))
    }

    const out: HumanApiError = new Error(err.message || 'unknown error')
    if (Array.isArray(err.details) && err.details.length > 0) {
      out.details = err.details
    }
    if (typeof err.meta?.type === 'string' && err.meta.type) {
      out.type = err.meta.type
    }

    return Promise.reject(out)
  } else if (response.data.response) {
    return response.data.response as KV
  } else {
    return response.data as KV
  }
}

export default class System {
  protected baseURL?: string
  protected accessTokenFn?: () => string | undefined
  protected headers: Headers = {}

  constructor({ baseURL, headers, accessTokenFn }: Ctor) {
    this.baseURL = baseURL
    this.accessTokenFn = accessTokenFn
    this.headers = {
      /**
       * All we send is JSON
       */
      'Content-Type': 'application/json',
    }

    this.setHeaders(headers)
  }

  setAccessTokenFn(fn: () => string | undefined): System {
    this.accessTokenFn = fn
    return this
  }

  setHeaders(headers?: Headers): System {
    if (typeof headers === 'object') {
      this.headers = headers
    }

    return this
  }

  setHeader(name: string, value: string | undefined): System {
    if (value === undefined) {
      delete this.headers[name]
    } else {
      this.headers[name] = value
    }

    return this
  }

  api(): AxiosInstance {
    const headers = { ...this.headers }
    const accessToken = this.accessTokenFn ? this.accessTokenFn() : undefined
    if (accessToken) {
      headers.Authorization = 'Bearer ' + accessToken
    }

    return axios.create({
      withCredentials: true,
      baseURL: this.baseURL,
      headers,
    })
  }

  // Impersonate a user
  async authImpersonate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.authImpersonateEndpoint(),
    }
    cfg.data = {
      userID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authImpersonateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authImpersonate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authImpersonateEndpoint(): string {
    return '/auth/impersonate'
  }

  // End impersonation and revoke its token
  async authImpersonateEnd(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.authImpersonateEndEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authImpersonateEndCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authImpersonateEnd(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authImpersonateEndEndpoint(): string {
    return '/auth/impersonate/end'
  }

  // List clients
  async authClientList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, projectID, query, deleted, labels, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.authClientListEndpoint(),
    }
    cfg.params = {
      handle,
      projectID,
      query,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientListEndpoint(): string {
    return '/auth/clients/'
  }

  // Create client
  async authClientCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      handle,
      projectID,
      meta,
      validGrant,
      redirectURI,
      scope,
      trusted,
      enabled,
      validFrom,
      expiresAt,
      security,
      labels,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.authClientCreateEndpoint(),
    }
    cfg.data = {
      handle,
      projectID,
      meta,
      validGrant,
      redirectURI,
      scope,
      trusted,
      enabled,
      validFrom,
      expiresAt,
      security,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientCreateEndpoint(): string {
    return '/auth/clients/'
  }

  // Update user details
  async authClientUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      clientID,
      handle,
      meta,
      validGrant,
      redirectURI,
      scope,
      trusted,
      enabled,
      validFrom,
      expiresAt,
      security,
      labels,
      updatedAt,
    } = (a as KV) || {}
    if (!clientID) {
      throw Error('field clientID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.authClientUpdateEndpoint({
        clientID,
      }),
    }
    cfg.data = {
      handle,
      meta,
      validGrant,
      redirectURI,
      scope,
      trusted,
      enabled,
      validFrom,
      expiresAt,
      security,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientUpdateEndpoint(a: KV): string {
    const { clientID } = a || {}
    return `/auth/clients/${clientID}`
  }

  // Read client details
  async authClientRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { clientID } = (a as KV) || {}
    if (!clientID) {
      throw Error('field clientID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.authClientReadEndpoint({
        clientID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientReadEndpoint(a: KV): string {
    const { clientID } = a || {}
    return `/auth/clients/${clientID}`
  }

  // Remove client
  async authClientDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { clientID } = (a as KV) || {}
    if (!clientID) {
      throw Error('field clientID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.authClientDeleteEndpoint({
        clientID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientDeleteEndpoint(a: KV): string {
    const { clientID } = a || {}
    return `/auth/clients/${clientID}`
  }

  // Undelete client
  async authClientUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { clientID } = (a as KV) || {}
    if (!clientID) {
      throw Error('field clientID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.authClientUndeleteEndpoint({
        clientID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientUndeleteEndpoint(a: KV): string {
    const { clientID } = a || {}
    return `/auth/clients/${clientID}/undelete`
  }

  // Regenerate client&#x27;s secret
  async authClientRegenerateSecret(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { clientID } = (a as KV) || {}
    if (!clientID) {
      throw Error('field clientID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.authClientRegenerateSecretEndpoint({
        clientID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientRegenerateSecretCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientRegenerateSecret(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientRegenerateSecretEndpoint(a: KV): string {
    const { clientID } = a || {}
    return `/auth/clients/${clientID}/secret`
  }

  // Exposes client&#x27;s secret
  async authClientExposeSecret(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { clientID } = (a as KV) || {}
    if (!clientID) {
      throw Error('field clientID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.authClientExposeSecretEndpoint({
        clientID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  authClientExposeSecretCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.authClientExposeSecret(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  authClientExposeSecretEndpoint(a: KV): string {
    const { clientID } = a || {}
    return `/auth/clients/${clientID}/secret`
  }

  // Evaluate expressions
  async expressionEvaluate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { variables, expressions } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.expressionEvaluateEndpoint(),
    }
    cfg.data = {
      variables,
      expressions,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  expressionEvaluateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.expressionEvaluate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  expressionEvaluateEndpoint(): string {
    return '/expressions/evaluate'
  }

  // List settings
  async settingsList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { prefix } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.settingsListEndpoint(),
    }
    cfg.params = {
      prefix,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  settingsListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.settingsList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  settingsListEndpoint(): string {
    return '/settings/'
  }

  // Update settings
  async settingsUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { values } = (a as KV) || {}
    if (!values) {
      throw Error('field values is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.settingsUpdateEndpoint(),
    }
    cfg.data = {
      values,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  settingsUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.settingsUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  settingsUpdateEndpoint(): string {
    return '/settings/'
  }

  // Get a value for a key
  async settingsGet(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { key, ownerID } = (a as KV) || {}
    if (!key) {
      throw Error('field key is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.settingsGetEndpoint({
        key,
      }),
    }
    cfg.params = {
      ownerID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  settingsGetCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.settingsGet(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  settingsGetEndpoint(a: KV): string {
    const { key } = a || {}
    return `/settings/${key}`
  }

  // Set value for specific setting
  async settingsSet(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { key, upload, ownerID } = (a as KV) || {}
    if (!key) {
      throw Error('field key is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.settingsSetEndpoint({
        key,
      }),
    }
    cfg.data = {
      upload,
      ownerID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  settingsSetCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.settingsSet(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  settingsSetEndpoint(a: KV): string {
    const { key } = a || {}
    return `/settings/${key}`
  }

  // Current compose settings
  async settingsCurrent(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.settingsCurrentEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  settingsCurrentCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.settingsCurrent(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  settingsCurrentEndpoint(): string {
    return '/settings/current'
  }

  // How the server protects data in transit and at rest, as configured when it started
  async settingsEncryption(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.settingsEncryptionEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  settingsEncryptionCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.settingsEncryption(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  settingsEncryptionEndpoint(): string {
    return '/settings/encryption'
  }

  // List the chart colour schemes a chart may use
  async chartColorSchemeList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chartColorSchemeListEndpoint(),
    }
    cfg.params = {
      projectID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chartColorSchemeListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chartColorSchemeList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chartColorSchemeListEndpoint(): string {
    return '/chart-color-schemes/'
  }

  // Create a chart colour scheme
  async chartColorSchemeCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { name, colors, projectID } = (a as KV) || {}
    if (!name) {
      throw Error('field name is empty')
    }
    if (!colors) {
      throw Error('field colors is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chartColorSchemeCreateEndpoint(),
    }
    cfg.data = {
      name,
      colors,
      projectID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chartColorSchemeCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chartColorSchemeCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chartColorSchemeCreateEndpoint(): string {
    return '/chart-color-schemes/'
  }

  // Change a chart colour scheme&#x27;s name and colours
  async chartColorSchemeUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { schemeID, name, colors } = (a as KV) || {}
    if (!schemeID) {
      throw Error('field schemeID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    if (!colors) {
      throw Error('field colors is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chartColorSchemeUpdateEndpoint({
        schemeID,
      }),
    }
    cfg.data = {
      name,
      colors,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chartColorSchemeUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chartColorSchemeUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chartColorSchemeUpdateEndpoint(a: KV): string {
    const { schemeID } = a || {}
    return `/chart-color-schemes/${schemeID}`
  }

  // Delete a chart colour scheme
  async chartColorSchemeDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { schemeID } = (a as KV) || {}
    if (!schemeID) {
      throw Error('field schemeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chartColorSchemeDeleteEndpoint({
        schemeID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chartColorSchemeDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chartColorSchemeDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chartColorSchemeDeleteEndpoint(a: KV): string {
    const { schemeID } = a || {}
    return `/chart-color-schemes/${schemeID}`
  }

  // List roles
  async roleList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      query,
      handle,
      name,
      kind,
      memberID,
      userGroupID,
      projectID,
      roleID,
      incMembers,
      deleted,
      archived,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.roleListEndpoint(),
    }
    cfg.params = {
      query,
      handle,
      name,
      kind,
      memberID,
      userGroupID,
      projectID,
      roleID,
      incMembers,
      deleted,
      archived,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleListEndpoint(): string {
    return '/roles/'
  }

  // Update role details
  async roleCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { name, handle, projectID, members, meta, labels } = (a as KV) || {}
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleCreateEndpoint(),
    }
    cfg.data = {
      name,
      handle,
      projectID,
      members,
      meta,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleCreateEndpoint(): string {
    return '/roles/'
  }

  // Update role details
  async roleUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, name, handle, members, meta, labels, updatedAt } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.roleUpdateEndpoint({
        roleID,
      }),
    }
    cfg.data = {
      name,
      handle,
      members,
      meta,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleUpdateEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}`
  }

  // Read role details and memberships
  async roleRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.roleReadEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleReadEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}`
  }

  // Remove role
  async roleDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.roleDeleteEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleDeleteEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}`
  }

  // Archive role
  async roleArchive(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleArchiveEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleArchiveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleArchive(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleArchiveEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/archive`
  }

  // Unarchive role
  async roleUnarchive(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleUnarchiveEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleUnarchiveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleUnarchive(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleUnarchiveEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/unarchive`
  }

  // Undelete role
  async roleUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleUndeleteEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleUndeleteEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/undelete`
  }

  // Move role to different organisation
  async roleMove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, organisationID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!organisationID) {
      throw Error('field organisationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleMoveEndpoint({
        roleID,
      }),
    }
    cfg.data = {
      organisationID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleMoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleMove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleMoveEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/move`
  }

  // Merge one role into another
  async roleMerge(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, destination } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!destination) {
      throw Error('field destination is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleMergeEndpoint({
        roleID,
      }),
    }
    cfg.data = {
      destination,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleMergeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleMerge(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleMergeEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/merge`
  }

  // Returns all role members
  async roleMemberList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.roleMemberListEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleMemberListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleMemberList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleMemberListEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/members`
  }

  // Add user group to a user group
  async roleMemberAddGroup(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, userGroupID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleMemberAddGroupEndpoint({
        roleID,
        userGroupID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleMemberAddGroupCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleMemberAddGroup(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleMemberAddGroupEndpoint(a: KV): string {
    const { roleID, userGroupID } = a || {}
    return `/roles/${roleID}/member-g/${userGroupID}`
  }

  // Add member to a role
  async roleMemberAdd(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, userID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleMemberAddEndpoint({
        roleID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleMemberAddCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleMemberAdd(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleMemberAddEndpoint(a: KV): string {
    const { roleID, userID } = a || {}
    return `/roles/${roleID}/member/${userID}`
  }

  // Remove member from a role
  async roleMemberRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, userID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.roleMemberRemoveEndpoint({
        roleID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleMemberRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleMemberRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleMemberRemoveEndpoint(a: KV): string {
    const { roleID, userID } = a || {}
    return `/roles/${roleID}/member/${userID}`
  }

  // Remove user group from a role
  async roleMemberRemoveGroup(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, userGroupID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.roleMemberRemoveGroupEndpoint({
        roleID,
        userGroupID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleMemberRemoveGroupCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleMemberRemoveGroup(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleMemberRemoveGroupEndpoint(a: KV): string {
    const { roleID, userGroupID } = a || {}
    return `/roles/${roleID}/member-g/${userGroupID}`
  }

  // Fire system:role trigger
  async roleTriggerScript(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, script, args } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!script) {
      throw Error('field script is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleTriggerScriptEndpoint({
        roleID,
      }),
    }
    cfg.data = {
      script,
      args,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleTriggerScriptCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleTriggerScript(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleTriggerScriptEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/trigger`
  }

  // Clone permission settings to a role
  async roleCloneRules(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, cloneToRoleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!cloneToRoleID) {
      throw Error('field cloneToRoleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.roleCloneRulesEndpoint({
        roleID,
      }),
    }
    cfg.params = {
      cloneToRoleID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  roleCloneRulesCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.roleCloneRules(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  roleCloneRulesEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/roles/${roleID}/rules/clone`
  }

  // List user groups
  async userGroupList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      query,
      memberID,
      projectID,
      userGroupID,
      deleted,
      archived,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userGroupListEndpoint(),
    }
    cfg.params = {
      query,
      memberID,
      projectID,
      userGroupID,
      deleted,
      archived,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupListEndpoint(): string {
    return '/user-groups/'
  }

  // Update user groups details
  async userGroupCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, projectID, members, config, meta, labels } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userGroupCreateEndpoint(),
    }
    cfg.data = {
      handle,
      projectID,
      members,
      config,
      meta,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupCreateEndpoint(): string {
    return '/user-groups/'
  }

  // Update user group details
  async userGroupUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userGroupID, handle, members, config, meta, labels, updatedAt } = (a as KV) || {}
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.userGroupUpdateEndpoint({
        userGroupID,
      }),
    }
    cfg.data = {
      handle,
      members,
      config,
      meta,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupUpdateEndpoint(a: KV): string {
    const { userGroupID } = a || {}
    return `/user-groups/${userGroupID}`
  }

  // Read user group details and memberships
  async userGroupRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userGroupID } = (a as KV) || {}
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userGroupReadEndpoint({
        userGroupID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupReadEndpoint(a: KV): string {
    const { userGroupID } = a || {}
    return `/user-groups/${userGroupID}`
  }

  // Remove user group
  async userGroupDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userGroupID } = (a as KV) || {}
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.userGroupDeleteEndpoint({
        userGroupID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupDeleteEndpoint(a: KV): string {
    const { userGroupID } = a || {}
    return `/user-groups/${userGroupID}`
  }

  // Undelete user group
  async userGroupUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userGroupID } = (a as KV) || {}
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userGroupUndeleteEndpoint({
        userGroupID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupUndeleteEndpoint(a: KV): string {
    const { userGroupID } = a || {}
    return `/user-groups/${userGroupID}/undelete`
  }

  // Returns all user group members
  async userGroupMemberList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userGroupID } = (a as KV) || {}
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userGroupMemberListEndpoint({
        userGroupID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupMemberListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupMemberList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupMemberListEndpoint(a: KV): string {
    const { userGroupID } = a || {}
    return `/user-groups/${userGroupID}/members`
  }

  // Add member to a user group
  async userGroupMemberAdd(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userGroupID, userID } = (a as KV) || {}
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userGroupMemberAddEndpoint({
        userGroupID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupMemberAddCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupMemberAdd(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupMemberAddEndpoint(a: KV): string {
    const { userGroupID, userID } = a || {}
    return `/user-groups/${userGroupID}/member/${userID}`
  }

  // Remove a member from a project&#x27;s user group, back to the default group
  async userGroupMemberRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userGroupID, userID } = (a as KV) || {}
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.userGroupMemberRemoveEndpoint({
        userGroupID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userGroupMemberRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userGroupMemberRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userGroupMemberRemoveEndpoint(a: KV): string {
    const { userGroupID, userID } = a || {}
    return `/user-groups/${userGroupID}/member/${userID}`
  }

  // Search users (Directory)
  async userList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      userID,
      roleID,
      query,
      username,
      email,
      handle,
      kind,
      incDeleted,
      incSuspended,
      deleted,
      suspended,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userListEndpoint(),
    }
    cfg.params = {
      userID,
      roleID,
      query,
      username,
      email,
      handle,
      kind,
      incDeleted,
      incSuspended,
      deleted,
      suspended,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userListEndpoint(): string {
    return '/users/'
  }

  // Create user
  async userCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { email, name, handle, userGroupID, kind, labels, meta } = (a as KV) || {}
    if (!email) {
      throw Error('field email is empty')
    }
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userCreateEndpoint(),
    }
    cfg.data = {
      email,
      name,
      handle,
      userGroupID,
      kind,
      labels,
      meta,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userCreateEndpoint(): string {
    return '/users/'
  }

  // Update user details
  async userUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID, email, name, handle, userGroupID, kind, labels, meta, updatedAt } =
      (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    if (!email) {
      throw Error('field email is empty')
    }
    if (!userGroupID) {
      throw Error('field userGroupID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.userUpdateEndpoint({
        userID,
      }),
    }
    cfg.data = {
      email,
      name,
      handle,
      userGroupID,
      kind,
      labels,
      meta,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userUpdateEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}`
  }

  // Patch user (experimental)
  async userPartialUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.userPartialUpdateEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userPartialUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userPartialUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userPartialUpdateEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}`
  }

  // Read user details
  async userRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userReadEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userReadEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}`
  }

  // Remove user
  async userDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.userDeleteEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userDeleteEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}`
  }

  // Suspend user
  async userSuspend(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userSuspendEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userSuspendCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userSuspend(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userSuspendEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/suspend`
  }

  // Unsuspend user
  async userUnsuspend(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userUnsuspendEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userUnsuspendCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userUnsuspend(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userUnsuspendEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/unsuspend`
  }

  // Undelete user
  async userUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userUndeleteEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userUndeleteEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/undelete`
  }

  // Set&#x27;s or changes user&#x27;s password
  async userSetPassword(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID, password } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userSetPasswordEndpoint({
        userID,
      }),
    }
    cfg.data = {
      password,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userSetPasswordCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userSetPassword(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userSetPasswordEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/password`
  }

  // Add member to a role
  async userMembershipList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userMembershipListEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userMembershipListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userMembershipList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userMembershipListEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/membership`
  }

  // Add role to a user
  async userMembershipAdd(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, userID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userMembershipAddEndpoint({
        roleID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userMembershipAddCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userMembershipAdd(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userMembershipAddEndpoint(a: KV): string {
    const { roleID, userID } = a || {}
    return `/users/${userID}/membership/${roleID}`
  }

  // Remove role from a user
  async userMembershipRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, userID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.userMembershipRemoveEndpoint({
        roleID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userMembershipRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userMembershipRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userMembershipRemoveEndpoint(a: KV): string {
    const { roleID, userID } = a || {}
    return `/users/${userID}/membership/${roleID}`
  }

  // Fire system:user trigger
  async userTriggerScript(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID, script, args } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    if (!script) {
      throw Error('field script is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userTriggerScriptEndpoint({
        userID,
      }),
    }
    cfg.data = {
      script,
      args,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userTriggerScriptCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userTriggerScript(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userTriggerScriptEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/trigger`
  }

  // Remove all auth sessions of user
  async userSessionsRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.userSessionsRemoveEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userSessionsRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userSessionsRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userSessionsRemoveEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/sessions`
  }

  // Email the user an invitation to set a password and sign in
  async userSendInvite(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userSendInviteEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userSendInviteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userSendInvite(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userSendInviteEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/invite`
  }

  // List user&#x27;s credentials
  async userListCredentials(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userListCredentialsEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userListCredentialsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userListCredentials(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userListCredentialsEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/credentials`
  }

  // List user&#x27;s credentials
  async userDeleteCredentials(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID, credentialsID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    if (!credentialsID) {
      throw Error('field credentialsID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.userDeleteCredentialsEndpoint({
        userID,
        credentialsID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userDeleteCredentialsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userDeleteCredentials(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userDeleteCredentialsEndpoint(a: KV): string {
    const { userID, credentialsID } = a || {}
    return `/users/${userID}/credentials/${credentialsID}`
  }

  // User&#x27;s profile avatar
  async userProfileAvatar(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID, upload, width, height } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userProfileAvatarEndpoint({
        userID,
      }),
    }
    cfg.data = {
      upload,
      width,
      height,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userProfileAvatarCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userProfileAvatar(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userProfileAvatarEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/avatar`
  }

  // User profile avatar initial
  async userProfileAvatarInitial(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID, avatarColor, avatarBgColor } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userProfileAvatarInitialEndpoint({
        userID,
      }),
    }
    cfg.data = {
      avatarColor,
      avatarBgColor,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userProfileAvatarInitialCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userProfileAvatarInitial(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userProfileAvatarInitialEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/avatar-initial`
  }

  // delete user&#x27;s profile avatar
  async userDeleteAvatar(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { userID } = (a as KV) || {}
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.userDeleteAvatarEndpoint({
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userDeleteAvatarCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userDeleteAvatar(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userDeleteAvatarEndpoint(a: KV): string {
    const { userID } = a || {}
    return `/users/${userID}/avatar`
  }

  // Export users
  async userExport(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { filename, inclRoleMembership, inclRoles } = (a as KV) || {}
    if (!filename) {
      throw Error('field filename is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.userExportEndpoint({
        filename,
      }),
    }
    cfg.params = {
      inclRoleMembership,
      inclRoles,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userExportCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userExport(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userExportEndpoint(a: KV): string {
    const { filename } = a || {}
    return `/users/export/${filename}.zip`
  }

  // Import users
  async userImport(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.userImportEndpoint(),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  userImportCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.userImport(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  userImportEndpoint(): string {
    return '/users/import'
  }

  // Search drivers
  async dalDriverList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dalDriverListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalDriverListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalDriverList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalDriverListEndpoint(): string {
    return '/dal/drivers/'
  }

  // Search schema alterations
  async dalSchemaAlterationList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      alterationID,
      batchID,
      resource,
      resourceType,
      kind,
      deleted,
      completed,
      dismissed,
      incTotal,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dalSchemaAlterationListEndpoint(),
    }
    cfg.params = {
      alterationID,
      batchID,
      resource,
      resourceType,
      kind,
      deleted,
      completed,
      dismissed,
      incTotal,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalSchemaAlterationListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalSchemaAlterationList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalSchemaAlterationListEndpoint(): string {
    return '/dal/schema/alterations/'
  }

  // Read alteration details
  async dalSchemaAlterationRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { alterationID } = (a as KV) || {}
    if (!alterationID) {
      throw Error('field alterationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dalSchemaAlterationReadEndpoint({
        alterationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalSchemaAlterationReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalSchemaAlterationRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalSchemaAlterationReadEndpoint(a: KV): string {
    const { alterationID } = a || {}
    return `/dal/schema/alterations/${alterationID}`
  }

  // Apply alterations
  async dalSchemaAlterationApply(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { alterationID } = (a as KV) || {}
    if (!alterationID) {
      throw Error('field alterationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.dalSchemaAlterationApplyEndpoint(),
    }
    cfg.params = {
      alterationID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalSchemaAlterationApplyCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalSchemaAlterationApply(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalSchemaAlterationApplyEndpoint(): string {
    return '/dal/schema/alterations/apply'
  }

  // Dismiss alterations
  async dalSchemaAlterationDismiss(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { alterationID } = (a as KV) || {}
    if (!alterationID) {
      throw Error('field alterationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.dalSchemaAlterationDismissEndpoint(),
    }
    cfg.params = {
      alterationID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalSchemaAlterationDismissCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalSchemaAlterationDismiss(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalSchemaAlterationDismissEndpoint(): string {
    return '/dal/schema/alterations/dismiss'
  }

  // Search connections (Directory)
  async dalConnectionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, handle, type, query, deleted, incTotal, limit, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dalConnectionListEndpoint(),
    }
    cfg.params = {
      connectionID,
      handle,
      type,
      query,
      deleted,
      incTotal,
      limit,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalConnectionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalConnectionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalConnectionListEndpoint(): string {
    return '/dal/connections/'
  }

  // Create connection
  async dalConnectionCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, type, meta, config } = (a as KV) || {}
    if (!type) {
      throw Error('field type is empty')
    }
    if (!meta) {
      throw Error('field meta is empty')
    }
    if (!config) {
      throw Error('field config is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.dalConnectionCreateEndpoint(),
    }
    cfg.data = {
      handle,
      type,
      meta,
      config,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalConnectionCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalConnectionCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalConnectionCreateEndpoint(): string {
    return '/dal/connections/'
  }

  // Update connection details
  async dalConnectionUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, handle, type, meta, config, updatedAt } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!type) {
      throw Error('field type is empty')
    }
    if (!meta) {
      throw Error('field meta is empty')
    }
    if (!config) {
      throw Error('field config is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.dalConnectionUpdateEndpoint({
        connectionID,
      }),
    }
    cfg.data = {
      handle,
      type,
      meta,
      config,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalConnectionUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalConnectionUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalConnectionUpdateEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/dal/connections/${connectionID}`
  }

  // Read connection details
  async dalConnectionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dalConnectionReadEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalConnectionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalConnectionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalConnectionReadEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/dal/connections/${connectionID}`
  }

  // Remove connection
  async dalConnectionDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.dalConnectionDeleteEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalConnectionDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalConnectionDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalConnectionDeleteEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/dal/connections/${connectionID}`
  }

  // Undelete connection
  async dalConnectionUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.dalConnectionUndeleteEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dalConnectionUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dalConnectionUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dalConnectionUndeleteEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/dal/connections/${connectionID}/undelete`
  }

  // List applications
  async applicationList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      name,
      query,
      deleted,
      projectID,
      labels,
      flags,
      incFlags,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.applicationListEndpoint(),
    }
    cfg.params = {
      name,
      query,
      deleted,
      projectID,
      labels,
      flags,
      incFlags,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationListEndpoint(): string {
    return '/application/'
  }

  // Create application
  async applicationCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { name, enabled, weight, meta, unify, config, labels, projectID } = (a as KV) || {}
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationCreateEndpoint(),
    }
    cfg.data = {
      name,
      enabled,
      weight,
      meta,
      unify,
      config,
      labels,
      projectID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationCreateEndpoint(): string {
    return '/application/'
  }

  // Update user details
  async applicationUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, name, enabled, weight, meta, unify, config, labels, updatedAt } =
      (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.applicationUpdateEndpoint({
        applicationID,
      }),
    }
    cfg.data = {
      name,
      enabled,
      weight,
      meta,
      unify,
      config,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationUpdateEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}`
  }

  // Read the HTML source of a custom application
  async applicationSourceRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.applicationSourceReadEndpoint({
        applicationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationSourceReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationSourceRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationSourceReadEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/source`
  }

  // Replace the HTML source of a custom application
  async applicationSourceSet(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      applicationID,
      source,
      namespace,
      modules,
      writes,
      deletes,
      origins,
      automations,
      chatbots,
      askWrites,
      askDeletes,
      askAutomations,
      links,
      askLinks,
      fullscreen,
    } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    if (!source) {
      throw Error('field source is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.applicationSourceSetEndpoint({
        applicationID,
      }),
    }
    cfg.data = {
      source,
      namespace,
      modules,
      writes,
      deletes,
      origins,
      automations,
      chatbots,
      askWrites,
      askDeletes,
      askAutomations,
      links,
      askLinks,
      fullscreen,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationSourceSetCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationSourceSet(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationSourceSetEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/source`
  }

  // Answer one call of a custom app&#x27;s page as the signed-in viewer, held to what the page declares
  async applicationBridge(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { op, args, meta, where } = (a as KV) || {}
    if (!op) {
      throw Error('field op is empty')
    }
    if (!meta) {
      throw Error('field meta is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationBridgeEndpoint(),
    }
    cfg.data = {
      op,
      args,
      meta,
      where,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationBridgeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationBridge(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationBridgeEndpoint(): string {
    return '/application/bridge'
  }

  // Read who may open a custom application by its public link, and as whom
  async applicationPublicRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.applicationPublicReadEndpoint({
        applicationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationPublicReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationPublicRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationPublicReadEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/public`
  }

  // What the user a public custom application runs as may do with each module it declares
  async applicationPublicCheck(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, runAs } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.applicationPublicCheckEndpoint({
        applicationID,
      }),
    }
    cfg.params = {
      runAs,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationPublicCheckCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationPublicCheck(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationPublicCheckEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/public/check`
  }

  // Open a custom application to anyone with its link, or close it again
  async applicationPublicSet(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, enabled, runAs, callsPerMinute, writesPerMinute, regenerate } =
      (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.applicationPublicSetEndpoint({
        applicationID,
      }),
    }
    cfg.data = {
      enabled,
      runAs,
      callsPerMinute,
      writesPerMinute,
      regenerate,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationPublicSetCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationPublicSet(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationPublicSetEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/public`
  }

  // Link a custom application to a draft project version
  async applicationLink(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, projectID } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationLinkEndpoint({
        applicationID,
      }),
    }
    cfg.data = {
      projectID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationLinkCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationLink(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationLinkEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/project`
  }

  // Unlink a custom application from its draft project version
  async applicationUnlink(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.applicationUnlinkEndpoint({
        applicationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationUnlinkCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationUnlink(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationUnlinkEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/project`
  }

  // Upload application assets
  async applicationUpload(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationUploadEndpoint(),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationUploadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationUpload(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationUploadEndpoint(): string {
    return '/application/upload'
  }

  // Flag application
  async applicationFlagCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, flag, ownedBy } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    if (!flag) {
      throw Error('field flag is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationFlagCreateEndpoint({
        applicationID,
        flag,
        ownedBy,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationFlagCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationFlagCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationFlagCreateEndpoint(a: KV): string {
    const { applicationID, flag, ownedBy } = a || {}
    return `/application/${applicationID}/flag/${ownedBy}/${flag}`
  }

  // Unflag application
  async applicationFlagDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, flag, ownedBy } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    if (!flag) {
      throw Error('field flag is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.applicationFlagDeleteEndpoint({
        applicationID,
        flag,
        ownedBy,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationFlagDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationFlagDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationFlagDeleteEndpoint(a: KV): string {
    const { applicationID, flag, ownedBy } = a || {}
    return `/application/${applicationID}/flag/${ownedBy}/${flag}`
  }

  // Read application details
  async applicationRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, incFlags } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.applicationReadEndpoint({
        applicationID,
      }),
    }
    cfg.params = {
      incFlags,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationReadEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}`
  }

  // Remove application
  async applicationDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.applicationDeleteEndpoint({
        applicationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationDeleteEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}`
  }

  // Undelete application
  async applicationUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationUndeleteEndpoint({
        applicationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationUndeleteEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/undelete`
  }

  // Fire system:application trigger
  async applicationTriggerScript(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationID, script, args } = (a as KV) || {}
    if (!applicationID) {
      throw Error('field applicationID is empty')
    }
    if (!script) {
      throw Error('field script is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationTriggerScriptEndpoint({
        applicationID,
      }),
    }
    cfg.data = {
      script,
      args,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationTriggerScriptCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationTriggerScript(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationTriggerScriptEndpoint(a: KV): string {
    const { applicationID } = a || {}
    return `/application/${applicationID}/trigger`
  }

  // Reorder applications
  async applicationReorder(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { applicationIDs } = (a as KV) || {}
    if (!applicationIDs) {
      throw Error('field applicationIDs is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.applicationReorderEndpoint(),
    }
    cfg.data = {
      applicationIDs,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  applicationReorderCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.applicationReorder(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  applicationReorderEndpoint(): string {
    return '/application/reorder'
  }

  // List labels
  async labelList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, name, value, limit } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.labelListEndpoint(),
    }
    cfg.params = {
      kind,
      name,
      value,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  labelListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.labelList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  labelListEndpoint(): string {
    return '/label/'
  }

  // Delete label
  async labelDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { name, kind } = (a as KV) || {}
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.labelDeleteEndpoint({
        name,
      }),
    }
    cfg.params = {
      kind,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  labelDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.labelDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  labelDeleteEndpoint(a: KV): string {
    const { name } = a || {}
    return `/label/${name}`
  }

  // Retrieve defined permissions
  async permissionsList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsListEndpoint(): string {
    return '/permissions/'
  }

  // Effective rules for current user
  async permissionsEffective(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { resource } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsEffectiveEndpoint(),
    }
    cfg.params = {
      resource,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsEffectiveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsEffective(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsEffectiveEndpoint(): string {
    return '/permissions/effective'
  }

  // Evaluate rules for given user/role combo
  async permissionsTrace(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { resource, userID, roleID, explain } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsTraceEndpoint(),
    }
    cfg.params = {
      resource,
      userID,
      roleID,
      explain,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsTraceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsTrace(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsTraceEndpoint(): string {
    return '/permissions/trace'
  }

  // Retrieve role permissions
  async permissionsRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, resource } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsReadEndpoint({
        roleID,
      }),
    }
    cfg.params = {
      resource,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsReadEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/permissions/${roleID}/rules`
  }

  // Remove all defined role permissions
  async permissionsDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.permissionsDeleteEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsDeleteEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/permissions/${roleID}/rules`
  }

  // Update permission settings
  async permissionsUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, rules } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!rules) {
      throw Error('field rules is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.permissionsUpdateEndpoint({
        roleID,
      }),
    }
    cfg.data = {
      rules,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsUpdateEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/permissions/${roleID}/rules`
  }

  // List/read reminders
  async reminderList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      reminderID,
      resource,
      assignedTo,
      scheduledFrom,
      scheduledUntil,
      scheduledOnly,
      excludeDismissed,
      includeDeleted,
      limit,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.reminderListEndpoint(),
    }
    cfg.params = {
      reminderID,
      resource,
      assignedTo,
      scheduledFrom,
      scheduledUntil,
      scheduledOnly,
      excludeDismissed,
      includeDeleted,
      limit,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderListEndpoint(): string {
    return '/reminder/'
  }

  // Add new reminder
  async reminderCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { resource, assignedTo, payload, remindAt } = (a as KV) || {}
    if (!resource) {
      throw Error('field resource is empty')
    }
    if (!assignedTo) {
      throw Error('field assignedTo is empty')
    }
    if (!payload) {
      throw Error('field payload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.reminderCreateEndpoint(),
    }
    cfg.data = {
      resource,
      assignedTo,
      payload,
      remindAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderCreateEndpoint(): string {
    return '/reminder/'
  }

  // Update reminder
  async reminderUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { reminderID, resource, assignedTo, payload, remindAt } = (a as KV) || {}
    if (!reminderID) {
      throw Error('field reminderID is empty')
    }
    if (!resource) {
      throw Error('field resource is empty')
    }
    if (!assignedTo) {
      throw Error('field assignedTo is empty')
    }
    if (!payload) {
      throw Error('field payload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.reminderUpdateEndpoint({
        reminderID,
      }),
    }
    cfg.data = {
      resource,
      assignedTo,
      payload,
      remindAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderUpdateEndpoint(a: KV): string {
    const { reminderID } = a || {}
    return `/reminder/${reminderID}`
  }

  // Read reminder by ID
  async reminderRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { reminderID } = (a as KV) || {}
    if (!reminderID) {
      throw Error('field reminderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.reminderReadEndpoint({
        reminderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderReadEndpoint(a: KV): string {
    const { reminderID } = a || {}
    return `/reminder/${reminderID}`
  }

  // Delete reminder
  async reminderDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { reminderID } = (a as KV) || {}
    if (!reminderID) {
      throw Error('field reminderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.reminderDeleteEndpoint({
        reminderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderDeleteEndpoint(a: KV): string {
    const { reminderID } = a || {}
    return `/reminder/${reminderID}`
  }

  // Dismiss reminder
  async reminderDismiss(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { reminderID } = (a as KV) || {}
    if (!reminderID) {
      throw Error('field reminderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.reminderDismissEndpoint({
        reminderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderDismissCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderDismiss(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderDismissEndpoint(a: KV): string {
    const { reminderID } = a || {}
    return `/reminder/${reminderID}/dismiss`
  }

  // Undismiss reminder
  async reminderUndismiss(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { reminderID } = (a as KV) || {}
    if (!reminderID) {
      throw Error('field reminderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.reminderUndismissEndpoint({
        reminderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderUndismissCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderUndismiss(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderUndismissEndpoint(a: KV): string {
    const { reminderID } = a || {}
    return `/reminder/${reminderID}/undismiss`
  }

  // Snooze reminder
  async reminderSnooze(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { reminderID, remindAt } = (a as KV) || {}
    if (!reminderID) {
      throw Error('field reminderID is empty')
    }
    if (!remindAt) {
      throw Error('field remindAt is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.reminderSnoozeEndpoint({
        reminderID,
      }),
    }
    cfg.data = {
      remindAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  reminderSnoozeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.reminderSnooze(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  reminderSnoozeEndpoint(a: KV): string {
    const { reminderID } = a || {}
    return `/reminder/${reminderID}/snooze`
  }

  // List/read notifications
  async notificationList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { notificationID, kind, source, read, deleted, limit, pageCursor, sort } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.notificationListEndpoint(),
    }
    cfg.params = {
      notificationID,
      kind,
      source,
      read,
      deleted,
      limit,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationListEndpoint(): string {
    return '/notification/'
  }

  // Add new notification
  async notificationCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, source, config, recipient } = (a as KV) || {}
    if (!kind) {
      throw Error('field kind is empty')
    }
    if (!config) {
      throw Error('field config is empty')
    }
    if (!recipient) {
      throw Error('field recipient is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.notificationCreateEndpoint(),
    }
    cfg.data = {
      kind,
      source,
      config,
      recipient,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationCreateEndpoint(): string {
    return '/notification/'
  }

  // Update notification
  async notificationUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { notificationID, kind, source, config, recipient } = (a as KV) || {}
    if (!notificationID) {
      throw Error('field notificationID is empty')
    }
    if (!kind) {
      throw Error('field kind is empty')
    }
    if (!config) {
      throw Error('field config is empty')
    }
    if (!recipient) {
      throw Error('field recipient is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.notificationUpdateEndpoint({
        notificationID,
      }),
    }
    cfg.data = {
      kind,
      source,
      config,
      recipient,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationUpdateEndpoint(a: KV): string {
    const { notificationID } = a || {}
    return `/notification/${notificationID}`
  }

  // Read notification by ID
  async notificationRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { notificationID } = (a as KV) || {}
    if (!notificationID) {
      throw Error('field notificationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.notificationReadEndpoint({
        notificationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationReadEndpoint(a: KV): string {
    const { notificationID } = a || {}
    return `/notification/${notificationID}`
  }

  // Delete notification
  async notificationDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { notificationID } = (a as KV) || {}
    if (!notificationID) {
      throw Error('field notificationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.notificationDeleteEndpoint({
        notificationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationDeleteEndpoint(a: KV): string {
    const { notificationID } = a || {}
    return `/notification/${notificationID}`
  }

  // Mark notification as read
  async notificationMarkAsRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { notificationID } = (a as KV) || {}
    if (!notificationID) {
      throw Error('field notificationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.notificationMarkAsReadEndpoint({
        notificationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationMarkAsReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationMarkAsRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationMarkAsReadEndpoint(a: KV): string {
    const { notificationID } = a || {}
    return `/notification/${notificationID}/read`
  }

  // Mark notification as unread
  async notificationMarkAsUnread(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { notificationID } = (a as KV) || {}
    if (!notificationID) {
      throw Error('field notificationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.notificationMarkAsUnreadEndpoint({
        notificationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationMarkAsUnreadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationMarkAsUnread(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationMarkAsUnreadEndpoint(a: KV): string {
    const { notificationID } = a || {}
    return `/notification/${notificationID}/unread`
  }

  // Mark all notifications as read for current user
  async notificationMarkAllAsRead(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.notificationMarkAllAsReadEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationMarkAllAsReadCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationMarkAllAsRead(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationMarkAllAsReadEndpoint(): string {
    return '/notification/all/read'
  }

  // Mark all notifications as unread for current user
  async notificationMarkAllAsUnread(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.notificationMarkAllAsUnreadEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  notificationMarkAllAsUnreadCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.notificationMarkAllAsUnread(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  notificationMarkAllAsUnreadEndpoint(): string {
    return '/notification/all/unread'
  }

  // Upload an attachment for use in automation steps
  async automationAttachmentUpload(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.automationAttachmentUploadEndpoint(),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  automationAttachmentUploadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.automationAttachmentUpload(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  automationAttachmentUploadEndpoint(): string {
    return '/automation/attachment/'
  }

  // Attachment details
  async attachmentRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, attachmentID, sign, userID } = (a as KV) || {}
    if (!kind) {
      throw Error('field kind is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.attachmentReadEndpoint({
        kind,
        attachmentID,
      }),
    }
    cfg.params = {
      sign,
      userID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  attachmentReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.attachmentRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  attachmentReadEndpoint(a: KV): string {
    const { kind, attachmentID } = a || {}
    return `/attachment/${kind}/${attachmentID}`
  }

  // Delete attachment
  async attachmentDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, attachmentID, sign, userID } = (a as KV) || {}
    if (!kind) {
      throw Error('field kind is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.attachmentDeleteEndpoint({
        kind,
        attachmentID,
      }),
    }
    cfg.params = {
      sign,
      userID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  attachmentDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.attachmentDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  attachmentDeleteEndpoint(a: KV): string {
    const { kind, attachmentID } = a || {}
    return `/attachment/${kind}/${attachmentID}`
  }

  // Serves attached file
  async attachmentOriginal(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, attachmentID, name, sign, userID, download } = (a as KV) || {}
    if (!kind) {
      throw Error('field kind is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.attachmentOriginalEndpoint({
        kind,
        attachmentID,
        name,
      }),
    }
    cfg.params = {
      sign,
      userID,
      download,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  attachmentOriginalCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.attachmentOriginal(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  attachmentOriginalEndpoint(a: KV): string {
    const { kind, attachmentID, name } = a || {}
    return `/attachment/${kind}/${attachmentID}/original/${name}`
  }

  // Serves preview of an attached file
  async attachmentPreview(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, attachmentID, ext, sign, userID } = (a as KV) || {}
    if (!kind) {
      throw Error('field kind is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    if (!ext) {
      throw Error('field ext is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.attachmentPreviewEndpoint({
        kind,
        attachmentID,
        ext,
      }),
    }
    cfg.params = {
      sign,
      userID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  attachmentPreviewCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.attachmentPreview(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  attachmentPreviewEndpoint(a: KV): string {
    const { kind, attachmentID, ext } = a || {}
    return `/attachment/${kind}/${attachmentID}/preview.${ext}`
  }

  // List templates
  async templateList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      query,
      handle,
      type,
      ownerID,
      partial,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.templateListEndpoint(),
    }
    cfg.params = {
      query,
      handle,
      type,
      ownerID,
      partial,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateListEndpoint(): string {
    return '/template/'
  }

  // Create template
  async templateCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, language, type, partial, meta, template, ownerID, labels } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.templateCreateEndpoint(),
    }
    cfg.data = {
      handle,
      language,
      type,
      partial,
      meta,
      template,
      ownerID,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateCreateEndpoint(): string {
    return '/template/'
  }

  // Read template
  async templateRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { templateID } = (a as KV) || {}
    if (!templateID) {
      throw Error('field templateID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.templateReadEndpoint({
        templateID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateReadEndpoint(a: KV): string {
    const { templateID } = a || {}
    return `/template/${templateID}`
  }

  // Update template
  async templateUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      templateID,
      handle,
      language,
      type,
      partial,
      meta,
      template,
      ownerID,
      labels,
      updatedAt,
    } = (a as KV) || {}
    if (!templateID) {
      throw Error('field templateID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.templateUpdateEndpoint({
        templateID,
      }),
    }
    cfg.data = {
      handle,
      language,
      type,
      partial,
      meta,
      template,
      ownerID,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateUpdateEndpoint(a: KV): string {
    const { templateID } = a || {}
    return `/template/${templateID}`
  }

  // Delete template
  async templateDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { templateID } = (a as KV) || {}
    if (!templateID) {
      throw Error('field templateID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.templateDeleteEndpoint({
        templateID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateDeleteEndpoint(a: KV): string {
    const { templateID } = a || {}
    return `/template/${templateID}`
  }

  // Undelete template
  async templateUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { templateID } = (a as KV) || {}
    if (!templateID) {
      throw Error('field templateID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.templateUndeleteEndpoint({
        templateID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateUndeleteEndpoint(a: KV): string {
    const { templateID } = a || {}
    return `/template/${templateID}/undelete`
  }

  // Render drivers
  async templateRenderDrivers(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.templateRenderDriversEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateRenderDriversCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateRenderDrivers(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateRenderDriversEndpoint(): string {
    return '/template/render/drivers'
  }

  // Render template
  async templateRender(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { templateID, filename, ext, variables, options, draft } = (a as KV) || {}
    if (!templateID) {
      throw Error('field templateID is empty')
    }
    if (!filename) {
      throw Error('field filename is empty')
    }
    if (!ext) {
      throw Error('field ext is empty')
    }
    if (!variables) {
      throw Error('field variables is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.templateRenderEndpoint({
        templateID,
        filename,
        ext,
      }),
    }
    cfg.data = {
      variables,
      options,
      draft,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  templateRenderCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.templateRender(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  templateRenderEndpoint(a: KV): string {
    const { templateID, filename, ext } = a || {}
    return `/template/${templateID}/render/${filename}.${ext}`
  }

  // Named things the caller can read whose name matches, for the spotlight
  async searchList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { query, kinds, limit } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.searchListEndpoint(),
    }
    cfg.params = {
      query,
      kinds,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  searchListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.searchList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  searchListEndpoint(): string {
    return '/search/'
  }

  // System statistics for the admin dashboard
  async statsList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { from, to, bucket } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.statsListEndpoint(),
    }
    cfg.params = {
      from,
      to,
      bucket,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  statsListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.statsList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  statsListEndpoint(): string {
    return '/stats/'
  }

  // One inventory resource in depth, for the dashboard&#x27;s drill-down
  async statsDetail(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { resource, from, to, bucket } = (a as KV) || {}
    if (!resource) {
      throw Error('field resource is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.statsDetailEndpoint({
        resource,
      }),
    }
    cfg.params = {
      from,
      to,
      bucket,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  statsDetailCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.statsDetail(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  statsDetailEndpoint(a: KV): string {
    const { resource } = a || {}
    return `/stats/${resource}`
  }

  // The events behind one chart bucket, for the dashboard&#x27;s drill-down
  async statsEvents(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, from, to } = (a as KV) || {}
    if (!kind) {
      throw Error('field kind is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.statsEventsEndpoint({
        kind,
      }),
    }
    cfg.params = {
      from,
      to,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  statsEventsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.statsEvents(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  statsEventsEndpoint(a: KV): string {
    const { kind } = a || {}
    return `/stats/bucket/${kind}`
  }

  // List all available automation scripts for system resources
  async automationList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      resourceTypePrefixes,
      resourceTypes,
      eventTypes,
      excludeInvalid,
      excludeClientScripts,
      excludeServerScripts,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.automationListEndpoint(),
    }
    cfg.params = {
      resourceTypePrefixes,
      resourceTypes,
      eventTypes,
      excludeInvalid,
      excludeClientScripts,
      excludeServerScripts,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  automationListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.automationList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  automationListEndpoint(): string {
    return '/automation/'
  }

  // Serves client scripts bundle
  async automationBundle(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { bundle, type, ext } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.automationBundleEndpoint({
        bundle,
        type,
        ext,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  automationBundleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.automationBundle(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  automationBundleEndpoint(a: KV): string {
    const { bundle, type, ext } = a || {}
    return `/automation/${bundle}-${type}.${ext}`
  }

  // Triggers execution of a specific script on a system service level
  async automationTriggerScript(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { script, args } = (a as KV) || {}
    if (!script) {
      throw Error('field script is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.automationTriggerScriptEndpoint(),
    }
    cfg.data = {
      script,
      args,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  automationTriggerScriptCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.automationTriggerScript(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  automationTriggerScriptEndpoint(): string {
    return '/automation/trigger'
  }

  // Runs any server script once at system level, outside its trigger, without applying what it returns
  async automationTestScript(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { script, eventType, args } = (a as KV) || {}
    if (!script) {
      throw Error('field script is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.automationTestScriptEndpoint(),
    }
    cfg.data = {
      script,
      eventType,
      args,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  automationTestScriptCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.automationTestScript(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  automationTestScriptEndpoint(): string {
    return '/automation/test'
  }

  // Lists what Corredor scripts did, newest first
  async automationRuns(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { script, kind, status, traceID, limit, incTotal, pageCursor } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.automationRunsEndpoint(),
    }
    cfg.params = {
      script,
      kind,
      status,
      traceID,
      limit,
      incTotal,
      pageCursor,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  automationRunsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.automationRuns(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  automationRunsEndpoint(): string {
    return '/automation/runs'
  }

  // One script run, with what it logged
  async automationRun(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { runID } = (a as KV) || {}
    if (!runID) {
      throw Error('field runID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.automationRunEndpoint({
        runID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  automationRunCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.automationRun(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  automationRunEndpoint(a: KV): string {
    const { runID } = a || {}
    return `/automation/runs/${runID}`
  }

  // Logged events
  async actionlogList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      from,
      to,
      beforeActionID,
      resource,
      projectID,
      resourceProjectID,
      revisionID,
      action,
      actorID,
      origin,
      traceID,
      agentID,
      authClientID,
      severity,
      limit,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.actionlogListEndpoint(),
    }
    cfg.params = {
      from,
      to,
      beforeActionID,
      resource,
      projectID,
      resourceProjectID,
      revisionID,
      action,
      actorID,
      origin,
      traceID,
      agentID,
      authClientID,
      severity,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  actionlogListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.actionlogList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  actionlogListEndpoint(): string {
    return '/actionlog/'
  }

  // Aggregated event log report
  async actionlogReport(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      dimensions,
      metrics,
      from,
      to,
      resource,
      projectID,
      resourceProjectID,
      revisionID,
      action,
      actorID,
      origin,
      limit,
    } = (a as KV) || {}
    if (!from) {
      throw Error('field from is empty')
    }
    if (!to) {
      throw Error('field to is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.actionlogReportEndpoint(),
    }
    cfg.params = {
      dimensions,
      metrics,
      from,
      to,
      resource,
      projectID,
      resourceProjectID,
      revisionID,
      action,
      actorID,
      origin,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  actionlogReportCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.actionlogReport(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  actionlogReportEndpoint(): string {
    return '/actionlog/report'
  }

  // List the MCP sessions held with the server across the organisation, newest first
  async mcpSessionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { beforeSessionID, limit, status, userID, client, projectID, from, query, traceID } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.mcpSessionListEndpoint(),
    }
    cfg.params = {
      beforeSessionID,
      limit,
      status,
      userID,
      client,
      projectID,
      from,
      query,
      traceID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  mcpSessionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.mcpSessionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  mcpSessionListEndpoint(): string {
    return '/mcp-sessions/'
  }

  // List the people, MCP clients and projects of the organisation&#x27;s MCP sessions, for its filters
  async mcpSessionFacets(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.mcpSessionFacetsEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  mcpSessionFacetsCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.mcpSessionFacets(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  mcpSessionFacetsEndpoint(): string {
    return '/mcp-sessions/facets'
  }

  // Read one MCP session, its tool calls in every project and what it changed
  async mcpSessionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.mcpSessionReadEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  mcpSessionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.mcpSessionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  mcpSessionReadEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/mcp-sessions/${sessionID}`
  }

  // Messaging queues
  async queuesList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { query, limit, incTotal, pageCursor, sort, deleted } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.queuesListEndpoint(),
    }
    cfg.params = {
      query,
      limit,
      incTotal,
      pageCursor,
      sort,
      deleted,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  queuesListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.queuesList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  queuesListEndpoint(): string {
    return '/queues/'
  }

  // Create messaging queue
  async queuesCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { queue, consumer, meta } = (a as KV) || {}
    if (!queue) {
      throw Error('field queue is empty')
    }
    if (!consumer) {
      throw Error('field consumer is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.queuesCreateEndpoint(),
    }
    cfg.data = {
      queue,
      consumer,
      meta,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  queuesCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.queuesCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  queuesCreateEndpoint(): string {
    return '/queues'
  }

  // Messaging queue details
  async queuesRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { queueID } = (a as KV) || {}
    if (!queueID) {
      throw Error('field queueID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.queuesReadEndpoint({
        queueID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  queuesReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.queuesRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  queuesReadEndpoint(a: KV): string {
    const { queueID } = a || {}
    return `/queues/${queueID}`
  }

  // Update queue details
  async queuesUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { queueID, queue, consumer, meta, updatedAt } = (a as KV) || {}
    if (!queueID) {
      throw Error('field queueID is empty')
    }
    if (!queue) {
      throw Error('field queue is empty')
    }
    if (!consumer) {
      throw Error('field consumer is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.queuesUpdateEndpoint({
        queueID,
      }),
    }
    cfg.data = {
      queue,
      consumer,
      meta,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  queuesUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.queuesUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  queuesUpdateEndpoint(a: KV): string {
    const { queueID } = a || {}
    return `/queues/${queueID}`
  }

  // Messaging queue delete
  async queuesDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { queueID } = (a as KV) || {}
    if (!queueID) {
      throw Error('field queueID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.queuesDeleteEndpoint({
        queueID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  queuesDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.queuesDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  queuesDeleteEndpoint(a: KV): string {
    const { queueID } = a || {}
    return `/queues/${queueID}`
  }

  // Messaging queue undelete
  async queuesUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { queueID } = (a as KV) || {}
    if (!queueID) {
      throw Error('field queueID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.queuesUndeleteEndpoint({
        queueID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  queuesUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.queuesUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  queuesUndeleteEndpoint(a: KV): string {
    const { queueID } = a || {}
    return `/queues/${queueID}/undelete`
  }

  // List routes
  async apigwRouteList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID, query, deleted, disabled, labels, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwRouteListEndpoint(),
    }
    cfg.params = {
      routeID,
      query,
      deleted,
      disabled,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwRouteListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwRouteList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwRouteListEndpoint(): string {
    return '/apigw/route/'
  }

  // Create route
  async apigwRouteCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { endpoint, method, enabled, group, meta } = (a as KV) || {}
    if (!endpoint) {
      throw Error('field endpoint is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.apigwRouteCreateEndpoint(),
    }
    cfg.data = {
      endpoint,
      method,
      enabled,
      group,
      meta,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwRouteCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwRouteCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwRouteCreateEndpoint(): string {
    return '/apigw/route'
  }

  // Update route details
  async apigwRouteUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID, endpoint, method, enabled, group, meta, updatedAt } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    if (!endpoint) {
      throw Error('field endpoint is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.apigwRouteUpdateEndpoint({
        routeID,
      }),
    }
    cfg.data = {
      endpoint,
      method,
      enabled,
      group,
      meta,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwRouteUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwRouteUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwRouteUpdateEndpoint(a: KV): string {
    const { routeID } = a || {}
    return `/apigw/route/${routeID}`
  }

  // Read route details
  async apigwRouteRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwRouteReadEndpoint({
        routeID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwRouteReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwRouteRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwRouteReadEndpoint(a: KV): string {
    const { routeID } = a || {}
    return `/apigw/route/${routeID}`
  }

  // Remove route
  async apigwRouteDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.apigwRouteDeleteEndpoint({
        routeID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwRouteDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwRouteDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwRouteDeleteEndpoint(a: KV): string {
    const { routeID } = a || {}
    return `/apigw/route/${routeID}`
  }

  // Undelete route
  async apigwRouteUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.apigwRouteUndeleteEndpoint({
        routeID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwRouteUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwRouteUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwRouteUndeleteEndpoint(a: KV): string {
    const { routeID } = a || {}
    return `/apigw/route/${routeID}/undelete`
  }

  // List filters
  async apigwFilterList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID, deleted, disabled, limit, pageCursor, sort } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwFilterListEndpoint(),
    }
    cfg.params = {
      routeID,
      deleted,
      disabled,
      limit,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterListEndpoint(): string {
    return '/apigw/filter/'
  }

  // Create filter
  async apigwFilterCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID, weight, kind, ref, enabled, params } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.apigwFilterCreateEndpoint(),
    }
    cfg.data = {
      routeID,
      weight,
      kind,
      ref,
      enabled,
      params,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterCreateEndpoint(): string {
    return '/apigw/filter'
  }

  // Update filter details
  async apigwFilterUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { filterID, routeID, weight, kind, ref, enabled, params, updatedAt } = (a as KV) || {}
    if (!filterID) {
      throw Error('field filterID is empty')
    }
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.apigwFilterUpdateEndpoint({
        filterID,
      }),
    }
    cfg.data = {
      routeID,
      weight,
      kind,
      ref,
      enabled,
      params,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterUpdateEndpoint(a: KV): string {
    const { filterID } = a || {}
    return `/apigw/filter/${filterID}`
  }

  // Read filter details
  async apigwFilterRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { filterID } = (a as KV) || {}
    if (!filterID) {
      throw Error('field filterID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwFilterReadEndpoint({
        filterID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterReadEndpoint(a: KV): string {
    const { filterID } = a || {}
    return `/apigw/filter/${filterID}`
  }

  // Remove filter
  async apigwFilterDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { filterID } = (a as KV) || {}
    if (!filterID) {
      throw Error('field filterID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.apigwFilterDeleteEndpoint({
        filterID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterDeleteEndpoint(a: KV): string {
    const { filterID } = a || {}
    return `/apigw/filter/${filterID}`
  }

  // Undelete filter
  async apigwFilterUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { filterID } = (a as KV) || {}
    if (!filterID) {
      throw Error('field filterID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.apigwFilterUndeleteEndpoint({
        filterID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterUndeleteEndpoint(a: KV): string {
    const { filterID } = a || {}
    return `/apigw/filter/${filterID}/undelete`
  }

  // Filter definitions
  async apigwFilterDefFilter(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwFilterDefFilterEndpoint(),
    }
    cfg.params = {
      kind,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterDefFilterCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterDefFilter(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterDefFilterEndpoint(): string {
    return '/apigw/filter/def'
  }

  // Proxy auth definitions
  async apigwFilterDefProxyAuth(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwFilterDefProxyAuthEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwFilterDefProxyAuthCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwFilterDefProxyAuth(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwFilterDefProxyAuthEndpoint(): string {
    return '/apigw/filter/proxy_auth/def'
  }

  // List aggregated list of routes
  async apigwProfilerAggregation(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { path, before, sort, limit } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwProfilerAggregationEndpoint(),
    }
    cfg.params = {
      path,
      before,
      sort,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwProfilerAggregationCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwProfilerAggregation(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwProfilerAggregationEndpoint(): string {
    return '/apigw/profiler/'
  }

  // List hits per route
  async apigwProfilerRoute(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID, path, before, sort, limit } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwProfilerRouteEndpoint({
        routeID,
      }),
    }
    cfg.params = {
      path,
      before,
      sort,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwProfilerRouteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwProfilerRoute(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwProfilerRouteEndpoint(a: KV): string {
    const { routeID } = a || {}
    return `/apigw/profiler/route/${routeID}`
  }

  // Hit details
  async apigwProfilerHit(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { hitID } = (a as KV) || {}
    if (!hitID) {
      throw Error('field hitID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.apigwProfilerHitEndpoint({
        hitID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwProfilerHitCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwProfilerHit(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwProfilerHitEndpoint(a: KV): string {
    const { hitID } = a || {}
    return `/apigw/profiler/hit/${hitID}`
  }

  // Purge all profiler hits
  async apigwProfilerPurgeAll(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.apigwProfilerPurgeAllEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwProfilerPurgeAllCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwProfilerPurgeAll(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwProfilerPurgeAllEndpoint(): string {
    return '/apigw/profiler/purge'
  }

  // Purge route profiler hits
  async apigwProfilerPurge(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { routeID } = (a as KV) || {}
    if (!routeID) {
      throw Error('field routeID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.apigwProfilerPurgeEndpoint({
        routeID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwProfilerPurgeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwProfilerPurge(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwProfilerPurgeEndpoint(a: KV): string {
    const { routeID } = a || {}
    return `/apigw/profiler/purge/${routeID}`
  }

  // Purge profiler hits on one request path
  async apigwProfilerPurgePath(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { path } = (a as KV) || {}
    if (!path) {
      throw Error('field path is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.apigwProfilerPurgePathEndpoint(),
    }
    cfg.data = {
      path,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  apigwProfilerPurgePathCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.apigwProfilerPurgePath(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  apigwProfilerPurgePathEndpoint(): string {
    return '/apigw/profiler/purge-path'
  }

  // List resources translations
  async localeListResource(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { lang, resource, resourceType, ownerID, deleted, limit, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.localeListResourceEndpoint(),
    }
    cfg.params = {
      lang,
      resource,
      resourceType,
      ownerID,
      deleted,
      limit,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeListResourceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeListResource(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeListResourceEndpoint(): string {
    return '/locale/resource'
  }

  // Create resource translation
  async localeCreateResource(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { lang, resource, key, place, message, ownerID } = (a as KV) || {}
    if (!lang) {
      throw Error('field lang is empty')
    }
    if (!resource) {
      throw Error('field resource is empty')
    }
    if (!key) {
      throw Error('field key is empty')
    }
    if (!message) {
      throw Error('field message is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.localeCreateResourceEndpoint(),
    }
    cfg.data = {
      lang,
      resource,
      key,
      place,
      message,
      ownerID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeCreateResourceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeCreateResource(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeCreateResourceEndpoint(): string {
    return '/locale/resource'
  }

  // Update resource translation
  async localeUpdateResource(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { translationID, lang, resource, key, place, message, ownerID, updatedAt } =
      (a as KV) || {}
    if (!translationID) {
      throw Error('field translationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.localeUpdateResourceEndpoint({
        translationID,
      }),
    }
    cfg.data = {
      lang,
      resource,
      key,
      place,
      message,
      ownerID,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeUpdateResourceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeUpdateResource(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeUpdateResourceEndpoint(a: KV): string {
    const { translationID } = a || {}
    return `/locale/resource/${translationID}`
  }

  // Read resource translation details
  async localeReadResource(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { translationID } = (a as KV) || {}
    if (!translationID) {
      throw Error('field translationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.localeReadResourceEndpoint({
        translationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeReadResourceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeReadResource(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeReadResourceEndpoint(a: KV): string {
    const { translationID } = a || {}
    return `/locale/resource/${translationID}`
  }

  // Remove resource translation
  async localeDeleteResource(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { translationID } = (a as KV) || {}
    if (!translationID) {
      throw Error('field translationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.localeDeleteResourceEndpoint({
        translationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeDeleteResourceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeDeleteResource(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeDeleteResourceEndpoint(a: KV): string {
    const { translationID } = a || {}
    return `/locale/resource/${translationID}`
  }

  // Undelete resource translation
  async localeUndeleteResource(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { translationID } = (a as KV) || {}
    if (!translationID) {
      throw Error('field translationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.localeUndeleteResourceEndpoint({
        translationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeUndeleteResourceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeUndeleteResource(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeUndeleteResourceEndpoint(a: KV): string {
    const { translationID } = a || {}
    return `/locale/resource/${translationID}/undelete`
  }

  // List all available languages
  async localeList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.localeListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeListEndpoint(): string {
    return '/locale/'
  }

  // List all available translation in a language for a specific webapp
  async localeGet(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { lang, application } = (a as KV) || {}
    if (!lang) {
      throw Error('field lang is empty')
    }
    if (!application) {
      throw Error('field application is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.localeGetEndpoint({
        lang,
        application,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  localeGetCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.localeGet(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  localeGetEndpoint(a: KV): string {
    const { lang, application } = a || {}
    return `/locale/${lang}/${application}`
  }

  // List connections
  async connectionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      handle,
      status,
      query,
      tags,
      source,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.connectionListEndpoint(),
    }
    cfg.params = {
      handle,
      status,
      query,
      tags,
      source,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionListEndpoint(): string {
    return '/connections/'
  }

  // Create connection
  async connectionCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, meta, service, resources, standardOperations, operations, labels } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.connectionCreateEndpoint(),
    }
    cfg.data = {
      handle,
      meta,
      service,
      resources,
      standardOperations,
      operations,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionCreateEndpoint(): string {
    return '/connections/'
  }

  // Update connection
  async connectionUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      connectionID,
      handle,
      meta,
      service,
      resources,
      standardOperations,
      operations,
      labels,
      updatedAt,
    } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.connectionUpdateEndpoint({
        connectionID,
      }),
    }
    cfg.data = {
      handle,
      meta,
      service,
      resources,
      standardOperations,
      operations,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionUpdateEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/connections/${connectionID}`
  }

  // Read connection
  async connectionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.connectionReadEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionReadEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/connections/${connectionID}`
  }

  // Delete connection
  async connectionDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.connectionDeleteEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionDeleteEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/connections/${connectionID}`
  }

  // Undelete connection
  async connectionUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.connectionUndeleteEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionUndeleteEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/connections/${connectionID}/undelete`
  }

  // Enable connection (lock draft local connection to active)
  async connectionEnable(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.connectionEnableEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionEnableCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionEnable(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionEnableEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/connections/${connectionID}/enable`
  }

  // Generate connection via builder agent
  async connectionGenerate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { prompt, context } = (a as KV) || {}
    if (!prompt) {
      throw Error('field prompt is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.connectionGenerateEndpoint(),
    }
    cfg.data = {
      prompt,
      context,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionGenerateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionGenerate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionGenerateEndpoint(): string {
    return '/connections/generate'
  }

  // Import a connection from the catalog into the local store
  async connectionImport(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { catalogID } = (a as KV) || {}
    if (!catalogID) {
      throw Error('field catalogID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.connectionImportEndpoint(),
    }
    cfg.data = {
      catalogID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionImportCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionImport(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionImportEndpoint(): string {
    return '/connections/import'
  }

  // Re-import a catalog connection&#x27;s definition and refresh its functions
  async connectionResync(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.connectionResyncEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionResyncCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionResync(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionResyncEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/connections/${connectionID}/resync`
  }

  // List OAuth provider blueprints from the catalog
  async connectionListOAuthApps(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.connectionListOAuthAppsEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionListOAuthAppsCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionListOAuthApps(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionListOAuthAppsEndpoint(): string {
    return '/connections/oauth-apps'
  }

  // Configure a connection (create configured connection)
  async connectionConfigure(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, name, catalogID, config, labels, projectID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.connectionConfigureEndpoint({
        connectionID,
      }),
    }
    cfg.data = {
      name,
      catalogID,
      config,
      labels,
      projectID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionConfigureCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionConfigure(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionConfigureEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/connections/${connectionID}/configure`
  }

  // Update connection configuration
  async connectionUpdateConfiguration(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, configuredConnectionID, name, config, labels, projectID } =
      (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!configuredConnectionID) {
      throw Error('field configuredConnectionID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.connectionUpdateConfigurationEndpoint({
        connectionID,
        configuredConnectionID,
      }),
    }
    cfg.data = {
      name,
      config,
      labels,
      projectID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  connectionUpdateConfigurationCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.connectionUpdateConfiguration(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  connectionUpdateConfigurationEndpoint(a: KV): string {
    const { connectionID, configuredConnectionID } = a || {}
    return `/connections/${connectionID}/configure/${configuredConnectionID}`
  }

  // List configured connections
  async configuredConnectionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      connectionID,
      projectID,
      status,
      query,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.configuredConnectionListEndpoint(),
    }
    cfg.params = {
      connectionID,
      projectID,
      status,
      query,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionListEndpoint(): string {
    return '/configured-connections/'
  }

  // Read configured connection
  async configuredConnectionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.configuredConnectionReadEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionReadEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}`
  }

  // Delete configured connection
  async configuredConnectionDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.configuredConnectionDeleteEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionDeleteEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}`
  }

  // Enable configured connection (validate, provision, lock to active)
  async configuredConnectionEnable(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.configuredConnectionEnableEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionEnableCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionEnable(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionEnableEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}/enable`
  }

  // Check configured connection health (connectivity, auth, probe)
  async configuredConnectionCheck(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.configuredConnectionCheckEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionCheckCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionCheck(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionCheckEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}/check`
  }

  // Refresh discovered resources (e.g. Google spreadsheets and tabs)
  async configuredConnectionRefreshDiscovery(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.configuredConnectionRefreshDiscoveryEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionRefreshDiscoveryCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionRefreshDiscovery(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionRefreshDiscoveryEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}/refresh-discovery`
  }

  // Get the column headers of a Google Sheet tab
  async configuredConnectionSheetColumns(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, spreadsheetId, tab } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!spreadsheetId) {
      throw Error('field spreadsheetId is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.configuredConnectionSheetColumnsEndpoint({
        connectionID,
      }),
    }
    cfg.params = {
      spreadsheetId,
      tab,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionSheetColumnsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionSheetColumns(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionSheetColumnsEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}/sheet-columns`
  }

  // Get the worksheets of a Google spreadsheet
  async configuredConnectionSheetTabs(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, spreadsheetId } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!spreadsheetId) {
      throw Error('field spreadsheetId is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.configuredConnectionSheetTabsEndpoint({
        connectionID,
      }),
    }
    cfg.params = {
      spreadsheetId,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionSheetTabsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionSheetTabs(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionSheetTabsEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}/sheet-tabs`
  }

  // Get the upcoming events of a Google calendar
  async configuredConnectionCalendarEvents(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, calendarId } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!calendarId) {
      throw Error('field calendarId is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.configuredConnectionCalendarEventsEndpoint({
        connectionID,
      }),
    }
    cfg.params = {
      calendarId,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  configuredConnectionCalendarEventsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.configuredConnectionCalendarEvents(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  configuredConnectionCalendarEventsEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/configured-connections/${connectionID}/calendar-events`
  }

  // List available MCP tools
  async mcpListTools(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.mcpListToolsEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  mcpListToolsCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.mcpListTools(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  mcpListToolsEndpoint(): string {
    return '/mcp/tools'
  }

  // Check SMTP server configuration settings
  async smtpConfigurationCheckerCheck(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { host, port, recipients, username, password, tlsInsecure, tlsServerName } =
      (a as KV) || {}
    if (!host) {
      throw Error('field host is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.smtpConfigurationCheckerCheckEndpoint(),
    }
    cfg.data = {
      host,
      port,
      recipients,
      username,
      password,
      tlsInsecure,
      tlsServerName,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  smtpConfigurationCheckerCheckCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.smtpConfigurationCheckerCheck(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  smtpConfigurationCheckerCheckEndpoint(): string {
    return '/smtp/configuration-checker/'
  }

  // List agents
  async agentList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { query, projectID, handle, status, deleted, labels, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.agentListEndpoint(),
    }
    cfg.params = {
      query,
      projectID,
      handle,
      status,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentListEndpoint(): string {
    return '/agents/'
  }

  // Create agent
  async agentCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, projectID, status, meta, behavior, execution, access, labels } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.agentCreateEndpoint(),
    }
    cfg.data = {
      handle,
      projectID,
      status,
      meta,
      behavior,
      execution,
      access,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentCreateEndpoint(): string {
    return '/agents'
  }

  // Read agent details
  async agentRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.agentReadEndpoint({
        agentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentReadEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}`
  }

  // List the chatbots, workflows, TAQs and pages that use the agent
  async agentUsage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.agentUsageEndpoint({
        agentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentUsageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentUsage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentUsageEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}/usage`
  }

  // Tokens the agent&#x27;s model calls used over a range, in total, per bucket, by model and by conversation
  async agentTokenUsage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID, from, to, bucket } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.agentTokenUsageEndpoint({
        agentID,
      }),
    }
    cfg.params = {
      from,
      to,
      bucket,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentTokenUsageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentTokenUsage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentTokenUsageEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}/token-usage`
  }

  // List what checks the agent&#x27;s turns, the platform&#x27;s input screening and its project&#x27;s runtime enforcements
  async agentSafety(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.agentSafetyEndpoint({
        agentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentSafetyCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentSafety(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentSafetyEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}/safety`
  }

  // Update agent details
  async agentUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID, handle, status, meta, behavior, execution, access, labels, updatedAt } =
      (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.agentUpdateEndpoint({
        agentID,
      }),
    }
    cfg.data = {
      handle,
      status,
      meta,
      behavior,
      execution,
      access,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentUpdateEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}`
  }

  // Delete agent
  async agentDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.agentDeleteEndpoint({
        agentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentDeleteEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}`
  }

  // Undelete agent
  async agentUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.agentUndeleteEndpoint({
        agentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentUndeleteEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}/undelete`
  }

  // Execute agent
  async agentExec(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID, input, conversationID, context, approvedTools, files } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.agentExecEndpoint({
        agentID,
      }),
    }
    cfg.data = {
      input,
      conversationID,
      context,
      approvedTools,
      files,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentExecCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentExec(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentExecEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}/exec`
  }

  // Upload a file to send to the agent with the caller&#x27;s next message
  async agentFileUpload(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID, upload } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.agentFileUploadEndpoint({
        agentID,
      }),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentFileUploadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentFileUpload(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentFileUploadEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}/files`
  }

  // Take back a file the caller uploaded to the agent and has not sent
  async agentFileDiscard(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID, attachmentID } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.agentFileDiscardEndpoint({
        agentID,
        attachmentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentFileDiscardCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentFileDiscard(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentFileDiscardEndpoint(a: KV): string {
    const { agentID, attachmentID } = a || {}
    return `/agents/${agentID}/files/${attachmentID}`
  }

  // Execute agent, streaming the run as server-sent events
  async agentExecStream(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID, input, conversationID, context, approvedTools, files } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.agentExecStreamEndpoint({
        agentID,
      }),
    }
    cfg.data = {
      input,
      conversationID,
      context,
      approvedTools,
      files,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  agentExecStreamCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.agentExecStream(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  agentExecStreamEndpoint(a: KV): string {
    const { agentID } = a || {}
    return `/agents/${agentID}/exec-stream`
  }

  // Tokens used through each LLM provider the caller can update, over a range
  async llmProviderTokenUsageTotals(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { from, to } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.llmProviderTokenUsageTotalsEndpoint(),
    }
    cfg.params = {
      from,
      to,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderTokenUsageTotalsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderTokenUsageTotals(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderTokenUsageTotalsEndpoint(): string {
    return '/llm-providers/token-usage'
  }

  // Tokens the model calls through the provider used over a range, in total, per bucket, by model and by agent
  async llmProviderTokenUsage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { llmProviderID, from, to, bucket } = (a as KV) || {}
    if (!llmProviderID) {
      throw Error('field llmProviderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.llmProviderTokenUsageEndpoint({
        llmProviderID,
      }),
    }
    cfg.params = {
      from,
      to,
      bucket,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderTokenUsageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderTokenUsage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderTokenUsageEndpoint(a: KV): string {
    const { llmProviderID } = a || {}
    return `/llm-providers/${llmProviderID}/token-usage`
  }

  // List LLM providers
  async llmProviderList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { provider, status, query, limit, incTotal, pageCursor, sort } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.llmProviderListEndpoint(),
    }
    cfg.params = {
      provider,
      status,
      query,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderListEndpoint(): string {
    return '/llm-providers/'
  }

  // Create LLM provider
  async llmProviderCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, provider, status, apiKey, meta, config } = (a as KV) || {}
    if (!provider) {
      throw Error('field provider is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.llmProviderCreateEndpoint(),
    }
    cfg.data = {
      handle,
      provider,
      status,
      apiKey,
      meta,
      config,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderCreateEndpoint(): string {
    return '/llm-providers/'
  }

  // Read LLM provider
  async llmProviderRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { llmProviderID } = (a as KV) || {}
    if (!llmProviderID) {
      throw Error('field llmProviderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.llmProviderReadEndpoint({
        llmProviderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderReadEndpoint(a: KV): string {
    const { llmProviderID } = a || {}
    return `/llm-providers/${llmProviderID}`
  }

  // Update LLM provider
  async llmProviderUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { llmProviderID, handle, provider, status, apiKey, meta, config } = (a as KV) || {}
    if (!llmProviderID) {
      throw Error('field llmProviderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.llmProviderUpdateEndpoint({
        llmProviderID,
      }),
    }
    cfg.data = {
      handle,
      provider,
      status,
      apiKey,
      meta,
      config,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderUpdateEndpoint(a: KV): string {
    const { llmProviderID } = a || {}
    return `/llm-providers/${llmProviderID}`
  }

  // Delete LLM provider
  async llmProviderDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { llmProviderID } = (a as KV) || {}
    if (!llmProviderID) {
      throw Error('field llmProviderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.llmProviderDeleteEndpoint({
        llmProviderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderDeleteEndpoint(a: KV): string {
    const { llmProviderID } = a || {}
    return `/llm-providers/${llmProviderID}`
  }

  // List available models for an LLM provider
  async llmProviderModels(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { llmProviderID } = (a as KV) || {}
    if (!llmProviderID) {
      throw Error('field llmProviderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.llmProviderModelsEndpoint({
        llmProviderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderModelsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderModels(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderModelsEndpoint(a: KV): string {
    const { llmProviderID } = a || {}
    return `/llm-providers/${llmProviderID}/models`
  }

  // Validate LLM provider connection
  async llmProviderValidate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { llmProviderID } = (a as KV) || {}
    if (!llmProviderID) {
      throw Error('field llmProviderID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.llmProviderValidateEndpoint({
        llmProviderID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  llmProviderValidateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.llmProviderValidate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  llmProviderValidateEndpoint(a: KV): string {
    const { llmProviderID } = a || {}
    return `/llm-providers/${llmProviderID}/validate`
  }

  // List knowledge bases
  async knowledgeBaseList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { query, projectID, handle, deleted, labels, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.knowledgeBaseListEndpoint(),
    }
    cfg.params = {
      query,
      projectID,
      handle,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseListEndpoint(): string {
    return '/knowledge-bases/'
  }

  // Create knowledge base
  async knowledgeBaseCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, projectID, title, description, context, autoRetrieve, labels } = (a as KV) || {}
    if (!title) {
      throw Error('field title is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.knowledgeBaseCreateEndpoint(),
    }
    cfg.data = {
      handle,
      projectID,
      title,
      description,
      context,
      autoRetrieve,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseCreateEndpoint(): string {
    return '/knowledge-bases'
  }

  // Read knowledge base
  async knowledgeBaseRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.knowledgeBaseReadEndpoint({
        knowledgeBaseID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseReadEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}`
  }

  // Update knowledge base
  async knowledgeBaseUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      knowledgeBaseID,
      handle,
      title,
      description,
      context,
      autoRetrieve,
      labels,
      updatedAt,
    } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.knowledgeBaseUpdateEndpoint({
        knowledgeBaseID,
      }),
    }
    cfg.data = {
      handle,
      title,
      description,
      context,
      autoRetrieve,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseUpdateEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}`
  }

  // Delete knowledge base
  async knowledgeBaseDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.knowledgeBaseDeleteEndpoint({
        knowledgeBaseID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseDeleteEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}`
  }

  // Undelete knowledge base
  async knowledgeBaseUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.knowledgeBaseUndeleteEndpoint({
        knowledgeBaseID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseUndeleteEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}/undelete`
  }

  // List the files and web pages a knowledge base searches
  async knowledgeBaseSources(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.knowledgeBaseSourcesEndpoint({
        knowledgeBaseID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseSourcesCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseSources(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseSourcesEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}/sources`
  }

  // Add a file to a knowledge base
  async knowledgeBaseSourceUpload(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID, upload, title, agentID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.knowledgeBaseSourceUploadEndpoint({
        knowledgeBaseID,
      }),
    }
    cfg.data = {
      upload,
      title,
      agentID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseSourceUploadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseSourceUpload(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseSourceUploadEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}/sources/file`
  }

  // Add a web page to a knowledge base
  async knowledgeBaseSourceAddUrl(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID, url, title, agentID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    if (!url) {
      throw Error('field url is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.knowledgeBaseSourceAddUrlEndpoint({
        knowledgeBaseID,
      }),
    }
    cfg.data = {
      url,
      title,
      agentID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseSourceAddUrlCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseSourceAddUrl(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseSourceAddUrlEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}/sources/url`
  }

  // Read a knowledge source again
  async knowledgeBaseSourceRefresh(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID, knowledgeSourceID, agentID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    if (!knowledgeSourceID) {
      throw Error('field knowledgeSourceID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.knowledgeBaseSourceRefreshEndpoint({
        knowledgeBaseID,
        knowledgeSourceID,
      }),
    }
    cfg.data = {
      agentID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseSourceRefreshCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseSourceRefresh(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseSourceRefreshEndpoint(a: KV): string {
    const { knowledgeBaseID, knowledgeSourceID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}/sources/${knowledgeSourceID}/refresh`
  }

  // Remove a file or web page from a knowledge base
  async knowledgeBaseSourceDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID, knowledgeSourceID } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    if (!knowledgeSourceID) {
      throw Error('field knowledgeSourceID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.knowledgeBaseSourceDeleteEndpoint({
        knowledgeBaseID,
        knowledgeSourceID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseSourceDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseSourceDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseSourceDeleteEndpoint(a: KV): string {
    const { knowledgeBaseID, knowledgeSourceID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}/sources/${knowledgeSourceID}`
  }

  // Search a knowledge base the way its agents do
  async knowledgeBaseSearch(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { knowledgeBaseID, query, limit } = (a as KV) || {}
    if (!knowledgeBaseID) {
      throw Error('field knowledgeBaseID is empty')
    }
    if (!query) {
      throw Error('field query is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.knowledgeBaseSearchEndpoint({
        knowledgeBaseID,
      }),
    }
    cfg.params = {
      query,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  knowledgeBaseSearchCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.knowledgeBaseSearch(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  knowledgeBaseSearchEndpoint(a: KV): string {
    const { knowledgeBaseID } = a || {}
    return `/knowledge-bases/${knowledgeBaseID}/search`
  }

  // List labels in the catalogue
  async labelDefinitionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      query,
      labelDefinitionID,
      projectID,
      includeGlobal,
      globalOnly,
      key,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.labelDefinitionListEndpoint(),
    }
    cfg.params = {
      query,
      labelDefinitionID,
      projectID,
      includeGlobal,
      globalOnly,
      key,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  labelDefinitionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.labelDefinitionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  labelDefinitionListEndpoint(): string {
    return '/label-definitions/'
  }

  // Create label
  async labelDefinitionCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, name, key, color, icon, description } = (a as KV) || {}
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.labelDefinitionCreateEndpoint(),
    }
    cfg.data = {
      projectID,
      name,
      key,
      color,
      icon,
      description,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  labelDefinitionCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.labelDefinitionCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  labelDefinitionCreateEndpoint(): string {
    return '/label-definitions/'
  }

  // Read label
  async labelDefinitionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { labelDefinitionID } = (a as KV) || {}
    if (!labelDefinitionID) {
      throw Error('field labelDefinitionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.labelDefinitionReadEndpoint({
        labelDefinitionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  labelDefinitionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.labelDefinitionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  labelDefinitionReadEndpoint(a: KV): string {
    const { labelDefinitionID } = a || {}
    return `/label-definitions/${labelDefinitionID}`
  }

  // Update label
  async labelDefinitionUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { labelDefinitionID, name, color, icon, description, updatedAt } = (a as KV) || {}
    if (!labelDefinitionID) {
      throw Error('field labelDefinitionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.labelDefinitionUpdateEndpoint({
        labelDefinitionID,
      }),
    }
    cfg.data = {
      name,
      color,
      icon,
      description,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  labelDefinitionUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.labelDefinitionUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  labelDefinitionUpdateEndpoint(a: KV): string {
    const { labelDefinitionID } = a || {}
    return `/label-definitions/${labelDefinitionID}`
  }

  // Delete label
  async labelDefinitionDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { labelDefinitionID } = (a as KV) || {}
    if (!labelDefinitionID) {
      throw Error('field labelDefinitionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.labelDefinitionDeleteEndpoint({
        labelDefinitionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  labelDefinitionDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.labelDefinitionDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  labelDefinitionDeleteEndpoint(a: KV): string {
    const { labelDefinitionID } = a || {}
    return `/label-definitions/${labelDefinitionID}`
  }

  // List AI conversations
  async aiConversationList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      agentID,
      mine,
      startedBy,
      createdFrom,
      query,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.aiConversationListEndpoint(),
    }
    cfg.params = {
      agentID,
      mine,
      startedBy,
      createdFrom,
      query,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationListEndpoint(): string {
    return '/ai-conversations/'
  }

  // List who started an agent&#x27;s conversations, for its History filter
  async aiConversationStarters(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { agentID } = (a as KV) || {}
    if (!agentID) {
      throw Error('field agentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.aiConversationStartersEndpoint(),
    }
    cfg.params = {
      agentID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationStartersCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationStarters(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationStartersEndpoint(): string {
    return '/ai-conversations/starters'
  }

  // Name the @Human links an assistant&#x27;s reply holds, as the caller may see them
  async aiConversationLinks(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { links } = (a as KV) || {}
    if (!links) {
      throw Error('field links is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.aiConversationLinksEndpoint(),
    }
    cfg.data = {
      links,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationLinksCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationLinks(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationLinksEndpoint(): string {
    return '/ai-conversations/links'
  }

  // Read AI conversation details
  async aiConversationRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { aiConversationID } = (a as KV) || {}
    if (!aiConversationID) {
      throw Error('field aiConversationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.aiConversationReadEndpoint({
        aiConversationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationReadEndpoint(a: KV): string {
    const { aiConversationID } = a || {}
    return `/ai-conversations/${aiConversationID}`
  }

  // Delete AI conversation
  async aiConversationDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { aiConversationID } = (a as KV) || {}
    if (!aiConversationID) {
      throw Error('field aiConversationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.aiConversationDeleteEndpoint({
        aiConversationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationDeleteEndpoint(a: KV): string {
    const { aiConversationID } = a || {}
    return `/ai-conversations/${aiConversationID}`
  }

  // Serve a file sent in the conversation, to the person who started it
  async aiConversationFileOriginal(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { aiConversationID, attachmentID } = (a as KV) || {}
    if (!aiConversationID) {
      throw Error('field aiConversationID is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.aiConversationFileOriginalEndpoint({
        aiConversationID,
        attachmentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationFileOriginalCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationFileOriginal(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationFileOriginalEndpoint(a: KV): string {
    const { aiConversationID, attachmentID } = a || {}
    return `/ai-conversations/${aiConversationID}/files/${attachmentID}`
  }

  // Undelete AI conversation
  async aiConversationUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { aiConversationID } = (a as KV) || {}
    if (!aiConversationID) {
      throw Error('field aiConversationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.aiConversationUndeleteEndpoint({
        aiConversationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationUndeleteEndpoint(a: KV): string {
    const { aiConversationID } = a || {}
    return `/ai-conversations/${aiConversationID}/undelete`
  }

  // Continue AI conversation
  async aiConversationContinue(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { aiConversationID, input } = (a as KV) || {}
    if (!aiConversationID) {
      throw Error('field aiConversationID is empty')
    }
    if (!input) {
      throw Error('field input is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.aiConversationContinueEndpoint({
        aiConversationID,
      }),
    }
    cfg.data = {
      input,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationContinueCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationContinue(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationContinueEndpoint(a: KV): string {
    const { aiConversationID } = a || {}
    return `/ai-conversations/${aiConversationID}/continue`
  }

  // List the caller&#x27;s agent runs that are still going
  async aiConversationRunning(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.aiConversationRunningEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationRunningCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationRunning(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationRunningEndpoint(): string {
    return '/ai-conversations/running'
  }

  // Follow a running agent run as server-sent events, from its start
  async aiConversationStream(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { aiConversationID } = (a as KV) || {}
    if (!aiConversationID) {
      throw Error('field aiConversationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.aiConversationStreamEndpoint({
        aiConversationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationStreamCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationStream(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationStreamEndpoint(a: KV): string {
    const { aiConversationID } = a || {}
    return `/ai-conversations/${aiConversationID}/stream`
  }

  // Stop the agent run going on in a conversation
  async aiConversationStop(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { aiConversationID } = (a as KV) || {}
    if (!aiConversationID) {
      throw Error('field aiConversationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.aiConversationStopEndpoint({
        aiConversationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  aiConversationStopCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.aiConversationStop(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  aiConversationStopEndpoint(a: KV): string {
    const { aiConversationID } = a || {}
    return `/ai-conversations/${aiConversationID}/stop`
  }

  // List the rooms and private conversations the caller is in, most recently active first
  async chatRoomList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatRoomListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatRoomListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatRoomList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatRoomListEndpoint(): string {
    return '/chat/rooms'
  }

  // Start a room, or open the private conversation with these people
  async chatRoomCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, name, userID, icon, color } = (a as KV) || {}
    if (!kind) {
      throw Error('field kind is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatRoomCreateEndpoint(),
    }
    cfg.data = {
      kind,
      name,
      userID,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatRoomCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatRoomCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatRoomCreateEndpoint(): string {
    return '/chat/rooms'
  }

  // Read a room the caller is in
  async chatRoomRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatRoomReadEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatRoomReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatRoomRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatRoomReadEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}`
  }

  // Rename a room
  async chatRoomUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, name, icon, color } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.chatRoomUpdateEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      name,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatRoomUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatRoomUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatRoomUpdateEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}`
  }

  // Set which assistant answers @Human in a room, and how many earlier messages it is given
  async chatRoomAssistant(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, agentID, ownContext, contextMessages } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.chatRoomAssistantEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      agentID,
      ownContext,
      contextMessages,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatRoomAssistantCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatRoomAssistant(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatRoomAssistantEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/assistant`
  }

  // Add a person to a room
  async chatMemberAdd(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, userID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatMemberAddEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      userID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMemberAddCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMemberAdd(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMemberAddEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/members`
  }

  // Remove a person from a room, or leave it
  async chatMemberRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, userID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatMemberRemoveEndpoint({
        roomID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMemberRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMemberRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMemberRemoveEndpoint(a: KV): string {
    const { roomID, userID } = a || {}
    return `/chat/rooms/${roomID}/members/${userID}`
  }

  // Make a person in a room an owner, a moderator or a member
  async chatMemberRole(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, userID, role } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    if (!role) {
      throw Error('field role is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.chatMemberRoleEndpoint({
        roomID,
        userID,
      }),
    }
    cfg.data = {
      role,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMemberRoleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMemberRole(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMemberRoleEndpoint(a: KV): string {
    const { roomID, userID } = a || {}
    return `/chat/rooms/${roomID}/members/${userID}`
  }

  // Choose how loudly a room reaches the caller, and whether its bells are also emailed
  async chatNotifications(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, level, email } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.chatNotificationsEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      level,
      email,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatNotificationsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatNotifications(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatNotificationsEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/notifications`
  }

  // Show a room as unread to the caller until they open it again
  async chatMarkUnread(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatMarkUnreadEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMarkUnreadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMarkUnread(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMarkUnreadEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/unread`
  }

  // Take a private conversation out of the caller&#x27;s list until someone writes in it or the caller starts it again
  async chatClose(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatCloseEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatCloseCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatClose(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatCloseEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/close`
  }

  // List a room&#x27;s messages, newest first
  async chatMessageList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, limit, pageCursor } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatMessageListEndpoint({
        roomID,
      }),
    }
    cfg.params = {
      limit,
      pageCursor,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMessageListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMessageList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMessageListEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/messages`
  }

  // Post a message to a room
  async chatMessageCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, body, attachmentID, replyTo } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatMessageCreateEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      body,
      attachmentID,
      replyTo,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMessageCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMessageCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMessageCreateEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/messages`
  }

  // Edit a message the caller wrote
  async chatMessageUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, messageID, body } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!messageID) {
      throw Error('field messageID is empty')
    }
    if (!body) {
      throw Error('field body is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.chatMessageUpdateEndpoint({
        roomID,
        messageID,
      }),
    }
    cfg.data = {
      body,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMessageUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMessageUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMessageUpdateEndpoint(a: KV): string {
    const { roomID, messageID } = a || {}
    return `/chat/rooms/${roomID}/messages/${messageID}`
  }

  // Delete a message the caller wrote; its place in the room stays, without its text
  async chatMessageDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, messageID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!messageID) {
      throw Error('field messageID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatMessageDeleteEndpoint({
        roomID,
        messageID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatMessageDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatMessageDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatMessageDeleteEndpoint(a: KV): string {
    const { roomID, messageID } = a || {}
    return `/chat/rooms/${roomID}/messages/${messageID}`
  }

  // Upload a file to send with the caller&#x27;s next message in a room
  async chatAttachmentUpload(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, upload } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatAttachmentUploadEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAttachmentUploadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAttachmentUpload(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAttachmentUploadEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/attachments`
  }

  // Take back a file the caller uploaded and has not sent
  async chatAttachmentDiscard(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, attachmentID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatAttachmentDiscardEndpoint({
        roomID,
        attachmentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAttachmentDiscardCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAttachmentDiscard(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAttachmentDiscardEndpoint(a: KV): string {
    const { roomID, attachmentID } = a || {}
    return `/chat/rooms/${roomID}/attachments/${attachmentID}`
  }

  // Serve a file sent in a room the caller is in
  async chatAttachmentOriginal(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, attachmentID, download } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatAttachmentOriginalEndpoint({
        roomID,
        attachmentID,
      }),
    }
    cfg.params = {
      download,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAttachmentOriginalCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAttachmentOriginal(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAttachmentOriginalEndpoint(a: KV): string {
    const { roomID, attachmentID } = a || {}
    return `/chat/rooms/${roomID}/attachments/${attachmentID}/original`
  }

  // Serve the preview of a picture sent in a room the caller is in
  async chatAttachmentPreview(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, attachmentID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatAttachmentPreviewEndpoint({
        roomID,
        attachmentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAttachmentPreviewCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAttachmentPreview(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAttachmentPreviewEndpoint(a: KV): string {
    const { roomID, attachmentID } = a || {}
    return `/chat/rooms/${roomID}/attachments/${attachmentID}/preview`
  }

  // Put an emoji on a message; once per person and emoji
  async chatReactionAdd(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, messageID, emoji } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!messageID) {
      throw Error('field messageID is empty')
    }
    if (!emoji) {
      throw Error('field emoji is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatReactionAddEndpoint({
        roomID,
        messageID,
      }),
    }
    cfg.data = {
      emoji,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatReactionAddCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatReactionAdd(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatReactionAddEndpoint(a: KV): string {
    const { roomID, messageID } = a || {}
    return `/chat/rooms/${roomID}/messages/${messageID}/reactions`
  }

  // Take the caller&#x27;s emoji off a message
  async chatReactionRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, messageID, emoji } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!messageID) {
      throw Error('field messageID is empty')
    }
    if (!emoji) {
      throw Error('field emoji is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatReactionRemoveEndpoint({
        roomID,
        messageID,
      }),
    }
    cfg.params = {
      emoji,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatReactionRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatReactionRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatReactionRemoveEndpoint(a: KV): string {
    const { roomID, messageID } = a || {}
    return `/chat/rooms/${roomID}/messages/${messageID}/reactions`
  }

  // Mark a room read up to a message
  async chatRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, seq } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!seq) {
      throw Error('field seq is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatReadEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      seq,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatReadEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat/rooms/${roomID}/read`
  }

  // Count the caller&#x27;s unread messages across all rooms
  async chatUnread(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatUnreadEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatUnreadCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatUnread(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatUnreadEndpoint(): string {
    return '/chat/unread'
  }

  // Name the @Human links a message holds, as the caller may see them
  async chatLinks(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { links } = (a as KV) || {}
    if (!links) {
      throw Error('field links is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatLinksEndpoint(),
    }
    cfg.data = {
      links,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatLinksCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatLinks(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatLinksEndpoint(): string {
    return '/chat/links'
  }

  // Count the instance&#x27;s conversations, active people, messages and files
  async chatAdminOverview(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatAdminOverviewEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminOverviewCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminOverview(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminOverviewEndpoint(): string {
    return '/chat-admin/overview'
  }

  // List every room and private conversation, without a word of what they say
  async chatAdminRoomList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, status, query } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatAdminRoomListEndpoint(),
    }
    cfg.params = {
      kind,
      status,
      query,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomListEndpoint(): string {
    return '/chat-admin/rooms'
  }

  // Read a room or private conversation and its people
  async chatAdminRoomRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatAdminRoomReadEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomReadEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}`
  }

  // What was done to a room or private conversation, without its messages, reactions or uploads
  async chatAdminRoomHistory(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatAdminRoomHistoryEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomHistoryCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomHistory(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomHistoryEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}/history`
  }

  // Rename a room, set its topic and its tile
  async chatAdminRoomUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, name, topic, icon, color } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.chatAdminRoomUpdateEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      name,
      topic,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomUpdateEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}`
  }

  // Set which assistant answers @Human in a room, and how many earlier messages it is given
  async chatAdminRoomAssistant(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, agentID, ownContext, contextMessages } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.chatAdminRoomAssistantEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      agentID,
      ownContext,
      contextMessages,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomAssistantCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomAssistant(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomAssistantEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}/assistant`
  }

  // Add a person to a room
  async chatAdminMemberAdd(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, userID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatAdminMemberAddEndpoint({
        roomID,
      }),
    }
    cfg.data = {
      userID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminMemberAddCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminMemberAdd(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminMemberAddEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}/members`
  }

  // Remove a person from a room
  async chatAdminMemberRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, userID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatAdminMemberRemoveEndpoint({
        roomID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminMemberRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminMemberRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminMemberRemoveEndpoint(a: KV): string {
    const { roomID, userID } = a || {}
    return `/chat-admin/rooms/${roomID}/members/${userID}`
  }

  // Make a person in a room an owner, a moderator or a member
  async chatAdminMemberRole(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, userID, role } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    if (!role) {
      throw Error('field role is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.chatAdminMemberRoleEndpoint({
        roomID,
        userID,
      }),
    }
    cfg.data = {
      role,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminMemberRoleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminMemberRole(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminMemberRoleEndpoint(a: KV): string {
    const { roomID, userID } = a || {}
    return `/chat-admin/rooms/${roomID}/members/${userID}`
  }

  // Delete a room or private conversation; its people no longer see it, and it can be restored
  async chatAdminRoomDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatAdminRoomDeleteEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomDeleteEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}`
  }

  // Restore a deleted room or private conversation
  async chatAdminRoomUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatAdminRoomUndeleteEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomUndeleteEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}/undelete`
  }

  // Erase a deleted room or private conversation for good, with its messages, emoji and files
  async chatAdminRoomPurge(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID } = (a as KV) || {}
    if (!roomID) {
      throw Error('field roomID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatAdminRoomPurgeEndpoint({
        roomID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminRoomPurgeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminRoomPurge(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminRoomPurgeEndpoint(a: KV): string {
    const { roomID } = a || {}
    return `/chat-admin/rooms/${roomID}/purge`
  }

  // List every file sent or uploaded in Messaging, without its name or contents
  async chatAdminFileList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roomID, query, minSize, unsent } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatAdminFileListEndpoint(),
    }
    cfg.params = {
      roomID,
      query,
      minSize,
      unsent,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminFileListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminFileList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminFileListEndpoint(): string {
    return '/chat-admin/files'
  }

  // Delete a file; the message it was sent with says it was removed by an administrator
  async chatAdminFileDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { attachmentID } = (a as KV) || {}
    if (!attachmentID) {
      throw Error('field attachmentID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatAdminFileDeleteEndpoint({
        attachmentID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatAdminFileDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatAdminFileDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatAdminFileDeleteEndpoint(a: KV): string {
    const { attachmentID } = a || {}
    return `/chat-admin/files/${attachmentID}`
  }

  // List chatbots
  async chatbotList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { query, projectID, handle, deleted, labels, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatbotListEndpoint(),
    }
    cfg.params = {
      query,
      projectID,
      handle,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotListEndpoint(): string {
    return '/chatbots/'
  }

  // Create chatbot
  async chatbotCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      handle,
      projectID,
      name,
      description,
      icon,
      color,
      enabled,
      sessionTTL,
      allowedOrigins,
      handoff,
      styling,
      scenarios,
      labels,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotCreateEndpoint(),
    }
    cfg.data = {
      handle,
      projectID,
      name,
      description,
      icon,
      color,
      enabled,
      sessionTTL,
      allowedOrigins,
      handoff,
      styling,
      scenarios,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotCreateEndpoint(): string {
    return '/chatbots'
  }

  // Read chatbot details
  async chatbotRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { chatbotID } = (a as KV) || {}
    if (!chatbotID) {
      throw Error('field chatbotID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatbotReadEndpoint({
        chatbotID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotReadEndpoint(a: KV): string {
    const { chatbotID } = a || {}
    return `/chatbots/${chatbotID}`
  }

  // Update chatbot details
  async chatbotUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      chatbotID,
      handle,
      name,
      description,
      icon,
      color,
      enabled,
      sessionTTL,
      allowedOrigins,
      handoff,
      styling,
      scenarios,
      labels,
      updatedAt,
    } = (a as KV) || {}
    if (!chatbotID) {
      throw Error('field chatbotID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.chatbotUpdateEndpoint({
        chatbotID,
      }),
    }
    cfg.data = {
      handle,
      name,
      description,
      icon,
      color,
      enabled,
      sessionTTL,
      allowedOrigins,
      handoff,
      styling,
      scenarios,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotUpdateEndpoint(a: KV): string {
    const { chatbotID } = a || {}
    return `/chatbots/${chatbotID}`
  }

  // Delete chatbot
  async chatbotDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { chatbotID } = (a as KV) || {}
    if (!chatbotID) {
      throw Error('field chatbotID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.chatbotDeleteEndpoint({
        chatbotID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotDeleteEndpoint(a: KV): string {
    const { chatbotID } = a || {}
    return `/chatbots/${chatbotID}`
  }

  // Undelete chatbot
  async chatbotUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { chatbotID } = (a as KV) || {}
    if (!chatbotID) {
      throw Error('field chatbotID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotUndeleteEndpoint({
        chatbotID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotUndeleteEndpoint(a: KV): string {
    const { chatbotID } = a || {}
    return `/chatbots/${chatbotID}/undelete`
  }

  // Regenerate chatbot widget key
  async chatbotRegenerateWidgetKey(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { chatbotID } = (a as KV) || {}
    if (!chatbotID) {
      throw Error('field chatbotID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotRegenerateWidgetKeyEndpoint({
        chatbotID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotRegenerateWidgetKeyCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotRegenerateWidgetKey(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotRegenerateWidgetKeyEndpoint(a: KV): string {
    const { chatbotID } = a || {}
    return `/chatbots/${chatbotID}/regenerate-key`
  }

  // Upload chatbot asset
  async chatbotUploadAsset(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { chatbotID, upload } = (a as KV) || {}
    if (!chatbotID) {
      throw Error('field chatbotID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotUploadAssetEndpoint({
        chatbotID,
      }),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotUploadAssetCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotUploadAsset(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotUploadAssetEndpoint(a: KV): string {
    const { chatbotID } = a || {}
    return `/chatbots/${chatbotID}/upload-asset`
  }

  // List sessions (widget + preview, aggregated)
  async chatbotSessionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { chatbotID, status, source, limit, incTotal, pageCursor, sort } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatbotSessionListEndpoint(),
    }
    cfg.params = {
      chatbotID,
      status,
      source,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionListEndpoint(): string {
    return '/chatbots/sessions/'
  }

  // Read session with steps
  async chatbotSessionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatbotSessionReadEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionReadEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/chatbots/sessions/${sessionID}`
  }

  // Force-advance session step (admin)
  async chatbotSessionAdvanceStep(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotSessionAdvanceStepEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionAdvanceStepCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionAdvanceStep(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionAdvanceStepEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/chatbots/sessions/${sessionID}/advance-step`
  }

  // Close session (admin)
  async chatbotSessionClose(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotSessionCloseEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionCloseCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionClose(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionCloseEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/chatbots/sessions/${sessionID}/close`
  }

  // Accept pending handoff
  async chatbotSessionHandoffAccept(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID, operator } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotSessionHandoffAcceptEndpoint({
        sessionID,
      }),
    }
    cfg.data = {
      operator,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionHandoffAcceptCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionHandoffAccept(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionHandoffAcceptEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/chatbots/sessions/${sessionID}/handoff-accept`
  }

  // Send operator message
  async chatbotSessionOperatorMessage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID, message, operator } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    if (!message) {
      throw Error('field message is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotSessionOperatorMessageEndpoint({
        sessionID,
      }),
    }
    cfg.data = {
      message,
      operator,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionOperatorMessageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionOperatorMessage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionOperatorMessageEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/chatbots/sessions/${sessionID}/operator-message`
  }

  // Complete handoff
  async chatbotSessionHandoffComplete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.chatbotSessionHandoffCompleteEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionHandoffCompleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionHandoffComplete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionHandoffCompleteEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/chatbots/sessions/${sessionID}/handoff-complete`
  }

  // SSE stream of session events
  async chatbotSessionStream(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.chatbotSessionStreamEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  chatbotSessionStreamCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.chatbotSessionStream(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  chatbotSessionStreamEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/chatbots/sessions/${sessionID}/stream`
  }

  // List projects
  async projectList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      query,
      handle,
      status,
      headsOnly,
      liveOrHead,
      incMembers,
      incLastAction,
      incViewer,
      deleted,
      archived,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListEndpoint(),
    }
    cfg.params = {
      query,
      handle,
      status,
      headsOnly,
      liveOrHead,
      incMembers,
      incLastAction,
      incViewer,
      deleted,
      archived,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListEndpoint(): string {
    return '/projects/'
  }

  // Create project
  async projectCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, status, config, meta, labels } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectCreateEndpoint(),
    }
    cfg.data = {
      handle,
      status,
      config,
      meta,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCreateEndpoint(): string {
    return '/projects'
  }

  // Read project details
  async projectRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectReadEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectReadEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}`
  }

  // Update project details
  async projectUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, handle, status, config, meta, updatedAt, labels } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectUpdateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      handle,
      status,
      config,
      meta,
      updatedAt,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectUpdateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}`
  }

  // Remove project
  async projectDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectDeleteEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectDeleteEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}`
  }

  // Undelete project
  async projectUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectUndeleteEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectUndeleteEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/undelete`
  }

  // Archive project
  async projectArchive(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectArchiveEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectArchiveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectArchive(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectArchiveEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/archive`
  }

  // Restore an archived project
  async projectUnarchive(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectUnarchiveEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectUnarchiveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectUnarchive(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectUnarchiveEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/unarchive`
  }

  // List project members
  async projectListMembers(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListMembersEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListMembersCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectListMembers(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListMembersEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/members`
  }

  // Add project member
  async projectAddMember(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, userID, role } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    if (!role) {
      throw Error('field role is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectAddMemberEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      userID,
      role,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAddMemberCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAddMember(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAddMemberEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/members`
  }

  // Remove project member, or one of their roles
  async projectRemoveMember(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, userID, role } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectRemoveMemberEndpoint({
        projectID,
        userID,
      }),
    }
    cfg.params = {
      role,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRemoveMemberCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRemoveMember(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRemoveMemberEndpoint(a: KV): string {
    const { projectID, userID } = a || {}
    return `/projects/${projectID}/members/${userID}`
  }

  // List project roles with their capabilities and holders
  async projectListRoles(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListRolesEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListRolesCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectListRoles(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListRolesEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/roles`
  }

  // Set the capabilities of a project role
  async projectUpdateRole(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, role, capabilities, updatedAt } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!role) {
      throw Error('field role is empty')
    }
    if (!capabilities) {
      throw Error('field capabilities is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectUpdateRoleEndpoint({
        projectID,
        role,
      }),
    }
    cfg.data = {
      capabilities,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectUpdateRoleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectUpdateRole(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectUpdateRoleEndpoint(a: KV): string {
    const { projectID, role } = a || {}
    return `/projects/${projectID}/roles/${role}`
  }

  // Reset the capabilities of a project role to its defaults
  async projectResetRole(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, role } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!role) {
      throw Error('field role is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectResetRoleEndpoint({
        projectID,
        role,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectResetRoleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectResetRole(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectResetRoleEndpoint(a: KV): string {
    const { projectID, role } = a || {}
    return `/projects/${projectID}/roles/${role}`
  }

  // List the installed connectors and whether each is permitted in the project
  async projectListConnections(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListConnectionsEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListConnectionsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectListConnections(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListConnectionsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/connections`
  }

  // Set which installed connectors the project may use
  async projectSetConnections(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, connectionIDs } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectSetConnectionsEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      connectionIDs,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSetConnectionsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSetConnections(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSetConnectionsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/connections`
  }

  // List the active LLM providers and whether each is permitted in the project
  async projectListAiProviders(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListAiProvidersEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListAiProvidersCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectListAiProviders(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListAiProvidersEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/ai-providers`
  }

  // Set which LLM providers the project&#x27;s agents may run on, and the default
  async projectSetAiProviders(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, providers, defaultProvider } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectSetAiProvidersEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      providers,
      defaultProvider,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSetAiProvidersCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSetAiProviders(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSetAiProvidersEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/ai-providers`
  }

  // Read the infrastructure the project declares and where its backups are held
  async projectGetInfrastructure(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectGetInfrastructureEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectGetInfrastructureCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectGetInfrastructure(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectGetInfrastructureEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/infrastructure`
  }

  // Set the infrastructure the project declares and where its backups are held
  async projectSetInfrastructure(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, entries, backup, backupAt } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectSetInfrastructureEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      entries,
      backup,
      backupAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSetInfrastructureCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSetInfrastructure(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSetInfrastructureEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/infrastructure`
  }

  // List the privacy notice acceptances recorded on the project, every version&#x27;s
  async projectListPrivacyNotices(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListPrivacyNoticesEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListPrivacyNoticesCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectListPrivacyNotices(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListPrivacyNoticesEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/privacy-notices`
  }

  // Record on a user&#x27;s behalf that they accepted the current privacy notice version, or withdraw that record
  async projectSetPrivacyNotice(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, userID, accepted, note, versionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectSetPrivacyNoticeEndpoint({
        projectID,
        userID,
      }),
    }
    cfg.data = {
      accepted,
      note,
      versionID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSetPrivacyNoticeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSetPrivacyNotice(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSetPrivacyNoticeEndpoint(a: KV): string {
    const { projectID, userID } = a || {}
    return `/projects/${projectID}/privacy-notices/${userID}`
  }

  // Read the project&#x27;s privacy notice, its current version, its draft and every version
  async projectPrivacyNotice(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectPrivacyNoticeEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPrivacyNoticeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPrivacyNotice(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPrivacyNoticeEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/privacy-notice`
  }

  // Save the draft of the next privacy notice version, starting one when there is none
  async projectSavePrivacyNoticeDraft(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, title, body, checklist, updatedAt } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!title) {
      throw Error('field title is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectSavePrivacyNoticeDraftEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      title,
      body,
      checklist,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSavePrivacyNoticeDraftCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSavePrivacyNoticeDraft(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSavePrivacyNoticeDraftEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/privacy-notice/draft`
  }

  // Publish the draft privacy notice version, making it the one end-users accept
  async projectPublishPrivacyNotice(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectPublishPrivacyNoticeEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPublishPrivacyNoticeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPublishPrivacyNotice(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPublishPrivacyNoticeEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/privacy-notice/publish`
  }

  // Whether the caller, as an end-user of the project, has to accept the current privacy notice version
  async projectPrivacyNoticeSelf(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectPrivacyNoticeSelfEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPrivacyNoticeSelfCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPrivacyNoticeSelf(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPrivacyNoticeSelfEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/privacy-notice/self`
  }

  // Accept the current privacy notice version as the caller
  async projectAcceptPrivacyNotice(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, versionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!versionID) {
      throw Error('field versionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectAcceptPrivacyNoticeEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      versionID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAcceptPrivacyNoticeCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAcceptPrivacyNotice(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAcceptPrivacyNoticeEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/privacy-notice/self/accept`
  }

  // List the people added to the project&#x27;s end-users, shared by every version
  async projectListEndUsers(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListEndUsersEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListEndUsersCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectListEndUsers(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListEndUsersEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/end-users`
  }

  // Add an existing platform user to the project&#x27;s end-users, with no access
  async projectAddEndUser(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, userID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectAddEndUserEndpoint({
        projectID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAddEndUserCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAddEndUser(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAddEndUserEndpoint(a: KV): string {
    const { projectID, userID } = a || {}
    return `/projects/${projectID}/end-users/${userID}`
  }

  // Remove a person from the project&#x27;s end-users, with every end-user role they hold and their place in a project user group
  async projectRemoveEndUser(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, userID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectRemoveEndUserEndpoint({
        projectID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRemoveEndUserCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRemoveEndUser(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRemoveEndUserEndpoint(a: KV): string {
    const { projectID, userID } = a || {}
    return `/projects/${projectID}/end-users/${userID}`
  }

  // Create a platform user in the default user group and add them to the project&#x27;s end-users
  async projectCreateEndUser(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, name, email, roleIDs, privacyNoticeAccepted } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!name) {
      throw Error('field name is empty')
    }
    if (!email) {
      throw Error('field email is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectCreateEndUserEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      email,
      roleIDs,
      privacyNoticeAccepted,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCreateEndUserCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCreateEndUser(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCreateEndUserEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/end-users`
  }

  // Get project resource graph
  async projectGraph(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectGraphEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectGraphCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectGraph(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectGraphEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/graph`
  }

  // Create a draft revision of the project
  async projectCreateRevision(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectCreateRevisionEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCreateRevisionCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCreateRevision(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCreateRevisionEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/revision`
  }

  // Delete a draft version of the project, or the whole project when it is the only version
  async projectDeleteVersion(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectDeleteVersionEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectDeleteVersionCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectDeleteVersion(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectDeleteVersionEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/version`
  }

  // Export this version of the project as a package
  async projectExportPackage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectExportPackageEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectExportPackageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectExportPackage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectExportPackageEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/package`
  }

  // Export this version of the project as a bundle, a .zip of the package and the files it reads
  async projectExportPackageBundle(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectExportPackageBundleEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectExportPackageBundleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectExportPackageBundle(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectExportPackageBundleEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/package/bundle`
  }

  // Report what installing a project package on this instance needs
  async projectCheckPackage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { pkg, llmProviders } = (a as KV) || {}
    if (!pkg) {
      throw Error('field pkg is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectCheckPackageEndpoint(),
    }
    cfg.data = {
      pkg,
      llmProviders,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCheckPackageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCheckPackage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCheckPackageEndpoint(): string {
    return '/projects/package/check'
  }

  // Install a project package as a draft project, or as a draft version of a project
  async projectInstallPackage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { pkg, projectID, name, llmProviders } = (a as KV) || {}
    if (!pkg) {
      throw Error('field pkg is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectInstallPackageEndpoint(),
    }
    cfg.data = {
      pkg,
      projectID,
      name,
      llmProviders,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectInstallPackageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectInstallPackage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectInstallPackageEndpoint(): string {
    return '/projects/package/install'
  }

  // Report what installing an uploaded project bundle on this instance needs
  async projectCheckPackageBundle(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload, llmProviders } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectCheckPackageBundleEndpoint(),
    }
    cfg.data = {
      upload,
      llmProviders,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCheckPackageBundleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCheckPackageBundle(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCheckPackageBundleEndpoint(): string {
    return '/projects/package/bundle/check'
  }

  // Install an uploaded project bundle as a draft project, or as a draft version of a project
  async projectInstallPackageBundle(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload, projectID, name, llmProviders } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectInstallPackageBundleEndpoint(),
    }
    cfg.data = {
      upload,
      projectID,
      name,
      llmProviders,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectInstallPackageBundleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectInstallPackageBundle(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectInstallPackageBundleEndpoint(): string {
    return '/projects/package/bundle/install'
  }

  // List project revisions
  async projectListRevisions(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectListRevisionsEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectListRevisionsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectListRevisions(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectListRevisionsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/revisions`
  }

  // List a version&#x27;s approval gates, their state and the requests raised against them
  async projectGates(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectGatesEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectGatesCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectGates(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectGatesEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/gates`
  }

  // List the configuration changes recorded against a project version, newest first
  async projectChangelog(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, beforeActionID, limit } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectChangelogEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      beforeActionID,
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectChangelogCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectChangelog(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectChangelogEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/changelog`
  }

  // List what was recorded against a project version, newest first, reads left out
  async projectEventLog(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, beforeActionID, limit, from, to, stage, outcome, actorID, traceID, query } =
      (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectEventLogEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      beforeActionID,
      limit,
      from,
      to,
      stage,
      outcome,
      actorID,
      traceID,
      query,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectEventLogCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectEventLog(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectEventLogEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/history`
  }

  // Read one event&#x27;s chain of cause and effect as the caller&#x27;s event log shows it, what it does not show as blanks
  async projectEventChain(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, actionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!actionID) {
      throw Error('field actionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectEventChainEndpoint({
        projectID,
        actionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectEventChainCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectEventChain(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectEventChainEndpoint(a: KV): string {
    const { projectID, actionID } = a || {}
    return `/projects/${projectID}/history/${actionID}/chain`
  }

  // Count what was recorded against a project version, by day, as the event log lists it
  async projectEventLogCounts(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, from, to, stage, outcome, actorID, traceID, query } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectEventLogCountsEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      from,
      to,
      stage,
      outcome,
      actorID,
      traceID,
      query,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectEventLogCountsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectEventLogCounts(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectEventLogCountsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/history/counts`
  }

  // List the MCP sessions that called tools in the project, newest first
  async projectMcpSessions(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, beforeSessionID, limit, status, userID, client, from, query } =
      (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMcpSessionsEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      beforeSessionID,
      limit,
      status,
      userID,
      client,
      from,
      query,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMcpSessionsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMcpSessions(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMcpSessionsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/mcp-sessions`
  }

  // List the people and MCP clients of the project&#x27;s MCP sessions, for its filters
  async projectMcpSessionFacets(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMcpSessionFacetsEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMcpSessionFacetsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMcpSessionFacets(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMcpSessionFacetsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/mcp-sessions/facets`
  }

  // Read one MCP session as the project&#x27;s history shows it, its tool calls and what it changed
  async projectMcpSession(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, sessionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMcpSessionEndpoint({
        projectID,
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMcpSessionCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMcpSession(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMcpSessionEndpoint(a: KV): string {
    const { projectID, sessionID } = a || {}
    return `/projects/${projectID}/mcp-sessions/${sessionID}`
  }

  // List the gate requests the caller may see, on one version or every version of the project
  async projectApprovals(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, allVersions } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectApprovalsEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      allVersions,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectApprovalsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectApprovals(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectApprovalsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/approvals`
  }

  // Set the approval gates of a draft version
  async projectUpdateGates(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, keys, signatory, quorum, requester, evidence, lapse } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!keys) {
      throw Error('field keys is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectUpdateGatesEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      keys,
      signatory,
      quorum,
      requester,
      evidence,
      lapse,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectUpdateGatesCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectUpdateGates(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectUpdateGatesEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/gates`
  }

  // Ask for sign-off on one approval gate of a draft version
  async projectRaiseGateRequest(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, gate, note, changeType } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!gate) {
      throw Error('field gate is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRaiseGateRequestEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      gate,
      note,
      changeType,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRaiseGateRequestCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRaiseGateRequest(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRaiseGateRequestEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/gates/requests`
  }

  // Sign an open gate request for every named role the caller holds
  async projectSignGateRequest(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, note } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectSignGateRequestEndpoint({
        projectID,
        requestID,
      }),
    }
    cfg.data = {
      note,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSignGateRequestCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSignGateRequest(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSignGateRequestEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/gates/requests/${requestID}/sign`
  }

  // Send an open gate request back to its requester
  async projectSendBackGateRequest(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, note } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    if (!note) {
      throw Error('field note is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectSendBackGateRequestEndpoint({
        projectID,
        requestID,
      }),
    }
    cfg.data = {
      note,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSendBackGateRequestCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSendBackGateRequest(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSendBackGateRequestEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/gates/requests/${requestID}/send-back`
  }

  // Compute deployment plan (diff, risk, suggested mapping) for a draft revision
  async projectGetDeploymentPlan(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectGetDeploymentPlanEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectGetDeploymentPlanCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectGetDeploymentPlan(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectGetDeploymentPlanEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/publish`
  }

  // Publish a draft project
  async projectPublish(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, confirm, mappings, discardRecords } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectPublishEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      confirm,
      mappings,
      discardRecords,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPublishCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPublish(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPublishEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/publish`
  }

  // List AI systems
  async projectAiSystemList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      handle,
      projectAiSystemID,
      riskClass,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectAiSystemListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      handle,
      projectAiSystemID,
      riskClass,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAiSystemListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAiSystemList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAiSystemListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/ai-systems/`
  }

  // Create AI system
  async projectAiSystemCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      handle,
      name,
      description,
      intendedPurpose,
      expectedEndUsers,
      classification,
      oversight,
      transparency,
      riskClass,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectAiSystemCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      handle,
      name,
      description,
      intendedPurpose,
      expectedEndUsers,
      classification,
      oversight,
      transparency,
      riskClass,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAiSystemCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAiSystemCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAiSystemCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/ai-systems/`
  }

  // Read AI system
  async projectAiSystemRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectAiSystemID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectAiSystemID) {
      throw Error('field projectAiSystemID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectAiSystemReadEndpoint({
        projectID,
        projectAiSystemID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAiSystemReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAiSystemRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAiSystemReadEndpoint(a: KV): string {
    const { projectID, projectAiSystemID } = a || {}
    return `/projects/${projectID}/ai-systems/${projectAiSystemID}`
  }

  // Update AI system
  async projectAiSystemUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectAiSystemID,
      handle,
      name,
      description,
      intendedPurpose,
      expectedEndUsers,
      classification,
      oversight,
      transparency,
      riskClass,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectAiSystemID) {
      throw Error('field projectAiSystemID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectAiSystemUpdateEndpoint({
        projectID,
        projectAiSystemID,
      }),
    }
    cfg.data = {
      handle,
      name,
      description,
      intendedPurpose,
      expectedEndUsers,
      classification,
      oversight,
      transparency,
      riskClass,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAiSystemUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAiSystemUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAiSystemUpdateEndpoint(a: KV): string {
    const { projectID, projectAiSystemID } = a || {}
    return `/projects/${projectID}/ai-systems/${projectAiSystemID}`
  }

  // Delete AI system
  async projectAiSystemDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectAiSystemID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectAiSystemID) {
      throw Error('field projectAiSystemID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectAiSystemDeleteEndpoint({
        projectID,
        projectAiSystemID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAiSystemDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAiSystemDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAiSystemDeleteEndpoint(a: KV): string {
    const { projectID, projectAiSystemID } = a || {}
    return `/projects/${projectID}/ai-systems/${projectAiSystemID}`
  }

  // Add resource to AI system
  async projectAiSystemEntryAdd(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectAiSystemID, resourceRef } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectAiSystemID) {
      throw Error('field projectAiSystemID is empty')
    }
    if (!resourceRef) {
      throw Error('field resourceRef is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectAiSystemEntryAddEndpoint({
        projectID,
        projectAiSystemID,
      }),
    }
    cfg.data = {
      resourceRef,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAiSystemEntryAddCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAiSystemEntryAdd(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAiSystemEntryAddEndpoint(a: KV): string {
    const { projectID, projectAiSystemID } = a || {}
    return `/projects/${projectID}/ai-systems/${projectAiSystemID}/entries`
  }

  // Remove resource from AI system
  async projectAiSystemEntryRemove(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectAiSystemID, resourceRef } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectAiSystemID) {
      throw Error('field projectAiSystemID is empty')
    }
    if (!resourceRef) {
      throw Error('field resourceRef is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectAiSystemEntryRemoveEndpoint({
        projectID,
        projectAiSystemID,
      }),
    }
    cfg.params = {
      resourceRef,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectAiSystemEntryRemoveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectAiSystemEntryRemove(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectAiSystemEntryRemoveEndpoint(a: KV): string {
    const { projectID, projectAiSystemID } = a || {}
    return `/projects/${projectID}/ai-systems/${projectAiSystemID}/entries`
  }

  // List FRIA risk scenarios
  async projectFriaScenarioList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectFriaScenarioID,
      aiSystemID,
      severity,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectFriaScenarioListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectFriaScenarioID,
      aiSystemID,
      severity,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectFriaScenarioListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectFriaScenarioList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectFriaScenarioListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/fria-scenarios/`
  }

  // Create FRIA risk scenario
  async projectFriaScenarioCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      aiSystemIDs,
      title,
      severity,
      description,
      triggerTypes,
      triggerDescription,
      impactedParties,
      vulnerableGroups,
      vulnerableGroupsNotes,
      rights,
      harmVectors,
      harmVectorsDescription,
      framework,
      kind,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectFriaScenarioCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      aiSystemIDs,
      title,
      severity,
      description,
      triggerTypes,
      triggerDescription,
      impactedParties,
      vulnerableGroups,
      vulnerableGroupsNotes,
      rights,
      harmVectors,
      harmVectorsDescription,
      framework,
      kind,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectFriaScenarioCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectFriaScenarioCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectFriaScenarioCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/fria-scenarios/`
  }

  // Read FRIA risk scenario
  async projectFriaScenarioRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectFriaScenarioID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectFriaScenarioID) {
      throw Error('field projectFriaScenarioID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectFriaScenarioReadEndpoint({
        projectID,
        projectFriaScenarioID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectFriaScenarioReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectFriaScenarioRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectFriaScenarioReadEndpoint(a: KV): string {
    const { projectID, projectFriaScenarioID } = a || {}
    return `/projects/${projectID}/fria-scenarios/${projectFriaScenarioID}`
  }

  // Update FRIA risk scenario
  async projectFriaScenarioUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectFriaScenarioID,
      aiSystemIDs,
      title,
      severity,
      description,
      triggerTypes,
      triggerDescription,
      impactedParties,
      vulnerableGroups,
      vulnerableGroupsNotes,
      rights,
      harmVectors,
      harmVectorsDescription,
      framework,
      kind,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectFriaScenarioID) {
      throw Error('field projectFriaScenarioID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectFriaScenarioUpdateEndpoint({
        projectID,
        projectFriaScenarioID,
      }),
    }
    cfg.data = {
      aiSystemIDs,
      title,
      severity,
      description,
      triggerTypes,
      triggerDescription,
      impactedParties,
      vulnerableGroups,
      vulnerableGroupsNotes,
      rights,
      harmVectors,
      harmVectorsDescription,
      framework,
      kind,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectFriaScenarioUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectFriaScenarioUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectFriaScenarioUpdateEndpoint(a: KV): string {
    const { projectID, projectFriaScenarioID } = a || {}
    return `/projects/${projectID}/fria-scenarios/${projectFriaScenarioID}`
  }

  // Delete FRIA risk scenario
  async projectFriaScenarioDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectFriaScenarioID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectFriaScenarioID) {
      throw Error('field projectFriaScenarioID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectFriaScenarioDeleteEndpoint({
        projectID,
        projectFriaScenarioID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectFriaScenarioDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectFriaScenarioDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectFriaScenarioDeleteEndpoint(a: KV): string {
    const { projectID, projectFriaScenarioID } = a || {}
    return `/projects/${projectID}/fria-scenarios/${projectFriaScenarioID}`
  }

  // List policies
  async projectPolicyList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectPolicyID,
      category,
      status,
      kind,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectPolicyListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectPolicyID,
      category,
      status,
      kind,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPolicyListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPolicyList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPolicyListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/policies/`
  }

  // Create policy
  async projectPolicyCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      title,
      category,
      status,
      kind,
      version,
      body,
      appVersion,
      ownerID,
      clauses,
      history,
      fileName,
      fileSize,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectPolicyCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      title,
      category,
      status,
      kind,
      version,
      body,
      appVersion,
      ownerID,
      clauses,
      history,
      fileName,
      fileSize,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPolicyCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPolicyCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPolicyCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/policies/`
  }

  // Read policy
  async projectPolicyRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectPolicyID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectPolicyID) {
      throw Error('field projectPolicyID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectPolicyReadEndpoint({
        projectID,
        projectPolicyID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPolicyReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPolicyRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPolicyReadEndpoint(a: KV): string {
    const { projectID, projectPolicyID } = a || {}
    return `/projects/${projectID}/policies/${projectPolicyID}`
  }

  // Update policy
  async projectPolicyUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectPolicyID,
      title,
      category,
      status,
      kind,
      version,
      body,
      appVersion,
      ownerID,
      clauses,
      history,
      fileName,
      fileSize,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectPolicyID) {
      throw Error('field projectPolicyID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectPolicyUpdateEndpoint({
        projectID,
        projectPolicyID,
      }),
    }
    cfg.data = {
      title,
      category,
      status,
      kind,
      version,
      body,
      appVersion,
      ownerID,
      clauses,
      history,
      fileName,
      fileSize,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPolicyUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPolicyUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPolicyUpdateEndpoint(a: KV): string {
    const { projectID, projectPolicyID } = a || {}
    return `/projects/${projectID}/policies/${projectPolicyID}`
  }

  // Delete policy
  async projectPolicyDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectPolicyID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectPolicyID) {
      throw Error('field projectPolicyID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectPolicyDeleteEndpoint({
        projectID,
        projectPolicyID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPolicyDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPolicyDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPolicyDeleteEndpoint(a: KV): string {
    const { projectID, projectPolicyID } = a || {}
    return `/projects/${projectID}/policies/${projectPolicyID}`
  }

  // List sensitive data register entries
  async projectSensitiveDataList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectSensitiveDataID,
      category,
      level,
      status,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectSensitiveDataListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectSensitiveDataID,
      category,
      level,
      status,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSensitiveDataListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSensitiveDataList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSensitiveDataListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/sensitive-data/`
  }

  // Create sensitive data register entry
  async projectSensitiveDataCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      name,
      category,
      level,
      status,
      subject,
      description,
      purpose,
      source,
      ownerID,
      reviewedAt,
      locations,
      roles,
      retention,
      deletion,
      controls,
      recipients,
      countries,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectSensitiveDataCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      category,
      level,
      status,
      subject,
      description,
      purpose,
      source,
      ownerID,
      reviewedAt,
      locations,
      roles,
      retention,
      deletion,
      controls,
      recipients,
      countries,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSensitiveDataCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSensitiveDataCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSensitiveDataCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/sensitive-data/`
  }

  // Read sensitive data register entry
  async projectSensitiveDataRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectSensitiveDataID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectSensitiveDataID) {
      throw Error('field projectSensitiveDataID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectSensitiveDataReadEndpoint({
        projectID,
        projectSensitiveDataID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSensitiveDataReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSensitiveDataRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSensitiveDataReadEndpoint(a: KV): string {
    const { projectID, projectSensitiveDataID } = a || {}
    return `/projects/${projectID}/sensitive-data/${projectSensitiveDataID}`
  }

  // Update sensitive data register entry
  async projectSensitiveDataUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectSensitiveDataID,
      name,
      category,
      level,
      status,
      subject,
      description,
      purpose,
      source,
      ownerID,
      reviewedAt,
      locations,
      roles,
      retention,
      deletion,
      controls,
      recipients,
      countries,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectSensitiveDataID) {
      throw Error('field projectSensitiveDataID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectSensitiveDataUpdateEndpoint({
        projectID,
        projectSensitiveDataID,
      }),
    }
    cfg.data = {
      name,
      category,
      level,
      status,
      subject,
      description,
      purpose,
      source,
      ownerID,
      reviewedAt,
      locations,
      roles,
      retention,
      deletion,
      controls,
      recipients,
      countries,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSensitiveDataUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSensitiveDataUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSensitiveDataUpdateEndpoint(a: KV): string {
    const { projectID, projectSensitiveDataID } = a || {}
    return `/projects/${projectID}/sensitive-data/${projectSensitiveDataID}`
  }

  // Delete sensitive data register entry
  async projectSensitiveDataDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectSensitiveDataID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectSensitiveDataID) {
      throw Error('field projectSensitiveDataID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectSensitiveDataDeleteEndpoint({
        projectID,
        projectSensitiveDataID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSensitiveDataDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSensitiveDataDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSensitiveDataDeleteEndpoint(a: KV): string {
    const { projectID, projectSensitiveDataID } = a || {}
    return `/projects/${projectID}/sensitive-data/${projectSensitiveDataID}`
  }

  // List external forms
  async projectExternalFormList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectExternalFormID,
      access,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectExternalFormListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectExternalFormID,
      access,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectExternalFormListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectExternalFormList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectExternalFormListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/external-forms/`
  }

  // Create external form
  async projectExternalFormCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      name,
      url,
      access,
      clientID,
      description,
      controls,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectExternalFormCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      url,
      access,
      clientID,
      description,
      controls,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectExternalFormCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectExternalFormCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectExternalFormCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/external-forms/`
  }

  // Read external form
  async projectExternalFormRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectExternalFormID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectExternalFormID) {
      throw Error('field projectExternalFormID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectExternalFormReadEndpoint({
        projectID,
        projectExternalFormID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectExternalFormReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectExternalFormRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectExternalFormReadEndpoint(a: KV): string {
    const { projectID, projectExternalFormID } = a || {}
    return `/projects/${projectID}/external-forms/${projectExternalFormID}`
  }

  // Update external form
  async projectExternalFormUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectExternalFormID,
      name,
      url,
      access,
      clientID,
      description,
      controls,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
      updatedAt,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectExternalFormID) {
      throw Error('field projectExternalFormID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectExternalFormUpdateEndpoint({
        projectID,
        projectExternalFormID,
      }),
    }
    cfg.data = {
      name,
      url,
      access,
      clientID,
      description,
      controls,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectExternalFormUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectExternalFormUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectExternalFormUpdateEndpoint(a: KV): string {
    const { projectID, projectExternalFormID } = a || {}
    return `/projects/${projectID}/external-forms/${projectExternalFormID}`
  }

  // Delete external form
  async projectExternalFormDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectExternalFormID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectExternalFormID) {
      throw Error('field projectExternalFormID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectExternalFormDeleteEndpoint({
        projectID,
        projectExternalFormID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectExternalFormDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectExternalFormDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectExternalFormDeleteEndpoint(a: KV): string {
    const { projectID, projectExternalFormID } = a || {}
    return `/projects/${projectID}/external-forms/${projectExternalFormID}`
  }

  // List progressive web apps
  async projectPwaList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, query, projectPwaID, access, deleted, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectPwaListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectPwaID,
      access,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPwaListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPwaList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPwaListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/pwas/`
  }

  // Create progressive web app
  async projectPwaCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      name,
      url,
      access,
      clientID,
      description,
      controls,
      stores,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectPwaCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      url,
      access,
      clientID,
      description,
      controls,
      stores,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPwaCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPwaCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPwaCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/pwas/`
  }

  // Read progressive web app
  async projectPwaRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectPwaID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectPwaID) {
      throw Error('field projectPwaID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectPwaReadEndpoint({
        projectID,
        projectPwaID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPwaReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPwaRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPwaReadEndpoint(a: KV): string {
    const { projectID, projectPwaID } = a || {}
    return `/projects/${projectID}/pwas/${projectPwaID}`
  }

  // Update progressive web app
  async projectPwaUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectPwaID,
      name,
      url,
      access,
      clientID,
      description,
      controls,
      stores,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
      updatedAt,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectPwaID) {
      throw Error('field projectPwaID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectPwaUpdateEndpoint({
        projectID,
        projectPwaID,
      }),
    }
    cfg.data = {
      name,
      url,
      access,
      clientID,
      description,
      controls,
      stores,
      maintainerType,
      maintainerUserID,
      maintainerName,
      maintainerContact,
      sourceVersion,
      sourceRepo,
      sourceRef,
      sourceNote,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPwaUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPwaUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPwaUpdateEndpoint(a: KV): string {
    const { projectID, projectPwaID } = a || {}
    return `/projects/${projectID}/pwas/${projectPwaID}`
  }

  // Delete progressive web app
  async projectPwaDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectPwaID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectPwaID) {
      throw Error('field projectPwaID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectPwaDeleteEndpoint({
        projectID,
        projectPwaID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectPwaDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectPwaDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectPwaDeleteEndpoint(a: KV): string {
    const { projectID, projectPwaID } = a || {}
    return `/projects/${projectID}/pwas/${projectPwaID}`
  }

  // List content delivery networks
  async projectCdnList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, query, projectCdnID, status, deleted, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectCdnListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectCdnID,
      status,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCdnListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCdnList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCdnListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/cdns/`
  }

  // Create content delivery network
  async projectCdnCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      name,
      status,
      aiSystemID,
      hosts,
      operator,
      description,
      purpose,
      nature,
      ai,
      aiWhy,
      assets,
      dataLeaves,
      region,
      approverID,
      declineReason,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectCdnCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      status,
      aiSystemID,
      hosts,
      operator,
      description,
      purpose,
      nature,
      ai,
      aiWhy,
      assets,
      dataLeaves,
      region,
      approverID,
      declineReason,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCdnCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCdnCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCdnCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/cdns/`
  }

  // Read content delivery network
  async projectCdnRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectCdnID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectCdnID) {
      throw Error('field projectCdnID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectCdnReadEndpoint({
        projectID,
        projectCdnID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCdnReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCdnRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCdnReadEndpoint(a: KV): string {
    const { projectID, projectCdnID } = a || {}
    return `/projects/${projectID}/cdns/${projectCdnID}`
  }

  // Update content delivery network
  async projectCdnUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectCdnID,
      name,
      status,
      aiSystemID,
      hosts,
      operator,
      description,
      purpose,
      nature,
      ai,
      aiWhy,
      assets,
      dataLeaves,
      region,
      approverID,
      declineReason,
      updatedAt,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectCdnID) {
      throw Error('field projectCdnID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectCdnUpdateEndpoint({
        projectID,
        projectCdnID,
      }),
    }
    cfg.data = {
      name,
      status,
      aiSystemID,
      hosts,
      operator,
      description,
      purpose,
      nature,
      ai,
      aiWhy,
      assets,
      dataLeaves,
      region,
      approverID,
      declineReason,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCdnUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCdnUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCdnUpdateEndpoint(a: KV): string {
    const { projectID, projectCdnID } = a || {}
    return `/projects/${projectID}/cdns/${projectCdnID}`
  }

  // Delete content delivery network
  async projectCdnDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectCdnID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectCdnID) {
      throw Error('field projectCdnID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectCdnDeleteEndpoint({
        projectID,
        projectCdnID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCdnDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCdnDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCdnDeleteEndpoint(a: KV): string {
    const { projectID, projectCdnID } = a || {}
    return `/projects/${projectID}/cdns/${projectCdnID}`
  }

  // Switch cdnjs, the platform&#x27;s default CDN, on or off for a project version
  async projectCdnCdnjs(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, allowed } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectCdnCdnjsEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      allowed,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectCdnCdnjsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectCdnCdnjs(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectCdnCdnjsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/cdns/cdnjs`
  }

  // List DPIA processes
  async projectDpiaList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, query, projectDpiaID, result, deleted, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectDpiaListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectDpiaID,
      result,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectDpiaListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectDpiaList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectDpiaListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/dpia/`
  }

  // Create DPIA process
  async projectDpiaCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, name, purpose, subjects, basis, resources, classification, icon, color } =
      (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectDpiaCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      purpose,
      subjects,
      basis,
      resources,
      classification,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectDpiaCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectDpiaCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectDpiaCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/dpia/`
  }

  // Read DPIA process
  async projectDpiaRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectDpiaID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectDpiaID) {
      throw Error('field projectDpiaID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectDpiaReadEndpoint({
        projectID,
        projectDpiaID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectDpiaReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectDpiaRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectDpiaReadEndpoint(a: KV): string {
    const { projectID, projectDpiaID } = a || {}
    return `/projects/${projectID}/dpia/${projectDpiaID}`
  }

  // Update DPIA process
  async projectDpiaUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectDpiaID,
      name,
      purpose,
      subjects,
      basis,
      resources,
      classification,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectDpiaID) {
      throw Error('field projectDpiaID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectDpiaUpdateEndpoint({
        projectID,
        projectDpiaID,
      }),
    }
    cfg.data = {
      name,
      purpose,
      subjects,
      basis,
      resources,
      classification,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectDpiaUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectDpiaUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectDpiaUpdateEndpoint(a: KV): string {
    const { projectID, projectDpiaID } = a || {}
    return `/projects/${projectID}/dpia/${projectDpiaID}`
  }

  // Delete DPIA process
  async projectDpiaDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectDpiaID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectDpiaID) {
      throw Error('field projectDpiaID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectDpiaDeleteEndpoint({
        projectID,
        projectDpiaID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectDpiaDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectDpiaDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectDpiaDeleteEndpoint(a: KV): string {
    const { projectID, projectDpiaID } = a || {}
    return `/projects/${projectID}/dpia/${projectDpiaID}`
  }

  // List knowledge register entries
  async projectKnowledgeRegisterList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectKnowledgeRegisterID,
      status,
      intendedUse,
      knowledgeBaseID,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectKnowledgeRegisterListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectKnowledgeRegisterID,
      status,
      intendedUse,
      knowledgeBaseID,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectKnowledgeRegisterListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectKnowledgeRegisterList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectKnowledgeRegisterListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/knowledge-register/`
  }

  // Create knowledge register entry
  async projectKnowledgeRegisterCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      name,
      status,
      intendedUse,
      knowledgeBaseID,
      ownerID,
      moduleIDs,
      docTypes,
      thirdParty,
      thirdPartyCategory,
      provenance,
      createdOn,
      updatedOn,
      importDates,
      country,
      businessUnit,
      legalDomain,
      languages,
      notes,
      reviews,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectKnowledgeRegisterCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      status,
      intendedUse,
      knowledgeBaseID,
      ownerID,
      moduleIDs,
      docTypes,
      thirdParty,
      thirdPartyCategory,
      provenance,
      createdOn,
      updatedOn,
      importDates,
      country,
      businessUnit,
      legalDomain,
      languages,
      notes,
      reviews,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectKnowledgeRegisterCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectKnowledgeRegisterCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectKnowledgeRegisterCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/knowledge-register/`
  }

  // Read knowledge register entry
  async projectKnowledgeRegisterRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectKnowledgeRegisterID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectKnowledgeRegisterID) {
      throw Error('field projectKnowledgeRegisterID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectKnowledgeRegisterReadEndpoint({
        projectID,
        projectKnowledgeRegisterID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectKnowledgeRegisterReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectKnowledgeRegisterRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectKnowledgeRegisterReadEndpoint(a: KV): string {
    const { projectID, projectKnowledgeRegisterID } = a || {}
    return `/projects/${projectID}/knowledge-register/${projectKnowledgeRegisterID}`
  }

  // Update knowledge register entry
  async projectKnowledgeRegisterUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectKnowledgeRegisterID,
      name,
      status,
      intendedUse,
      knowledgeBaseID,
      ownerID,
      moduleIDs,
      docTypes,
      thirdParty,
      thirdPartyCategory,
      provenance,
      createdOn,
      updatedOn,
      importDates,
      country,
      businessUnit,
      legalDomain,
      languages,
      notes,
      reviews,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectKnowledgeRegisterID) {
      throw Error('field projectKnowledgeRegisterID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectKnowledgeRegisterUpdateEndpoint({
        projectID,
        projectKnowledgeRegisterID,
      }),
    }
    cfg.data = {
      name,
      status,
      intendedUse,
      knowledgeBaseID,
      ownerID,
      moduleIDs,
      docTypes,
      thirdParty,
      thirdPartyCategory,
      provenance,
      createdOn,
      updatedOn,
      importDates,
      country,
      businessUnit,
      legalDomain,
      languages,
      notes,
      reviews,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectKnowledgeRegisterUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectKnowledgeRegisterUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectKnowledgeRegisterUpdateEndpoint(a: KV): string {
    const { projectID, projectKnowledgeRegisterID } = a || {}
    return `/projects/${projectID}/knowledge-register/${projectKnowledgeRegisterID}`
  }

  // Delete knowledge register entry
  async projectKnowledgeRegisterDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectKnowledgeRegisterID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectKnowledgeRegisterID) {
      throw Error('field projectKnowledgeRegisterID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectKnowledgeRegisterDeleteEndpoint({
        projectID,
        projectKnowledgeRegisterID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectKnowledgeRegisterDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectKnowledgeRegisterDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectKnowledgeRegisterDeleteEndpoint(a: KV): string {
    const { projectID, projectKnowledgeRegisterID } = a || {}
    return `/projects/${projectID}/knowledge-register/${projectKnowledgeRegisterID}`
  }

  // List runtime enforcements
  async projectRuntimeEnforcementList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectRuntimeEnforcementID,
      status,
      aiSystemID,
      riskScenarioID,
      resourceRef,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRuntimeEnforcementListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectRuntimeEnforcementID,
      status,
      aiSystemID,
      riskScenarioID,
      resourceRef,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRuntimeEnforcementListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRuntimeEnforcementList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRuntimeEnforcementListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/runtime-enforcements/`
  }

  // Create runtime enforcement
  async projectRuntimeEnforcementCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      title,
      status,
      stage,
      kind,
      action,
      matching,
      aiSystemID,
      riskScenarioID,
      resourceRef,
      ownerID,
      terms,
      patterns,
      detectors,
      classifierProviderID,
      classifierCategories,
      message,
      revealTerm,
      source,
      fileName,
      notes,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRuntimeEnforcementCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      title,
      status,
      stage,
      kind,
      action,
      matching,
      aiSystemID,
      riskScenarioID,
      resourceRef,
      ownerID,
      terms,
      patterns,
      detectors,
      classifierProviderID,
      classifierCategories,
      message,
      revealTerm,
      source,
      fileName,
      notes,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRuntimeEnforcementCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRuntimeEnforcementCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRuntimeEnforcementCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/runtime-enforcements/`
  }

  // Read runtime enforcement
  async projectRuntimeEnforcementRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectRuntimeEnforcementID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectRuntimeEnforcementID) {
      throw Error('field projectRuntimeEnforcementID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRuntimeEnforcementReadEndpoint({
        projectID,
        projectRuntimeEnforcementID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRuntimeEnforcementReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRuntimeEnforcementRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRuntimeEnforcementReadEndpoint(a: KV): string {
    const { projectID, projectRuntimeEnforcementID } = a || {}
    return `/projects/${projectID}/runtime-enforcements/${projectRuntimeEnforcementID}`
  }

  // Update runtime enforcement
  async projectRuntimeEnforcementUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectRuntimeEnforcementID,
      title,
      status,
      stage,
      kind,
      action,
      matching,
      aiSystemID,
      riskScenarioID,
      resourceRef,
      ownerID,
      terms,
      patterns,
      detectors,
      classifierProviderID,
      classifierCategories,
      message,
      revealTerm,
      source,
      fileName,
      notes,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectRuntimeEnforcementID) {
      throw Error('field projectRuntimeEnforcementID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectRuntimeEnforcementUpdateEndpoint({
        projectID,
        projectRuntimeEnforcementID,
      }),
    }
    cfg.data = {
      title,
      status,
      stage,
      kind,
      action,
      matching,
      aiSystemID,
      riskScenarioID,
      resourceRef,
      ownerID,
      terms,
      patterns,
      detectors,
      classifierProviderID,
      classifierCategories,
      message,
      revealTerm,
      source,
      fileName,
      notes,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRuntimeEnforcementUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRuntimeEnforcementUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRuntimeEnforcementUpdateEndpoint(a: KV): string {
    const { projectID, projectRuntimeEnforcementID } = a || {}
    return `/projects/${projectID}/runtime-enforcements/${projectRuntimeEnforcementID}`
  }

  // Delete runtime enforcement
  async projectRuntimeEnforcementDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectRuntimeEnforcementID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectRuntimeEnforcementID) {
      throw Error('field projectRuntimeEnforcementID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectRuntimeEnforcementDeleteEndpoint({
        projectID,
        projectRuntimeEnforcementID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRuntimeEnforcementDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRuntimeEnforcementDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRuntimeEnforcementDeleteEndpoint(a: KV): string {
    const { projectID, projectRuntimeEnforcementID } = a || {}
    return `/projects/${projectID}/runtime-enforcements/${projectRuntimeEnforcementID}`
  }

  // List monitoring rules
  async projectMonitoringRuleList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectMonitoringRuleID,
      status,
      pattern,
      riskScenarioID,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMonitoringRuleListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectMonitoringRuleID,
      status,
      pattern,
      riskScenarioID,
      ownerID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/monitoring-rules/`
  }

  // Events a rule step can watch
  async projectMonitoringRuleEvents(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMonitoringRuleEventsEndpoint({
        projectID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleEventsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleEvents(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleEventsEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/monitoring-rules/events`
  }

  // Create monitoring rule
  async projectMonitoringRuleCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      name,
      status,
      pattern,
      riskScenarioID,
      ownerID,
      windowN,
      windowUnit,
      count,
      steps,
      notes,
      actions,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectMonitoringRuleCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      name,
      status,
      pattern,
      riskScenarioID,
      ownerID,
      windowN,
      windowUnit,
      count,
      steps,
      notes,
      actions,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/monitoring-rules/`
  }

  // Read monitoring rule
  async projectMonitoringRuleRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectMonitoringRuleID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectMonitoringRuleID) {
      throw Error('field projectMonitoringRuleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMonitoringRuleReadEndpoint({
        projectID,
        projectMonitoringRuleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleReadEndpoint(a: KV): string {
    const { projectID, projectMonitoringRuleID } = a || {}
    return `/projects/${projectID}/monitoring-rules/${projectMonitoringRuleID}`
  }

  // Update monitoring rule
  async projectMonitoringRuleUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectMonitoringRuleID,
      name,
      status,
      pattern,
      riskScenarioID,
      ownerID,
      windowN,
      windowUnit,
      count,
      steps,
      notes,
      actions,
      updatedAt,
      icon,
      color,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectMonitoringRuleID) {
      throw Error('field projectMonitoringRuleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectMonitoringRuleUpdateEndpoint({
        projectID,
        projectMonitoringRuleID,
      }),
    }
    cfg.data = {
      name,
      status,
      pattern,
      riskScenarioID,
      ownerID,
      windowN,
      windowUnit,
      count,
      steps,
      notes,
      actions,
      updatedAt,
      icon,
      color,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleUpdateEndpoint(a: KV): string {
    const { projectID, projectMonitoringRuleID } = a || {}
    return `/projects/${projectID}/monitoring-rules/${projectMonitoringRuleID}`
  }

  // Delete monitoring rule
  async projectMonitoringRuleDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectMonitoringRuleID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectMonitoringRuleID) {
      throw Error('field projectMonitoringRuleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectMonitoringRuleDeleteEndpoint({
        projectID,
        projectMonitoringRuleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleDeleteEndpoint(a: KV): string {
    const { projectID, projectMonitoringRuleID } = a || {}
    return `/projects/${projectID}/monitoring-rules/${projectMonitoringRuleID}`
  }

  // List a rule&#x27;s firings, newest first
  async projectMonitoringRuleFirings(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectMonitoringRuleID, limit } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectMonitoringRuleID) {
      throw Error('field projectMonitoringRuleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMonitoringRuleFiringsEndpoint({
        projectID,
        projectMonitoringRuleID,
      }),
    }
    cfg.params = {
      limit,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleFiringsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleFirings(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleFiringsEndpoint(a: KV): string {
    const { projectID, projectMonitoringRuleID } = a || {}
    return `/projects/${projectID}/monitoring-rules/${projectMonitoringRuleID}/firings`
  }

  // Read the events behind one firing
  async projectMonitoringRuleEvidence(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectMonitoringRuleID, firingID, around, related, scope } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectMonitoringRuleID) {
      throw Error('field projectMonitoringRuleID is empty')
    }
    if (!firingID) {
      throw Error('field firingID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectMonitoringRuleEvidenceEndpoint({
        projectID,
        projectMonitoringRuleID,
        firingID,
      }),
    }
    cfg.params = {
      around,
      related,
      scope,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectMonitoringRuleEvidenceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectMonitoringRuleEvidence(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectMonitoringRuleEvidenceEndpoint(a: KV): string {
    const { projectID, projectMonitoringRuleID, firingID } = a || {}
    return `/projects/${projectID}/monitoring-rules/${projectMonitoringRuleID}/firings/${firingID}`
  }

  // List requests
  async projectRequestList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      type,
      revisionID,
      versionID,
      status,
      queue,
      channel,
      assigneeID,
      workerID,
      watcherID,
      slaHot,
      untriaged,
      ruleID,
      firingID,
      parentID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      type,
      revisionID,
      versionID,
      status,
      queue,
      channel,
      assigneeID,
      workerID,
      watcherID,
      slaHot,
      untriaged,
      ruleID,
      firingID,
      parentID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/requests/`
  }

  // Raise a request
  async projectRequestCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      type,
      revisionID,
      title,
      description,
      status,
      impact,
      urgency,
      priority,
      queue,
      source,
      channel,
      requesterID,
      requesterName,
      requesterContact,
      assigneeID,
      riskScenarioID,
      aiSystemID,
      dueAt,
      tags,
      fields,
      resolution,
      parentID,
      triaged,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!type) {
      throw Error('field type is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRequestCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      type,
      revisionID,
      title,
      description,
      status,
      impact,
      urgency,
      priority,
      queue,
      source,
      channel,
      requesterID,
      requesterName,
      requesterContact,
      assigneeID,
      riskScenarioID,
      aiSystemID,
      dueAt,
      tags,
      fields,
      resolution,
      parentID,
      triaged,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/requests/`
  }

  // Read request
  async projectRequestRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestReadEndpoint({
        projectID,
        requestID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestReadEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}`
  }

  // Update request
  async projectRequestUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      requestID,
      title,
      description,
      status,
      impact,
      urgency,
      priority,
      queue,
      source,
      channel,
      requesterID,
      requesterName,
      requesterContact,
      assigneeID,
      riskScenarioID,
      aiSystemID,
      dueAt,
      tags,
      fields,
      resolution,
      triaged,
      triageReason,
      updatedAt,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectRequestUpdateEndpoint({
        projectID,
        requestID,
      }),
    }
    cfg.data = {
      title,
      description,
      status,
      impact,
      urgency,
      priority,
      queue,
      source,
      channel,
      requesterID,
      requesterName,
      requesterContact,
      assigneeID,
      riskScenarioID,
      aiSystemID,
      dueAt,
      tags,
      fields,
      resolution,
      triaged,
      triageReason,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestUpdateEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}`
  }

  // Delete request
  async projectRequestDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectRequestDeleteEndpoint({
        projectID,
        requestID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestDeleteEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}`
  }

  // Assign several requests at once, all or none; a new one becomes assigned
  async projectRequestAssign(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, assigneeID, triaged } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRequestAssignEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      requestID,
      assigneeID,
      triaged,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestAssignCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestAssign(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestAssignEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/requests/assign`
  }

  // Confirm several requests awaiting triage at once, as they are filed, all or none
  async projectRequestTriage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, accept } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRequestTriageEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      requestID,
      accept,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestTriageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestTriage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestTriageEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/requests/triage`
  }

  // Ask the triage advisor again about a request awaiting triage; returns the request with what it said
  async projectRequestAdvise(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRequestAdviseEndpoint({
        projectID,
        requestID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestAdviseCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestAdvise(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestAdviseEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/advise`
  }

  // What happened to the request, newest first: raised, saved (with what changed), carried over
  async projectRequestTimeline(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestTimelineEndpoint({
        projectID,
        requestID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestTimelineCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestTimeline(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestTimelineEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/timeline`
  }

  // Its collaborators and watchers, and the people who can read it and so may be added
  async projectRequestPeople(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestPeopleEndpoint({
        projectID,
        requestID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestPeopleCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestPeople(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestPeopleEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/people`
  }

  // Add a collaborator or watcher; watching it yourself needs read, anything else edit
  async projectRequestAddPerson(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, userID, kind } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    if (!kind) {
      throw Error('field kind is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRequestAddPersonEndpoint({
        projectID,
        requestID,
      }),
    }
    cfg.data = {
      userID,
      kind,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestAddPersonCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestAddPerson(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestAddPersonEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/people`
  }

  // Take a collaborator or watcher off; leaving it yourself needs read, anyone else edit
  async projectRequestRemovePerson(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, userID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectRequestRemovePersonEndpoint({
        projectID,
        requestID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestRemovePersonCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestRemovePerson(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestRemovePersonEndpoint(a: KV): string {
    const { projectID, requestID, userID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/people/${userID}`
  }

  // Its team discussion, oldest first
  async projectRequestMessages(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestMessagesEndpoint({
        projectID,
        requestID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestMessagesCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestMessages(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestMessagesEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/messages`
  }

  // Post to its team discussion; needs read. Mentioned readers are notified
  async projectRequestPostMessage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, body } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    if (!body) {
      throw Error('field body is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRequestPostMessageEndpoint({
        projectID,
        requestID,
      }),
    }
    cfg.data = {
      body,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestPostMessageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestPostMessage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestPostMessageEndpoint(a: KV): string {
    const { projectID, requestID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/messages`
  }

  // Change a message; only its author may. The earlier body is kept
  async projectRequestEditMessage(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, requestID, messageID, body } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!requestID) {
      throw Error('field requestID is empty')
    }
    if (!messageID) {
      throw Error('field messageID is empty')
    }
    if (!body) {
      throw Error('field body is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectRequestEditMessageEndpoint({
        projectID,
        requestID,
        messageID,
      }),
    }
    cfg.data = {
      body,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestEditMessageCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestEditMessage(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestEditMessageEndpoint(a: KV): string {
    const { projectID, requestID, messageID } = a || {}
    return `/projects/${projectID}/requests/${requestID}/messages/${messageID}`
  }

  // List submissions
  async projectSubmissionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      regime,
      obligation,
      status,
      revisionID,
      aiSystemID,
      requestID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectSubmissionListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      regime,
      obligation,
      status,
      revisionID,
      aiSystemID,
      requestID,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/submissions/`
  }

  // The obligations of a regime, each with how many of its rows a project can answer
  async projectSubmissionCatalogue(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, regime } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!regime) {
      throw Error('field regime is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectSubmissionCatalogueEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      regime,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionCatalogueCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionCatalogue(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionCatalogueEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/submissions/catalogue`
  }

  // Generate a submission: every row the project can answer is read from it
  async projectSubmissionCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, regime, obligation, revisionID, aiSystemID, scope, dueAt, dueNote } =
      (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!regime) {
      throw Error('field regime is empty')
    }
    if (!obligation) {
      throw Error('field obligation is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectSubmissionCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      regime,
      obligation,
      revisionID,
      aiSystemID,
      scope,
      dueAt,
      dueNote,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/submissions/`
  }

  // Read submission
  async projectSubmissionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, submissionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!submissionID) {
      throw Error('field submissionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectSubmissionReadEndpoint({
        projectID,
        submissionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionReadEndpoint(a: KV): string {
    const { projectID, submissionID } = a || {}
    return `/projects/${projectID}/submissions/${submissionID}`
  }

  // Update its scope and deadline
  async projectSubmissionUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, submissionID, scope, dueAt, dueNote, updatedAt } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!submissionID) {
      throw Error('field submissionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectSubmissionUpdateEndpoint({
        projectID,
        submissionID,
      }),
    }
    cfg.data = {
      scope,
      dueAt,
      dueNote,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionUpdateEndpoint(a: KV): string {
    const { projectID, submissionID } = a || {}
    return `/projects/${projectID}/submissions/${submissionID}`
  }

  // Read every row from the project again, keeping what people wrote
  async projectSubmissionRegenerate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, submissionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!submissionID) {
      throw Error('field submissionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectSubmissionRegenerateEndpoint({
        projectID,
        submissionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionRegenerateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionRegenerate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionRegenerateEndpoint(a: KV): string {
    const { projectID, submissionID } = a || {}
    return `/projects/${projectID}/submissions/${submissionID}/regenerate`
  }

  // Write the answer to one requirement, and accept it or take the acceptance back
  async projectSubmissionAnswer(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, submissionID, section, requirement, written, accept } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!submissionID) {
      throw Error('field submissionID is empty')
    }
    if (!section) {
      throw Error('field section is empty')
    }
    if (!requirement) {
      throw Error('field requirement is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectSubmissionAnswerEndpoint({
        projectID,
        submissionID,
      }),
    }
    cfg.data = {
      section,
      requirement,
      written,
      accept,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionAnswerCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionAnswer(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionAnswerEndpoint(a: KV): string {
    const { projectID, submissionID } = a || {}
    return `/projects/${projectID}/submissions/${submissionID}/answer`
  }

  // Move it to its next status: to review, submitted, then acknowledged
  async projectSubmissionAdvance(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, submissionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!submissionID) {
      throw Error('field submissionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectSubmissionAdvanceEndpoint({
        projectID,
        submissionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionAdvanceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionAdvance(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionAdvanceEndpoint(a: KV): string {
    const { projectID, submissionID } = a || {}
    return `/projects/${projectID}/submissions/${submissionID}/advance`
  }

  // The report as a PDF
  async projectSubmissionExport(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, submissionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!submissionID) {
      throw Error('field submissionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectSubmissionExportEndpoint({
        projectID,
        submissionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionExportCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionExport(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionExportEndpoint(a: KV): string {
    const { projectID, submissionID } = a || {}
    return `/projects/${projectID}/submissions/${submissionID}/export`
  }

  // Delete submission
  async projectSubmissionDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, submissionID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!submissionID) {
      throw Error('field submissionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectSubmissionDeleteEndpoint({
        projectID,
        submissionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectSubmissionDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectSubmissionDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectSubmissionDeleteEndpoint(a: KV): string {
    const { projectID, submissionID } = a || {}
    return `/projects/${projectID}/submissions/${submissionID}`
  }

  // List requests across projects
  async projectRequestDeskList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      versionID,
      query,
      type,
      status,
      priority,
      queue,
      channel,
      assigneeID,
      workerID,
      watcherID,
      slaHot,
      untriaged,
      resolvedAfter,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestDeskListEndpoint(),
    }
    cfg.params = {
      projectID,
      versionID,
      query,
      type,
      status,
      priority,
      queue,
      channel,
      assigneeID,
      workerID,
      watcherID,
      slaHot,
      untriaged,
      resolvedAfter,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestDeskListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestDeskList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestDeskListEndpoint(): string {
    return '/project-requests/'
  }

  // List the gate requests the caller may see on every version of every project they may read
  async projectRequestDeskApprovals(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestDeskApprovalsEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestDeskApprovalsCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestDeskApprovals(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestDeskApprovalsEndpoint(): string {
    return '/project-requests/approvals'
  }

  // Count each queue&#x27;s requests the caller may read: open, unassigned, near breach, breached, and of those resolved in the last 30 days how many met their service level
  async projectRequestDeskOverview(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRequestDeskOverviewEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestDeskOverviewCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestDeskOverview(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestDeskOverviewEndpoint(): string {
    return '/project-requests/overview'
  }

  // Save the Service Desk settings with why they change; the change is logged with who made it and when, and a new warning share moves every open request&#x27;s warning
  async projectRequestDeskSettings(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sla, queues, advisor, approvals, intake, reason } = (a as KV) || {}
    if (!reason) {
      throw Error('field reason is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectRequestDeskSettingsEndpoint(),
    }
    cfg.data = {
      sla,
      queues,
      advisor,
      approvals,
      intake,
      reason,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRequestDeskSettingsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRequestDeskSettings(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRequestDeskSettingsEndpoint(): string {
    return '/project-requests/settings'
  }

  // List risk frameworks
  async projectRiskFrameworkList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      query,
      projectRiskFrameworkID,
      handle,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRiskFrameworkListEndpoint({
        projectID,
      }),
    }
    cfg.params = {
      query,
      projectRiskFrameworkID,
      handle,
      deleted,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRiskFrameworkListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRiskFrameworkList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRiskFrameworkListEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/risk-frameworks/`
  }

  // Create risk framework
  async projectRiskFrameworkCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      handle,
      name,
      short,
      subtitle,
      icon,
      color,
      chapters,
      values,
      parties,
      groups,
      triggersHarm,
      vectorsHarm,
      triggersBenefit,
      vectorsBenefit,
      framingHarm,
      framingBenefit,
      labels,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.projectRiskFrameworkCreateEndpoint({
        projectID,
      }),
    }
    cfg.data = {
      handle,
      name,
      short,
      subtitle,
      icon,
      color,
      chapters,
      values,
      parties,
      groups,
      triggersHarm,
      vectorsHarm,
      triggersBenefit,
      vectorsBenefit,
      framingHarm,
      framingBenefit,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRiskFrameworkCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRiskFrameworkCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRiskFrameworkCreateEndpoint(a: KV): string {
    const { projectID } = a || {}
    return `/projects/${projectID}/risk-frameworks/`
  }

  // Read risk framework
  async projectRiskFrameworkRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectRiskFrameworkID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectRiskFrameworkID) {
      throw Error('field projectRiskFrameworkID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.projectRiskFrameworkReadEndpoint({
        projectID,
        projectRiskFrameworkID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRiskFrameworkReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRiskFrameworkRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRiskFrameworkReadEndpoint(a: KV): string {
    const { projectID, projectRiskFrameworkID } = a || {}
    return `/projects/${projectID}/risk-frameworks/${projectRiskFrameworkID}`
  }

  // Update risk framework
  async projectRiskFrameworkUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      projectID,
      projectRiskFrameworkID,
      handle,
      name,
      short,
      subtitle,
      icon,
      color,
      chapters,
      values,
      parties,
      groups,
      triggersHarm,
      vectorsHarm,
      triggersBenefit,
      vectorsBenefit,
      framingHarm,
      framingBenefit,
      labels,
      updatedAt,
    } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectRiskFrameworkID) {
      throw Error('field projectRiskFrameworkID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.projectRiskFrameworkUpdateEndpoint({
        projectID,
        projectRiskFrameworkID,
      }),
    }
    cfg.data = {
      handle,
      name,
      short,
      subtitle,
      icon,
      color,
      chapters,
      values,
      parties,
      groups,
      triggersHarm,
      vectorsHarm,
      triggersBenefit,
      vectorsBenefit,
      framingHarm,
      framingBenefit,
      labels,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRiskFrameworkUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRiskFrameworkUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRiskFrameworkUpdateEndpoint(a: KV): string {
    const { projectID, projectRiskFrameworkID } = a || {}
    return `/projects/${projectID}/risk-frameworks/${projectRiskFrameworkID}`
  }

  // Delete risk framework
  async projectRiskFrameworkDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID, projectRiskFrameworkID } = (a as KV) || {}
    if (!projectID) {
      throw Error('field projectID is empty')
    }
    if (!projectRiskFrameworkID) {
      throw Error('field projectRiskFrameworkID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.projectRiskFrameworkDeleteEndpoint({
        projectID,
        projectRiskFrameworkID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  projectRiskFrameworkDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.projectRiskFrameworkDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  projectRiskFrameworkDeleteEndpoint(a: KV): string {
    const { projectID, projectRiskFrameworkID } = a || {}
    return `/projects/${projectID}/risk-frameworks/${projectRiskFrameworkID}`
  }

  // Upload what is to be imported and open an import session on it; a bundle (.zip), a project package (.json), a namespace export (.zip of YAML) or a YAML file
  async bundleImportUpload(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.bundleImportUploadEndpoint(),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  bundleImportUploadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.bundleImportUpload(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  bundleImportUploadEndpoint(): string {
    return '/import/'
  }

  // Report what the import session would do to each namespace, module, page, chart, workflow and project, and why it would be refused; writes nothing
  async bundleImportPlan(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID, onExisting, prune, allowUnresolved, nameMatches, llmProviders, diff } =
      (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.bundleImportPlanEndpoint({
        sessionID,
      }),
    }
    cfg.data = {
      onExisting,
      prune,
      allowUnresolved,
      nameMatches,
      llmProviders,
      diff,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  bundleImportPlanCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.bundleImportPlan(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  bundleImportPlanEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/import/${sessionID}/plan`
  }

  // Run the import session; everything is checked first and nothing is written when anything refuses
  async bundleImportApply(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID, onExisting, prune, allowUnresolved, nameMatches, llmProviders, diff } =
      (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.bundleImportApplyEndpoint({
        sessionID,
      }),
    }
    cfg.data = {
      onExisting,
      prune,
      allowUnresolved,
      nameMatches,
      llmProviders,
      diff,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  bundleImportApplyCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.bundleImportApply(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  bundleImportApplyEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/import/${sessionID}/apply`
  }

  // Fetch an export by the link another instance gave and open an import session on it; only from a host this instance&#x27;s promotion.fetch-hosts setting names
  async bundleImportFetch(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { url } = (a as KV) || {}
    if (!url) {
      throw Error('field url is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.bundleImportFetchEndpoint(),
    }
    cfg.data = {
      url,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  bundleImportFetchCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.bundleImportFetch(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  bundleImportFetchEndpoint(): string {
    return '/import/fetch'
  }

  // Close the import session and delete its upload
  async bundleImportDiscard(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.bundleImportDiscardEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  bundleImportDiscardCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.bundleImportDiscard(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  bundleImportDiscardEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/import/${sessionID}`
  }

  // Write an export as the caller and give a link another instance can fetch it by, once, within 15 minutes; the whole instance (what it holds outside projects and every live project) unless select names what goes in
  async bundleExportLink(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { select, depth, without } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.bundleExportLinkEndpoint(),
    }
    cfg.data = {
      select,
      depth,
      without,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  bundleExportLinkCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.bundleExportLink(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  bundleExportLinkEndpoint(): string {
    return '/export/link'
  }

  // List tenants
  async tenantList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { query, handle, status, deleted, labels, limit, incTotal, pageCursor, sort } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.tenantListEndpoint(),
    }
    cfg.params = {
      query,
      handle,
      status,
      deleted,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantListEndpoint(): string {
    return '/tenants/'
  }

  // Create tenant
  async tenantCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, status, config, meta, labels } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantCreateEndpoint(),
    }
    cfg.data = {
      handle,
      status,
      config,
      meta,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantCreateEndpoint(): string {
    return '/tenants'
  }

  // Read tenant details
  async tenantRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.tenantReadEndpoint({
        tenantID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantReadEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}`
  }

  // Update tenant details
  async tenantUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID, handle, status, config, meta, updatedAt, labels } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.tenantUpdateEndpoint({
        tenantID,
      }),
    }
    cfg.data = {
      handle,
      status,
      config,
      meta,
      updatedAt,
      labels,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantUpdateEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}`
  }

  // Remove tenant
  async tenantDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.tenantDeleteEndpoint({
        tenantID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantDeleteEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}`
  }

  // Undelete tenant
  async tenantUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantUndeleteEndpoint({
        tenantID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantUndeleteEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}/undelete`
  }

  // Suspend tenant
  async tenantSuspend(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantSuspendEndpoint({
        tenantID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantSuspendCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantSuspend(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantSuspendEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}/suspend`
  }

  // Activate tenant
  async tenantActivate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantActivateEndpoint({
        tenantID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantActivateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantActivate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantActivateEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}/activate`
  }

  // Archive tenant
  async tenantArchive(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantArchiveEndpoint({
        tenantID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantArchiveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantArchive(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantArchiveEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}/archive`
  }

  // List tenant members
  async tenantListMembers(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.tenantListMembersEndpoint({
        tenantID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantListMembersCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantListMembers(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantListMembersEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}/members`
  }

  // Invite tenant member
  async tenantAddMember(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID, userID, role } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantAddMemberEndpoint({
        tenantID,
      }),
    }
    cfg.data = {
      userID,
      role,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantAddMemberCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantAddMember(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantAddMemberEndpoint(a: KV): string {
    const { tenantID } = a || {}
    return `/tenants/${tenantID}/members`
  }

  // Update tenant member
  async tenantUpdateMember(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID, userID, role, status } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.tenantUpdateMemberEndpoint({
        tenantID,
        userID,
      }),
    }
    cfg.data = {
      role,
      status,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantUpdateMemberCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantUpdateMember(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantUpdateMemberEndpoint(a: KV): string {
    const { tenantID, userID } = a || {}
    return `/tenants/${tenantID}/members/${userID}`
  }

  // Remove tenant member
  async tenantRemoveMember(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID, userID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.tenantRemoveMemberEndpoint({
        tenantID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantRemoveMemberCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantRemoveMember(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantRemoveMemberEndpoint(a: KV): string {
    const { tenantID, userID } = a || {}
    return `/tenants/${tenantID}/members/${userID}`
  }

  // Suspend tenant member
  async tenantSuspendMember(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID, userID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantSuspendMemberEndpoint({
        tenantID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantSuspendMemberCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantSuspendMember(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantSuspendMemberEndpoint(a: KV): string {
    const { tenantID, userID } = a || {}
    return `/tenants/${tenantID}/members/${userID}/suspend`
  }

  // Activate tenant member
  async tenantActivateMember(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { tenantID, userID } = (a as KV) || {}
    if (!tenantID) {
      throw Error('field tenantID is empty')
    }
    if (!userID) {
      throw Error('field userID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.tenantActivateMemberEndpoint({
        tenantID,
        userID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  tenantActivateMemberCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.tenantActivateMember(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  tenantActivateMemberEndpoint(a: KV): string {
    const { tenantID, userID } = a || {}
    return `/tenants/${tenantID}/members/${userID}/activate`
  }

  // List DML connections
  async dmlConnectionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, type, connectionID } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dmlConnectionListEndpoint(),
    }
    cfg.params = {
      handle,
      type,
      connectionID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlConnectionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlConnectionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlConnectionListEndpoint(): string {
    return '/dml/connections'
  }

  // Create DML connection
  async dmlConnectionCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { handle, label, params } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.dmlConnectionCreateEndpoint(),
    }
    cfg.data = {
      handle,
      label,
      params,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlConnectionCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlConnectionCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlConnectionCreateEndpoint(): string {
    return '/dml/connections'
  }

  // Read DML connection
  async dmlConnectionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dmlConnectionReadEndpoint({
        connectionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlConnectionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlConnectionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlConnectionReadEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/dml/connections/${connectionID}`
  }

  // List external models for a DML connection
  async dmlConnectionModels(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, ident } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dmlConnectionModelsEndpoint({
        connectionID,
      }),
    }
    cfg.params = {
      ident,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlConnectionModelsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlConnectionModels(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlConnectionModelsEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/dml/connections/${connectionID}/models`
  }

  // Create DML mapping
  async dmlMappingCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      connectionID,
      namespaceHandle,
      sourceIdent,
      moduleHandle,
      moduleName,
      skip,
      identifier,
      columns,
    } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!sourceIdent) {
      throw Error('field sourceIdent is empty')
    }
    if (!moduleHandle) {
      throw Error('field moduleHandle is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.dmlMappingCreateEndpoint({
        connectionID,
      }),
    }
    cfg.data = {
      namespaceHandle,
      sourceIdent,
      moduleHandle,
      moduleName,
      skip,
      identifier,
      columns,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlMappingCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlMappingCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlMappingCreateEndpoint(a: KV): string {
    const { connectionID } = a || {}
    return `/dml/connections/${connectionID}/mapping`
  }

  // Read DML mapping
  async dmlMappingRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, mappingID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!mappingID) {
      throw Error('field mappingID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dmlMappingReadEndpoint({
        connectionID,
        mappingID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlMappingReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlMappingRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlMappingReadEndpoint(a: KV): string {
    const { connectionID, mappingID } = a || {}
    return `/dml/connections/${connectionID}/mapping/${mappingID}`
  }

  // Update DML mapping
  async dmlMappingUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      connectionID,
      mappingID,
      namespaceHandle,
      sourceIdent,
      moduleHandle,
      moduleName,
      skip,
      identifier,
      columns,
    } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!mappingID) {
      throw Error('field mappingID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.dmlMappingUpdateEndpoint({
        connectionID,
        mappingID,
      }),
    }
    cfg.data = {
      namespaceHandle,
      sourceIdent,
      moduleHandle,
      moduleName,
      skip,
      identifier,
      columns,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlMappingUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlMappingUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlMappingUpdateEndpoint(a: KV): string {
    const { connectionID, mappingID } = a || {}
    return `/dml/connections/${connectionID}/mapping/${mappingID}`
  }

  // Delete DML mapping
  async dmlMappingDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, mappingID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!mappingID) {
      throw Error('field mappingID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.dmlMappingDeleteEndpoint({
        connectionID,
        mappingID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlMappingDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlMappingDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlMappingDeleteEndpoint(a: KV): string {
    const { connectionID, mappingID } = a || {}
    return `/dml/connections/${connectionID}/mapping/${mappingID}`
  }

  // Start DML import run (applies schema then imports data)
  async dmlImportRun(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, mappingID, method } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!mappingID) {
      throw Error('field mappingID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.dmlImportRunEndpoint({
        connectionID,
        mappingID,
      }),
    }
    cfg.data = {
      method,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlImportRunCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlImportRun(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlImportRunEndpoint(a: KV): string {
    const { connectionID, mappingID } = a || {}
    return `/dml/connections/${connectionID}/mapping/${mappingID}/import`
  }

  // Read DML import run status
  async dmlImportRunRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { connectionID, mappingID, runID } = (a as KV) || {}
    if (!connectionID) {
      throw Error('field connectionID is empty')
    }
    if (!mappingID) {
      throw Error('field mappingID is empty')
    }
    if (!runID) {
      throw Error('field runID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.dmlImportRunReadEndpoint({
        connectionID,
        mappingID,
        runID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  dmlImportRunReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.dmlImportRunRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  dmlImportRunReadEndpoint(a: KV): string {
    const { connectionID, mappingID, runID } = a || {}
    return `/dml/connections/${connectionID}/mapping/${mappingID}/import/${runID}`
  }
}
