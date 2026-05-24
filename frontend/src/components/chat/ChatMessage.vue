<template>
  <!-- Single chat message bubble -->
  <div
    class="group flex w-full gap-3 px-4 py-3"
    :class="isUser ? 'flex-row-reverse' : 'flex-row'"
  >
    <!-- Avatar -->
    <div
      class="flex h-7 w-7 flex-shrink-0 items-center justify-center rounded-full text-xs font-bold"
      :class="isUser
        ? 'bg-indigo-500 text-white'
        : 'bg-gray-200 text-gray-600 dark:bg-dark-600 dark:text-gray-300'"
    >
      {{ isUser ? 'U' : 'AI' }}
    </div>

    <!-- Content -->
    <div class="flex max-w-[80%] flex-col gap-1" :class="isUser ? 'items-end' : 'items-start'">
      <!-- Images (input or output) -->
      <div v-if="message.images && message.images.length" class="flex flex-wrap gap-2">
        <img
          v-for="(img, i) in message.images"
          :key="i"
          :src="img.data_url || img.url"
          class="max-h-48 max-w-xs rounded-lg object-contain cursor-zoom-in border border-gray-200 dark:border-dark-600"
          @click="lightboxSrc = img.data_url || img.url || ''"
          alt=""
        />
      </div>

      <!-- Text content -->
      <div
        v-if="message.content"
        class="rounded-2xl px-3 py-2 text-sm leading-relaxed"
        :class="isUser
          ? 'bg-indigo-500 text-white'
          : 'bg-gray-100 text-gray-800 dark:bg-dark-700 dark:text-gray-200'"
      >
        <!-- Render markdown for assistant, plain text for user -->
        <div
          v-if="!isUser"
          class="prose prose-sm max-w-none dark:prose-invert prose-pre:overflow-x-auto"
          v-html="renderedContent"
        />
        <span v-else class="whitespace-pre-wrap">{{ message.content }}</span>
      </div>

      <!-- Streaming cursor -->
      <div v-if="streaming && !isUser" class="mt-1 ml-2">
        <span class="inline-block h-3.5 w-0.5 animate-pulse bg-indigo-400" />
      </div>

      <!-- Metadata (tokens, model) -->
      <div
        v-if="!isUser && (message.model || message.prompt_tokens)"
        class="text-xs text-gray-400 dark:text-dark-500"
      >
        <span v-if="message.model">{{ message.model }}</span>
        <span v-if="message.prompt_tokens" class="ml-1">
          · {{ message.prompt_tokens }}↑ {{ message.completion_tokens }}↓
        </span>
      </div>
    </div>
  </div>

  <!-- Lightbox overlay -->
  <Teleport to="body">
    <div
      v-if="lightboxSrc"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/80"
      @click="lightboxSrc = ''"
    >
      <img :src="lightboxSrc" class="max-h-[90vh] max-w-[90vw] object-contain rounded-lg" />
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { marked } from 'marked'
import type { ChatMessage } from '@/api/chat'

const props = defineProps<{
  message: ChatMessage
  streaming?: boolean
}>()

const lightboxSrc = ref('')

const isUser = computed(() => props.message.role === 'user')

const renderedContent = computed(() => {
  try {
    return marked.parse(props.message.content, { async: false }) as string
  } catch {
    return props.message.content
  }
})
</script>
