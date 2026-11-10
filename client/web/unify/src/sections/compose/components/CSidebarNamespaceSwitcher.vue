<template>
  <!-- The switcher and the nav's search share one edge and one width; editing
       the namespace and the list of all of them live in its dropdown. -->
  <div v-if="!hideNamespaceList" class="px-3 pt-2">
    <FloatLabel variant="on" class="w-full">
      <CInputSelect
        id="namespace-selector"
        :model-value="currentNamespaceObject"
        :options="selectOptions"
        option-label="name"
        data-key="namespaceID"
        :hide-search="false"
        :filter-fields="['name', 'slug']"
        auto-filter-focus
        reset-filter-on-hide
        :placeholder="$t('sidebar.namespaceSelector.placeholder')"
        size="small"
        class="w-full"
        @update:model-value="handleNamespaceChange"
      >
        <template #value="{ value, placeholder }">
          <span class="flex items-center gap-2 min-w-0">
            <NamespaceTile v-if="value" :namespace="value" size="xs" />
            <span class="whitespace-normal break-words">{{ value?.name || placeholder }}</span>
          </span>
        </template>
        <template #option="{ option }">
          <div class="flex items-center gap-2">
            <NamespaceTile :namespace="option" size="xs" lift />
            <span>{{ option.name }}</span>
          </div>
        </template>
        <template v-if="canManageNamespaces || canEditCurrent" #footer>
          <div class="flex border-t">
            <RouterLink
              v-if="canEditCurrent"
              :to="{
                name: 'namespace.edit',
                params: { slug: currentNamespaceObject.slug || currentNamespaceObject.namespaceID },
              }"
              class="flex-1 flex items-center justify-center gap-2 p-2 text-sm text-muted-color hover:text-primary transition-colors"
              data-testid="namespace-edit"
            >
              <i class="pi pi-pencil text-xs" aria-hidden="true" />
              {{ $t('sidebar.editNamespace') }}
            </RouterLink>
            <RouterLink
              v-if="canManageNamespaces"
              :to="{ name: 'namespace.list' }"
              class="flex-1 p-2 text-sm text-muted-color hover:text-primary transition-colors text-center"
            >
              {{ $t('sidebar.namespaceSelector.allNamespaces') }}
            </RouterLink>
          </div>
        </template>
      </CInputSelect>
      <label for="namespace-selector">{{ $t('sidebar.namespaceSelector.label') }}</label>
    </FloatLabel>
  </div>
</template>

<script setup>
import { components, useNamespaceStore } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import NamespaceTile from './NamespaceTile.vue'

const { CInputSelect } = components

const route = useRoute()
const router = useRouter()
const $Settings = inject('$Settings')
const namespaceStore = useNamespaceStore()

const enabledNamespaces = computed(() => {
  return namespaceStore.set.filter(ns => ns.enabled).sort((a, b) => a.name.localeCompare(b.name))
})

const selectOptions = computed(() => {
  const current = currentNamespaceObject.value
  if (current && !current.enabled) {
    return [current, ...enabledNamespaces.value]
  }
  return enabledNamespaces.value
})

const hideNamespaceList = computed(
  () => !!$Settings.get('compose.ui.sidebar', {}).hideNamespaceList,
)

const canManageNamespaces = computed(() => {
  const { hideNamespaceListLink } = $Settings.get('compose.ui.sidebar', {})
  if (hideNamespaceListLink) return false
  return namespaceStore.set.some(ns => ns.canManageNamespace)
})

const currentNamespaceSlug = computed(() => {
  return route.params.slug || null
})

const currentNamespaceObject = computed(() => {
  const urlPart = currentNamespaceSlug.value
  return namespaceStore.set.find(ns => ns.slug === urlPart || ns.namespaceID === urlPart) || null
})

const canEditCurrent = computed(() => !!currentNamespaceObject.value?.canUpdateNamespace)

const isAdminRoute = computed(() => {
  return route.name?.toString().includes('admin.')
})

function handleNamespaceChange(namespace) {
  const newSlug = namespace?.slug || namespace?.namespaceID

  if (newSlug && newSlug !== currentNamespaceSlug.value) {
    const routeName = isAdminRoute.value ? 'admin.modules' : 'pages'
    router.push({ name: routeName, params: { slug: newSlug } })
  }
}
</script>
