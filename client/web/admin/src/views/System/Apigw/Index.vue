<template>
  <b-container
    fluid="xl"
    class="d-flex flex-column flex-fill pt-2 pb-3"
  >
    <c-content-header :title="$t('title')" />

    <div
      class="d-flex flex-column h-100"
    >
      <c-settings-editor
        :settings="settings.values"
        :processing="settings.processing"
        :success="settings.success"
        class="mb-3"
        @submit="onSettingsSubmit"
      />

      <c-route-list
        class="flex-fill"
      />
    </div>
  </b-container>
</template>

<script>
import editorHelpers from 'corteza-webapp-admin/src/mixins/editorHelpers'
import CSettingsEditor from 'corteza-webapp-admin/src/components/Apigw/CSettingsEditor'
import CRouteList from 'corteza-webapp-admin/src/components/Apigw/CRouteList'

export default {
  components: {
    CRouteList,
    CSettingsEditor,
  },

  mixins: [
    editorHelpers,
  ],

  i18nOptions: {
    namespaces: ['system.apigw'],
  },

  data () {
    return {
      settings: {
        processing: false,
        success: false,

        values: {},
      },
    }
  },

  created () {
    this.fetchSettings()
  },

  methods: {
    onSettingsSubmit (settings) {
      this.settings.processing = true

      const values = Object.entries(settings).map(([name, value]) => {
        return { name, value }
      })

      this.$SystemAPI.settingsUpdate({ values })
        .then(() => {
          this.animateSuccess('settings')
          this.toastSuccess(this.$t('notification:settings.system.apigw.success'))
          this.$Settings.fetch()
        })
        .catch(this.toastErrorHandler(this.$t('notification:settings.system.apigw.error')))
        .finally(() => {
          this.settings.processing = false
        })
    },

    fetchSettings () {
      this.incLoader()

      this.$SystemAPI.settingsList()
        .then((settings = []) => {
          this.settings.values = Object.fromEntries(
            settings
              .filter(({ name }) => name.startsWith('apigw.'))
              .map(({ name, value }) => [name, value]),
          )
        })
        .catch(this.toastErrorHandler(this.$t('notification:settings.system.fetch.error')))
        .finally(() => {
          this.decLoader()
        })
    },
  },
}
</script>
