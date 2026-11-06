<template>
  <div class="flex flex-col h-full py-4 gap-7 my-3 md:mt-7">
    <div class="flex flex-col justify-center items-center mx-4 gap-4">
      <img v-if="logoUrl" :src="logoUrl" class="px-4 max-h-lg max-w-xl w-auto mb-6" alt="Logo" />

      <CInputSearch
        v-model="query"
        :placeholder="$t('one.apps.search')"
        class="w-full max-w-2xl mx-auto"
      />
    </div>

    <CViewContainer scroll width="list">
      <CAppList
        variant="grid"
        :describe="app => appDescription(app, $t)"
        :query="query"
        :no-apps-text="$t('one.apps.empty')"
        :no-results-text="$t('one.apps.noResults')"
        :labels="{
          tileMenu: $t('navigation.appList.tileMenu'),
          setHome: $t('navigation.appList.setHome'),
          clearHome: $t('navigation.appList.clearHome'),
          homeSet: $t('navigation.appList.homeSet', { app: '{app}' }),
          homeSetTitle: $t('navigation.appList.homeSetTitle'),
          homeClearedTitle: $t('navigation.appList.homeClearedTitle'),
          homeErrorTitle: $t('navigation.appList.homeErrorTitle'),
          homeCleared: $t('navigation.appList.homeCleared', { app: '{app}' }),
          homeOwn: $t('navigation.appList.homeOwn'),
          homeGlobal: $t('navigation.appList.homeGlobal'),
        }"
      />
    </CViewContainer>
  </div>
</template>

<script setup>
import { components, useBrandLogo } from '@planetcrust/human-vue'
import { ref } from 'vue'
import { appDescription } from '@/sections/home/builtinApps'

const { CInputSearch, CAppList, CViewContainer } = components

const query = ref('')

const logoUrl = useBrandLogo('main')
</script>
