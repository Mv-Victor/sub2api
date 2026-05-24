<template>
  <!-- Chat header: title, model selector, API key selector -->
  <div class="flex items-center gap-3 border-b border-gray-200 bg-white px-4 py-2.5 dark:border-dark-600 dark:bg-dark-900">
    <!-- Title -->
    <span class="min-w-0 flex-1 truncate font-medium text-gray-800 dark:text-gray-200">
      {{ session?.title ?? t('chat.newChat') }}
    </span>

    <!-- Model selector -->
    <select
      v-model="localModel"
      class="rounded-md border border-gray-200 bg-white px-2 py-1 text-xs text-gray-700 shadow-sm dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300 focus:outline-none focus:ring-1 focus:ring-indigo-400"
      :title="t('chat.model')"
    >
      <option v-for="m in models" :key="m" :value="m">{{ m }}</option>
    </select>

    <!-- API Key selector -->
    <select
      v-model="localApiKeyId"
      class="max-w-[180px] rounded-md border border-gray-200 bg-white px-2 py-1 text-xs text-gray-700 shadow-sm dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300 focus:outline-none focus:ring-1 focus:ring-indigo-400"
      :title="t('chat.apiKey')"
    >
      <option :value="null" disabled>{{ t('chat.selectKey') }}</option>
      <option v-for="key in apiKeys" :key="key.id" :value="key.id">
        {{ key.name || key.key?.slice(0, 16) + '…' }}
      </option>
    </select>

    <!-- Clear button -->
    <button
      v-if="session"
      @click="$emit('clear')"
      class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-red-500 dark:hover:bg-dark-700 transition-colors"
      :title="t('chat.clearMessages')"
    >
      <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
      </svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatSession } from '@/api/chat'
import type { ApiKey } from '@/types'

const props = defineProps<{
  session?: ChatSession | null
  model: string
  apiKeyId?: number | null
  apiKeys: ApiKey[]
}>()

const emit = defineEmits<{
  'update:model': [value: string]
  'update:apiKeyId': [value: number | null]
  clear: []
}>()

const { t } = useI18n()

const COMMON_MODELS = [
  'gpt-4o',
  'gpt-4o-mini',
  'gpt-4-turbo',
  'claude-opus-4-5',
  'claude-sonnet-4-5',
  'claude-3-5-haiku-latest',
  'o1',
  'o3-mini',
  'gpt-image-2',
]

// Include the session's model if not in the preset list
const models = computed(() => {
  const preset = new Set(COMMON_MODELS)
  const extra = props.session?.model && !preset.has(props.session.model)
    ? [props.session.model]
    : []
  return [...extra, ...COMMON_MODELS]
})

const localModel = computed({
  get: () => props.model,
  set: (v) => emit('update:model', v),
})

const localApiKeyId = computed({
  get: () => props.apiKeyId ?? null,
  set: (v) => emit('update:apiKeyId', v),
})
</script>
