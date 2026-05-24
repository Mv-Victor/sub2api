<template>
  <!-- Chat feature guard: disabled state -->
  <div
    v-if="!chatEnabled"
    class="flex h-full flex-col items-center justify-center gap-4 text-center"
  >
    <svg xmlns="http://www.w3.org/2000/svg" class="h-14 w-14 text-gray-300 dark:text-dark-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1" d="M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-5l-5 5v-5z" />
    </svg>
    <h2 class="text-lg font-semibold text-gray-500 dark:text-dark-400">{{ t('chat.disabledTitle') }}</h2>
    <p class="max-w-md text-sm text-gray-400 dark:text-dark-500">{{ t('chat.disabledHint') }}</p>
  </div>

  <!-- Main chat layout -->
  <div v-else class="flex h-full overflow-hidden">
    <!-- Sidebar -->
    <ChatSidebar
      :sessions="sessions"
      :current-id="currentSession?.id ?? null"
      @new="handleNewSession"
      @select="handleSelectSession"
      @rename="handleRenameSession"
      @delete="handleDeleteSession"
    />

    <!-- Main area -->
    <div class="flex flex-1 flex-col overflow-hidden bg-white dark:bg-dark-900">
      <!-- Header: model + key selector -->
      <ChatHeader
        :session="currentSession"
        v-model:model="currentModel"
        v-model:api-key-id="currentApiKeyId"
        :api-keys="apiKeys"
        @clear="handleClearMessages"
      />

      <!-- Message list -->
      <ChatMessageList
        :messages="messages"
        :streaming-message="streamingMessage"
        :loading="messagesLoading"
      />

      <!-- No API key warning -->
      <div v-if="apiKeys.length === 0" class="border-t border-gray-200 bg-yellow-50 px-4 py-2 text-sm text-yellow-700 dark:border-dark-600 dark:bg-yellow-900/20 dark:text-yellow-400">
        {{ t('chat.noApiKey') }}
      </div>

      <!-- Input -->
      <ChatInput
        :streaming="chatStream.streaming.value"
        @send="handleSend"
        @image-gen="handleImageGen"
        @abort="chatStream.abort()"
      />
    </div>
  </div>

  <!-- Rename modal -->
  <div
    v-if="renameModal.open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
    @click.self="renameModal.open = false"
  >
    <div class="w-full max-w-sm rounded-xl bg-white p-6 shadow-xl dark:bg-dark-800">
      <h3 class="mb-3 text-base font-semibold text-gray-800 dark:text-gray-200">{{ t('chat.renameSession') }}</h3>
      <input
        v-model="renameModal.title"
        class="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm dark:border-dark-600 dark:bg-dark-700 dark:text-gray-200 focus:outline-none focus:ring-2 focus:ring-indigo-400"
        :placeholder="t('chat.newTitle')"
        @keydown.enter="confirmRename"
      />
      <div class="mt-4 flex justify-end gap-2">
        <button class="rounded-lg px-4 py-2 text-sm text-gray-500 hover:bg-gray-100 dark:hover:bg-dark-700" @click="renameModal.open = false">{{ t('common.cancel') }}</button>
        <button class="rounded-lg bg-indigo-500 px-4 py-2 text-sm text-white hover:bg-indigo-600" @click="confirmRename">{{ t('common.save') }}</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'

import ChatSidebar from '@/components/chat/ChatSidebar.vue'
import ChatHeader from '@/components/chat/ChatHeader.vue'
import ChatMessageList from '@/components/chat/ChatMessageList.vue'
import ChatInput from '@/components/chat/ChatInput.vue'

import { useChatStream, generateImages } from '@/composables/useChatStream'
import type { StreamMessage } from '@/composables/useChatStream'

import * as chatAPI from '@/api/chat'
import type { ChatSession, ChatMessage } from '@/api/chat'
import { keysAPI } from '@/api'
import type { ApiKey } from '@/types'

const { t } = useI18n()
const appStore = useAppStore()
const chatStream = useChatStream()

// ---------- Feature guard ----------
const chatEnabled = computed(() => appStore.cachedPublicSettings?.chat_enabled === true)

// ---------- API Keys ----------
const apiKeys = ref<ApiKey[]>([])
async function loadApiKeys() {
  try {
    // Fetch all keys (up to 200 — reasonable limit for a dropdown)
    const res = await keysAPI.list(1, 200, { status: 'active' })
    apiKeys.value = res.items ?? []
    // Auto-select first key
    if (!currentApiKeyId.value && apiKeys.value.length > 0) {
      currentApiKeyId.value = apiKeys.value[0].id
    }
  } catch {
    // ignore — not critical
  }
}

// ---------- Sessions ----------
const sessions = ref<ChatSession[]>([])
const currentSession = ref<ChatSession | null>(null)
const currentModel = ref('gpt-4o-mini')
const currentApiKeyId = ref<number | null>(null)

async function loadSessions() {
  try {
    sessions.value = await chatAPI.listSessions()
    // Auto-select most recent session
    if (sessions.value.length > 0 && !currentSession.value) {
      await handleSelectSession(sessions.value[0])
    }
  } catch {
    // ignore
  }
}

async function handleNewSession() {
  try {
    const session = await chatAPI.createSession({
      title: 'New Chat',
      model: currentModel.value,
      api_key_id: currentApiKeyId.value ?? undefined,
    })
    sessions.value.unshift(session)
    await handleSelectSession(session)
  } catch {
    appStore.showError('Failed to create session')
  }
}

async function handleSelectSession(session: ChatSession) {
  currentSession.value = session
  currentModel.value = session.model
  // Restore api_key_id from session if still valid
  if (session.api_key_id) {
    const found = apiKeys.value.find(k => k.id === session.api_key_id)
    if (found) currentApiKeyId.value = session.api_key_id
  }
  await loadMessages(session.id)
}

// ---------- Rename ----------
const renameModal = ref({ open: false, session: null as ChatSession | null, title: '' })

function handleRenameSession(session: ChatSession) {
  renameModal.value = { open: true, session, title: session.title }
}

async function confirmRename() {
  const { session, title } = renameModal.value
  if (!session || !title.trim()) return
  renameModal.value.open = false
  try {
    const updated = await chatAPI.updateSession(session.id, { title: title.trim() })
    const idx = sessions.value.findIndex(s => s.id === updated.id)
    if (idx !== -1) sessions.value[idx] = updated
    if (currentSession.value?.id === updated.id) currentSession.value = updated
  } catch {
    appStore.showError('Failed to rename session')
  }
}

// ---------- Delete ----------
async function handleDeleteSession(session: ChatSession) {
  if (!confirm(t('chat.deleteConfirm'))) return
  try {
    await chatAPI.deleteSession(session.id)
    sessions.value = sessions.value.filter(s => s.id !== session.id)
    if (currentSession.value?.id === session.id) {
      currentSession.value = null
      messages.value = []
      if (sessions.value.length > 0) await handleSelectSession(sessions.value[0])
    }
  } catch {
    appStore.showError('Failed to delete session')
  }
}

// ---------- Messages ----------
const messages = ref<ChatMessage[]>([])
const messagesLoading = ref(false)
/** In-progress streaming reply shown in the message list but not yet persisted */
const streamingMessage = ref<ChatMessage | null>(null)

async function loadMessages(sessionId: number) {
  messagesLoading.value = true
  try {
    messages.value = await chatAPI.listMessages(sessionId)
  } finally {
    messagesLoading.value = false
  }
}

async function handleClearMessages() {
  if (!currentSession.value) return
  try {
    await chatAPI.clearMessages(currentSession.value.id)
    messages.value = []
  } catch {
    appStore.showError('Failed to clear messages')
  }
}

// ---------- Send text chat ----------
/**
 * Ensure a session exists, creating one if needed.
 * Returns the active session, or null if creation fails.
 */
async function ensureSession(): Promise<ChatSession | null> {
  if (currentSession.value) return currentSession.value
  try {
    const session = await chatAPI.createSession({
      title: 'New Chat',
      model: currentModel.value,
      api_key_id: currentApiKeyId.value ?? undefined,
    })
    sessions.value.unshift(session)
    currentSession.value = session
    return session
  } catch {
    appStore.showError('Failed to create session')
    return null
  }
}

/** Resolve the key string for the currently selected API key ID. */
function resolveApiKeyString(): string | null {
  if (!currentApiKeyId.value) return null
  const key = apiKeys.value.find(k => k.id === currentApiKeyId.value)
  return key?.key ?? null
}

async function handleSend(text: string, images: string[]) {
  const apiKeyString = resolveApiKeyString()
  if (!apiKeyString) {
    appStore.showError(t('chat.noApiKey'))
    return
  }

  const session = await ensureSession()
  if (!session) return

  // Build the user message
  const userMsg: ChatMessage = {
    id: Date.now(), // temp id
    session_id: session.id,
    role: 'user',
    content: text,
    images: images.map(url => ({ type: 'input' as const, data_url: url })),
    created_at: new Date().toISOString(),
  }
  messages.value.push(userMsg)

  // Prepare streaming placeholder
  streamingMessage.value = {
    id: Date.now() + 1,
    session_id: session.id,
    role: 'assistant',
    content: '',
    images: [],
    created_at: new Date().toISOString(),
  }

  // Build OpenAI messages array from full history
  const openaiMessages: StreamMessage[] = buildOpenAIMessages(messages.value, currentModel.value)

  // Stream from /v1/chat/completions
  const result = await chatStream.send({
    apiKey: apiKeyString,
    model: currentModel.value,
    messages: openaiMessages,
    onChunk: (chunk) => {
      if (streamingMessage.value) {
        streamingMessage.value.content += chunk
      }
    },
  })

  // Finalize streaming message
  if (streamingMessage.value) {
    streamingMessage.value.content = result.text
  }

  if (result.error) {
    appStore.showError(t('chat.streamError') + result.error)
  }

  // Build the assistant ChatMessage object
  const assistantMsg: ChatMessage = {
    id: Date.now() + 2,
    session_id: session.id,
    role: 'assistant',
    content: result.text,
    images: [],
    model: result.model ?? currentModel.value,
    prompt_tokens: result.promptTokens,
    completion_tokens: result.completionTokens,
    created_at: new Date().toISOString(),
  }

  // Persist both messages
  try {
    await chatAPI.appendMessages(session.id, [
      {
        role: userMsg.role,
        content: userMsg.content,
        images: userMsg.images,
      },
      {
        role: assistantMsg.role,
        content: assistantMsg.content,
        model: assistantMsg.model,
        prompt_tokens: assistantMsg.prompt_tokens,
        completion_tokens: assistantMsg.completion_tokens,
      },
    ])
  } catch {
    // Non-critical: message was shown to user, just couldn't persist
  }

  // Commit to rendered list
  streamingMessage.value = null
  messages.value.push(assistantMsg)

  // Rename session after first exchange if still default title
  if (session.title === 'New Chat' && text.trim()) {
    const newTitle = text.trim().slice(0, 40)
    try {
      const updated = await chatAPI.updateSession(session.id, { title: newTitle })
      const idx = sessions.value.findIndex(s => s.id === updated.id)
      if (idx !== -1) sessions.value[idx] = updated
      currentSession.value = updated
    } catch {
      // ignore
    }
  }

  // Save last used model & key to session
  try {
    await chatAPI.updateSession(session.id, {
      model: currentModel.value,
      api_key_id: currentApiKeyId.value,
    })
  } catch {
    // ignore
  }
}

// ---------- Image generation ----------
async function handleImageGen(prompt: string) {
  const apiKeyString = resolveApiKeyString()
  if (!apiKeyString) {
    appStore.showError(t('chat.noApiKey'))
    return
  }

  const session = await ensureSession()
  if (!session) return

  // Add user prompt message
  const userMsg: ChatMessage = {
    id: Date.now(),
    session_id: session.id,
    role: 'user',
    content: prompt,
    images: [],
    created_at: new Date().toISOString(),
  }
  messages.value.push(userMsg)

  // Show "generating" placeholder
  streamingMessage.value = {
    id: Date.now() + 1,
    session_id: session.id,
    role: 'assistant',
    content: '🎨 Generating image…',
    images: [],
    created_at: new Date().toISOString(),
  }

  const result = await generateImages({
    apiKey: apiKeyString,
    model: 'gpt-image-2',
    prompt,
    n: 1,
  })

  streamingMessage.value = null

  if (result.error || result.images.length === 0) {
    appStore.showError(t('chat.imageFetchError') + (result.error ?? 'No images returned'))
    return
  }

  // Convert generated image to data_url or use url
  const imgRefs = result.images.map(img => ({
    type: 'output' as const,
    url: img.url,
    data_url: img.b64_json ? `data:image/png;base64,${img.b64_json}` : undefined,
  }))

  const assistantMsg: ChatMessage = {
    id: Date.now() + 2,
    session_id: session.id,
    role: 'assistant',
    content: '',
    images: imgRefs,
    model: 'gpt-image-2',
    created_at: new Date().toISOString(),
  }

  // Persist
  try {
    await chatAPI.appendMessages(session.id, [
      { role: userMsg.role, content: userMsg.content },
      { role: assistantMsg.role, content: assistantMsg.content, images: assistantMsg.images },
    ])
  } catch {
    // ignore
  }

  messages.value.push(assistantMsg)
}

// ---------- OpenAI message builder ----------
/**
 * Converts stored ChatMessages into OpenAI-format messages.
 * User messages with images use the vision content array format.
 */
function buildOpenAIMessages(msgs: ChatMessage[], _model: string): StreamMessage[] {
  return msgs.map(msg => {
    if (msg.role !== 'user' || !msg.images || msg.images.length === 0) {
      return { role: msg.role, content: msg.content } as StreamMessage
    }

    // Vision message
    const parts: StreamMessage['content'] = []
    if (msg.content) {
      parts.push({ type: 'text', text: msg.content })
    }
    for (const img of msg.images) {
      const url = img.data_url || img.url || ''
      parts.push({ type: 'image_url', image_url: { url } })
    }
    return { role: 'user', content: parts } as StreamMessage
  })
}

// ---------- Sync model/key changes to session ----------
watch([currentModel, currentApiKeyId], async ([model, keyId]) => {
  if (!currentSession.value) return
  try {
    const updated = await chatAPI.updateSession(currentSession.value.id, {
      model,
      api_key_id: keyId,
    })
    const idx = sessions.value.findIndex(s => s.id === updated.id)
    if (idx !== -1) sessions.value[idx] = updated
    currentSession.value = updated
  } catch {
    // ignore
  }
})

// ---------- Bootstrap ----------
onMounted(async () => {
  await loadApiKeys()
  if (chatEnabled.value) {
    await loadSessions()
  }
})

// Re-load if feature gets enabled mid-session
watch(chatEnabled, (enabled) => {
  if (enabled && sessions.value.length === 0) {
    loadApiKeys()
    loadSessions()
  }
})
</script>
