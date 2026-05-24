<template>
  <!-- Chat Sidebar: session list + new chat button -->
  <div class="flex h-full w-64 flex-col border-r border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-800">
    <!-- Header -->
    <div class="flex items-center justify-between px-4 py-3 border-b border-gray-200 dark:border-dark-600">
      <span class="font-semibold text-gray-700 dark:text-gray-200">{{ t('chat.sessions') }}</span>
      <button
        @click="$emit('new')"
        class="rounded-md p-1.5 text-gray-500 hover:bg-gray-200 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-700 dark:hover:text-gray-200 transition-colors"
        :title="t('chat.newChat')"
      >
        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
      </button>
    </div>

    <!-- Session list -->
    <div class="flex-1 overflow-y-auto py-2">
      <div
        v-for="session in sessions"
        :key="session.id"
        @click="$emit('select', session)"
        class="group relative mx-2 mb-1 flex cursor-pointer items-center gap-2 rounded-lg px-3 py-2 transition-colors"
        :class="
          currentId === session.id
            ? 'bg-indigo-100 text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300'
            : 'text-gray-700 hover:bg-gray-200 dark:text-gray-300 dark:hover:bg-dark-700'
        "
      >
        <!-- Pin indicator -->
        <svg v-if="session.pinned" xmlns="http://www.w3.org/2000/svg" class="h-3 w-3 flex-shrink-0 text-indigo-400" viewBox="0 0 20 20" fill="currentColor">
          <path d="M10 1l2.598 6.364H19l-5.299 3.853 2.023 6.219L10 13.582l-5.724 3.854 2.023-6.22L1 7.364h6.402z"/>
        </svg>

        <!-- Title -->
        <span class="flex-1 truncate text-sm leading-tight">{{ session.title }}</span>

        <!-- Actions (visible on hover) -->
        <div class="hidden group-hover:flex items-center gap-0.5 flex-shrink-0">
          <button
            @click.stop="$emit('rename', session)"
            class="rounded p-0.5 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200"
            :title="t('common.rename')"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
            </svg>
          </button>
          <button
            @click.stop="$emit('delete', session)"
            class="rounded p-0.5 text-gray-400 hover:text-red-500"
            :title="t('common.delete')"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
            </svg>
          </button>
        </div>
      </div>

      <div v-if="sessions.length === 0" class="px-4 py-6 text-center text-sm text-gray-400 dark:text-dark-500">
        {{ t('chat.noSessions') }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ChatSession } from '@/api/chat'

defineProps<{
  sessions: ChatSession[]
  currentId?: number | null
}>()

defineEmits<{
  new: []
  select: [session: ChatSession]
  rename: [session: ChatSession]
  delete: [session: ChatSession]
}>()

const { t } = useI18n()
</script>
