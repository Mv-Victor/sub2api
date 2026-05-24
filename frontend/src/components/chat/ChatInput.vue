<template>
  <!-- Chat input bar -->
  <div class="border-t border-gray-200 bg-white px-4 pt-3 pb-4 dark:border-dark-600 dark:bg-dark-900">
    <!-- Image preview strip -->
    <div v-if="attachedImages.length" class="mb-2 flex flex-wrap gap-2">
      <div
        v-for="(img, i) in attachedImages"
        :key="i"
        class="group relative h-16 w-16"
      >
        <img :src="img" class="h-full w-full rounded-lg object-cover border border-gray-200 dark:border-dark-600" />
        <button
          @click="removeImage(i)"
          class="absolute -right-1 -top-1 hidden h-4 w-4 items-center justify-center rounded-full bg-red-500 text-white group-hover:flex text-xs leading-none"
        >✕</button>
      </div>
    </div>

    <!-- Text area + controls row -->
    <div class="flex items-end gap-2">
      <!-- Image attach -->
      <label
        class="flex-shrink-0 cursor-pointer rounded-lg p-2 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700 transition-colors"
        :title="t('chat.attachImage')"
      >
        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
        </svg>
        <input
          ref="fileInputRef"
          type="file"
          accept="image/*"
          multiple
          class="hidden"
          @change="handleFileChange"
        />
      </label>

      <!-- Image generation trigger -->
      <button
        @click="handleImageGen"
        :disabled="streaming"
        class="flex-shrink-0 rounded-lg p-2 text-gray-400 hover:bg-gray-100 hover:text-purple-500 dark:hover:bg-dark-700 transition-colors disabled:opacity-40"
        :title="t('chat.generateImage')"
      >
        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
        </svg>
      </button>

      <!-- Textarea -->
      <textarea
        ref="textareaRef"
        v-model="inputText"
        :placeholder="t('chat.inputPlaceholder')"
        :disabled="streaming"
        rows="1"
        class="flex-1 resize-none overflow-hidden rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-800 outline-none focus:border-indigo-400 focus:ring-1 focus:ring-indigo-400 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200 disabled:opacity-50"
        style="max-height: 160px"
        @keydown.enter.exact.prevent="handleSubmit"
        @keydown.enter.shift.exact.prevent="inputText += '\n'"
        @input="autoResize"
      />

      <!-- Send / Stop -->
      <button
        v-if="!streaming"
        :disabled="!canSend"
        @click="handleSubmit"
        class="flex-shrink-0 rounded-xl bg-indigo-500 px-3 py-2 text-white hover:bg-indigo-600 disabled:opacity-40 transition-colors"
        :title="t('chat.send')"
      >
        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
        </svg>
      </button>
      <button
        v-else
        @click="$emit('abort')"
        class="flex-shrink-0 rounded-xl bg-red-500 px-3 py-2 text-white hover:bg-red-600 transition-colors"
        :title="t('chat.stop')"
      >
        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
        </svg>
      </button>
    </div>

    <p class="mt-1 text-right text-xs text-gray-400 dark:text-dark-500">
      {{ t('chat.enterHint') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { fileToDataUrl } from '@/composables/useChatStream'

const props = defineProps<{
  streaming: boolean
}>()

const emit = defineEmits<{
  send: [text: string, images: string[]]
  imageGen: [prompt: string]
  abort: []
}>()

const { t } = useI18n()
const inputText = ref('')
const attachedImages = ref<string[]>([])
const textareaRef = ref<HTMLTextAreaElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)

const canSend = computed(
  () => (inputText.value.trim() || attachedImages.value.length) && !props.streaming
)

async function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  if (!input.files) return
  for (const file of Array.from(input.files)) {
    try {
      const dataUrl = await fileToDataUrl(file)
      attachedImages.value.push(dataUrl)
    } catch (e) {
      alert((e as Error).message)
    }
  }
  // Reset input so re-selecting the same file fires change again
  if (fileInputRef.value) fileInputRef.value.value = ''
}

function removeImage(i: number) {
  attachedImages.value.splice(i, 1)
}

function autoResize() {
  const el = textareaRef.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = Math.min(el.scrollHeight, 160) + 'px'
}

function handleSubmit() {
  if (!canSend.value) return
  const text = inputText.value.trim()
  const imgs = [...attachedImages.value]
  inputText.value = ''
  attachedImages.value = []
  nextTick(() => {
    if (textareaRef.value) {
      textareaRef.value.style.height = 'auto'
    }
  })
  emit('send', text, imgs)
}

function handleImageGen() {
  const prompt = inputText.value.trim()
  if (!prompt || props.streaming) return
  inputText.value = ''
  emit('imageGen', prompt)
}
</script>
