<template>
  <!-- The person's conversations; a pick opens in the page's column -->
  <div class="flex h-full min-h-0 flex-col" data-test-id="messaging-list">
    <CMessagingRooms />
  </div>
</template>

<script setup>
import { CMessagingRooms } from '@planetcrust/human-vue'
</script>
