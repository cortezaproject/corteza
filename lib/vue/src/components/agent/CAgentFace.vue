<template>
  <CIconTile
    v-if="shipped"
    tile="bare"
    :size="size"
    class="overflow-hidden border border-[#EADFD8]"
    :class="round && '!rounded-full'"
    data-agent-face="logo"
  >
    <img :src="ASSISTANT_LOGO_URL" alt="" class="h-full w-full" />
  </CIconTile>
  <CIconTile
    v-else
    :icon="icon || kind.icon"
    :hue="isHue(color) ? color : kind.hue"
    tile="soft"
    :size="size"
    :class="round && '!rounded-full'"
    :data-agent-face="icon ? 'own' : 'kind'"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { isHue } from '../../utils/hues'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import CIconTile from '../card/CIconTile.vue'
import { ASSISTANT_LOGO_URL, isShippedFace } from './agentFace'

// The tile that stands for an agent where it speaks: the shipped @Human
// Assistant wears the @ logo, another agent its own icon in its own colour,
// and an agent that picked neither the agent kind's sparkle. Square, save
// `round` where it sits among people's round faces, as in Messaging.
defineOptions({ name: 'CAgentFace' })

const props = withDefaults(
  defineProps<{
    system?: string
    icon?: string
    color?: string
    size?: 'xs' | 'sm' | 'md'
    round?: boolean
  }>(),
  { system: '', icon: '', color: '', size: 'sm', round: false },
)

const kind = RESOURCE_KINDS['system:agent']
const shipped = computed(() => isShippedFace({ system: props.system }))
</script>
