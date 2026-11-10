<template>
  <CDialog
    :visible="visible"
    :title="$t('general.webcam.title')"
    size="md"
    @update:visible="v => !v && close()"
    @hide="release"
  >
    <div class="flex flex-col gap-3">
      <p v-if="failed" class="m-0 text-red-500 text-sm" data-test-id="webcam-error">
        {{ $t('general.webcam.errors.camera') }}
      </p>
      <div
        v-else
        class="relative w-full h-[50vh] max-h-[28rem] bg-surface-900 rounded overflow-hidden"
      >
        <video
          ref="videoRef"
          class="w-full h-full object-contain"
          autoplay
          playsinline
          muted
          data-test-id="webcam-video"
        />
        <Button
          v-if="cameras.length > 1"
          icon="pi pi-sync"
          :label="$t('general.webcam.buttons.switch')"
          size="small"
          severity="secondary"
          class="!absolute top-2 right-2"
          data-test-id="webcam-switch"
          @click="switchCamera"
        />
      </div>

      <div v-if="shots.length" class="flex flex-wrap gap-2" data-test-id="webcam-shots">
        <div v-for="shot in shots" :key="shot.id" class="relative">
          <img :src="shot.url" :alt="shot.file.name" class="h-16 w-20 object-cover rounded" />
          <button
            type="button"
            class="absolute -top-2 -right-2 h-5 w-5 rounded-full bg-surface-0 dark:bg-surface-800 border border-surface text-muted-color hover:text-red-500 flex items-center justify-center"
            :aria-label="$t('general.webcam.buttons.remove')"
            @click="removeShot(shot.id)"
          >
            <i class="pi pi-times text-[10px]" />
          </button>
        </div>
      </div>
    </div>

    <template #footer>
      <span class="mr-auto text-sm text-muted-color">
        {{ shots.length ? $t('general.webcam.count', { count: shots.length }, shots.length) : '' }}
      </span>
      <Button
        :label="$t('general.webcam.buttons.cancel')"
        severity="secondary"
        text
        size="small"
        @click="close"
      />
      <Button
        :label="$t('general.webcam.buttons.capture')"
        icon="pi pi-camera"
        severity="secondary"
        size="small"
        :disabled="!ready"
        data-test-id="webcam-capture"
        @click="capture"
      />
      <Button
        :label="$t('general.webcam.buttons.add', { count: shots.length }, shots.length || 1)"
        size="small"
        :disabled="!shots.length"
        data-test-id="webcam-add"
        @click="add"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { cameraConstraints, frameToFile, stopStream } from './capture'

// A camera dialog: live preview, Capture adds a thumbnail that can be dropped,
// Add hands the kept photos over. A single-photo dialog keeps only the latest shot.
defineOptions({ name: 'CWebcamDialog' })

const props = defineProps({
  visible: { type: Boolean, default: false },
  multiple: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'add'])

const videoRef = ref(null)
const stream = ref(null)
const ready = ref(false)
const failed = ref(false)
const cameras = ref([])
const cameraIndex = ref(-1)
const shots = ref([])
let nextId = 0

async function start(deviceId) {
  stopStream(stream.value)
  ready.value = false
  failed.value = false
  try {
    const s = await navigator.mediaDevices.getUserMedia(cameraConstraints(deviceId))
    if (!props.visible) return stopStream(s)
    stream.value = s
    await nextTick()
    if (videoRef.value) videoRef.value.srcObject = s
    ready.value = true
    await listCameras()
  } catch {
    failed.value = true
  }
}

// Device labels and ids are only complete once a camera has been granted.
async function listCameras() {
  try {
    const devices = await navigator.mediaDevices.enumerateDevices()
    cameras.value = devices.filter(d => d.kind === 'videoinput')
    const current = stream.value?.getVideoTracks?.()[0]?.getSettings?.().deviceId
    cameraIndex.value = cameras.value.findIndex(c => c.deviceId === current)
  } catch {
    cameras.value = []
  }
}

function switchCamera() {
  if (cameras.value.length < 2) return
  const next = (cameraIndex.value + 1) % cameras.value.length
  cameraIndex.value = next
  start(cameras.value[next].deviceId)
}

async function capture() {
  if (!ready.value || !videoRef.value) return
  const file = await frameToFile(videoRef.value)
  const shot = { id: nextId++, file, url: URL.createObjectURL(file) }
  if (!props.multiple) clearShots()
  shots.value.push(shot)
}

function removeShot(id) {
  const i = shots.value.findIndex(s => s.id === id)
  if (i === -1) return
  URL.revokeObjectURL(shots.value[i].url)
  shots.value.splice(i, 1)
}

function clearShots() {
  shots.value.forEach(s => URL.revokeObjectURL(s.url))
  shots.value = []
}

function add() {
  if (!shots.value.length) return
  emit(
    'add',
    shots.value.map(s => s.file),
  )
  close()
}

function close() {
  emit('update:visible', false)
}

function release() {
  stopStream(stream.value)
  stream.value = null
  ready.value = false
  clearShots()
}

watch(
  () => props.visible,
  open => (open ? start() : release()),
  { immediate: true },
)

onBeforeUnmount(release)
</script>
