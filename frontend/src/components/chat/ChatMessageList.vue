<template>
  <!-- Scrollable message list -->
  <div ref="containerRef" class="flex-1 overflow-y-auto scroll-smooth">
    <!-- Empty state -->
    <div v-if="messages.length === 0 && !streamingMessage" class="flex h-full flex-col items-center justify-center gap-3 text-gray-400 dark:text-dark-500">
      <svg xmlns="http://www.w3.org/2000/svg" class="h-12 w-12 opacity-30" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1" d="M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-5l-5 5v-5z" />
      </svg>
      <span class="text-sm">{{ t('chat.emptyHint') }}</span>
    </div>

    <!-- Messages -->
    <template v-else>
      <ChatMessageItem
        v-for="msg in messages"
        :key="msg.id"
        :message="msg"
      />

      <!-- Streaming assistant reply (not yet persisted) -->
      <ChatMessageItem
        v-if="streamingMessage"
        :message="streamingMessage"
        :streaming="true"
      />
    </template>

    <!-- Loading spinner -->
    <div v-if="loading" class="flex justify-center py-4">
      <div class="h-5 w-5 animate-spin rounded-full border-2 border-indigo-400 border-t-transparent" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import ChatMessageItem from './ChatMessage.vue'
import type { ChatMessage } from '@/api/chat'

const props = defineProps<{
  messages: ChatMessage[]
  streamingMessage?: ChatMessage | null
  loading?: boolean
}>()

const { t } = useI18n()
const containerRef = ref<HTMLElement | null>(null)

function scrollToBottom(force = false) {
  const el = containerRef.value
  if (!el) return
  const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 80
  if (force || atBottom) {
    nextTick(() => { el.scrollTop = el.scrollHeight })
  }
}

watch(() => props.messages.length, () => scrollToBottom())
watch(() => props.streamingMessage?.content, () => scrollToBottom())
</script>
