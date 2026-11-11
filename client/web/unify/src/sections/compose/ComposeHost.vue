<template>
  <!-- Compose section layout: wraps all compose routes and mounts the
       compose-only overlays while the section is active. The shared
       user/record/namespace/module stores are provided + preloaded by the
       shell, so they're not handled here. -->
  <RouterView />

  <CTranslatorDialog />
</template>

<script setup>
import CTranslatorDialog from '@/sections/compose/components/Translator/CTranslatorDialog.vue'
import { RouterView } from 'vue-router'
</script>
