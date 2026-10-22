import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

const isSet = (id?: string) => !!id && id !== '0'

// Opens what a notification points at. One with a `link` opens it, through
// the router when it is one of this app's routes. A `record` notification
// opens in its openMode: the record on its record page (`pageID` names the
// page, else the module's first record page), or, with only `pageID`, that
// page; `commentID` rides along as the `comment` query param. Anything else
// has nothing to open.
export function useOpenNotification() {
  const route = useRoute()
  const router = useRouter()
  const $ComposeAPI = inject<any>('$ComposeAPI', null)
  const $toast = inject<any>('$toast', null)
  const { t } = useI18n()

  function openLink(link: string) {
    const url = new URL(link, window.location.href)
    const path = url.pathname + url.search + url.hash
    if (url.origin === window.location.origin && router.resolve(path).matched?.length) {
      return router.push(path)
    }
    window.location.href = url.toString()
  }

  return async function openNotification(notification: { kind?: string; config?: any }) {
    const { config = {}, kind } = notification
    if (config.link) {
      return openLink(config.link)
    }
    if (kind !== 'record' || !$ComposeAPI) {
      return
    }

    const { namespaceID, moduleID, recordID, openMode, edit, commentID } = config
    const hasRecord = isSet(recordID)
    // A page named without a record is a plain page, not a record page.
    const plainPage = !hasRecord && isSet(config.pageID)

    try {
      const namespace = await $ComposeAPI.namespaceRead({ namespaceID })
      if (!namespace) {
        $toast?.toastDanger?.(t('notifications.namespaceNotFound'))
        return
      }

      let pageID = isSet(config.pageID) ? config.pageID : ''
      if (!pageID) {
        const { set: recordPages = [] } = await $ComposeAPI.pageList({ namespaceID, moduleID })
        if (!recordPages.length) {
          $toast?.toastDanger?.(t('notifications.pageNotFound'))
          return
        }
        pageID = recordPages[0].pageID
      }

      if (hasRecord && moduleID) {
        try {
          const record = await $ComposeAPI.recordRead({ namespaceID, moduleID, recordID })
          if (!record) {
            $toast?.toastDanger?.(t('notifications.recordNotFound'))
            return
          }
        } catch {
          $toast?.toastDanger?.(t('notifications.recordNotFound'))
          return
        }
      }

      const slug = namespace.slug || namespace.namespaceID
      const recID = hasRecord ? recordID : '0'
      const query: Record<string, string> = {
        ...(edit && !plainPage ? { edit: '1' } : {}),
        ...(isSet(commentID) ? { comment: commentID } : {}),
      }

      const hasComposeRoute = router.hasRoute(plainPage ? 'page' : 'page.record')
      const u = new URL(window.location.href)
      const external = new URL(
        plainPage
          ? `${u.origin}/compose/namespace/${slug}/pages/${pageID}`
          : `${u.origin}/compose/namespace/${slug}/pages/${pageID}/records/${recID}`,
      )
      Object.entries(query).forEach(([k, v]) => external.searchParams.set(k, v))
      const externalUrl = external.toString()

      const routeLocation = plainPage
        ? { name: 'page', params: { slug, pageID }, query }
        : { name: 'page.record', params: { slug, pageID, recordID: recID }, query }

      // Modal (a plain page has no modal and opens in place)
      if (openMode === 'modal' && !plainPage) {
        if (hasComposeRoute) {
          const modalQuery = {
            recordPageID: pageID,
            recordID: recID,
            ...query,
          }
          // If targeting a different namespace, navigate there first so RecordModal
          // opens in the correct namespace context with its page store populated.
          if (route.params.slug !== slug) {
            return router.push({ name: 'pages', params: { slug }, query: modalQuery })
          }
          return router.push({
            query: { ...route.query, ...modalQuery },
          })
        }

        // Outside Compose — redirect to namespace root with modal query params
        const modalUrl = new URL(`${u.origin}/compose/namespace/${slug}`)
        modalUrl.searchParams.set('recordPageID', pageID)
        modalUrl.searchParams.set('recordID', recID)
        Object.entries(query).forEach(([k, v]) => modalUrl.searchParams.set(k, v))
        window.location.href = modalUrl.toString()
        return
      }

      // New tab
      if (openMode === 'newTab') {
        return hasComposeRoute
          ? window.open(router.resolve(routeLocation).href, '_blank', 'noopener')
          : window.open(externalUrl, '_blank', 'noopener')
      }

      // Same tab (default) or modal fallback outside Compose
      if (hasComposeRoute) {
        return router.push(routeLocation)
      }
      window.location.href = externalUrl
    } catch {
      $toast?.toastDanger?.(t('notifications.recordRedirectError'))
    }
  }
}
