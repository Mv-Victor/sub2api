/**
 * Chat sessions and messages API
 * Handles CRUD for chat sessions and message history stored in the backend DB.
 * NOTE: AI inference (chat completions, image generation) is done directly by
 * the frontend via fetch() with the user's API key — these endpoints only
 * persist conversation history.
 */

import { apiClient } from './client'

// ---------- Types ----------

export interface ChatImageRef {
  type: 'input' | 'output'
  url?: string
  data_url?: string
}

export interface ChatSession {
  id: number
  user_id: number
  title: string
  model: string
  api_key_id?: number | null
  pinned: boolean
  created_at: string
  updated_at: string
}

export interface ChatMessage {
  id: number
  session_id: number
  role: 'user' | 'assistant' | 'system'
  content: string
  images: ChatImageRef[]
  model?: string
  prompt_tokens?: number
  completion_tokens?: number
  created_at: string
}

export interface CreateSessionRequest {
  title?: string
  model?: string
  api_key_id?: number | null
}

export interface UpdateSessionRequest {
  title?: string
  model?: string
  api_key_id?: number | null
  pinned?: boolean
}

export interface AppendMessagesRequest {
  messages: Array<{
    role: 'user' | 'assistant' | 'system'
    content: string
    images?: ChatImageRef[]
    model?: string
    prompt_tokens?: number
    completion_tokens?: number
  }>
}

// ---------- Session endpoints ----------

/**
 * List all sessions for the current user.
 */
export async function listSessions(): Promise<ChatSession[]> {
  const { data } = await apiClient.get<ChatSession[]>('/user/chat/sessions')
  return data
}

/**
 * Create a new chat session.
 */
export async function createSession(req: CreateSessionRequest = {}): Promise<ChatSession> {
  const { data } = await apiClient.post<ChatSession>('/user/chat/sessions', req)
  return data
}

/**
 * Update session metadata (title, model, api_key_id, pinned).
 */
export async function updateSession(id: number, req: UpdateSessionRequest): Promise<ChatSession> {
  const { data } = await apiClient.patch<ChatSession>(`/user/chat/sessions/${id}`, req)
  return data
}

/**
 * Delete a session and all its messages.
 */
export async function deleteSession(id: number): Promise<void> {
  await apiClient.delete(`/user/chat/sessions/${id}`)
}

// ---------- Message endpoints ----------

/**
 * List messages in a session (at most 200).
 */
export async function listMessages(sessionId: number): Promise<ChatMessage[]> {
  const { data } = await apiClient.get<ChatMessage[]>(`/user/chat/sessions/${sessionId}/messages`)
  return data
}

/**
 * Append a batch of messages to a session.
 * Called after a complete AI round-trip to persist the exchange.
 */
export async function appendMessages(
  sessionId: number,
  messages: AppendMessagesRequest['messages']
): Promise<void> {
  await apiClient.post(`/user/chat/sessions/${sessionId}/messages`, { messages })
}

/**
 * Clear all messages in a session.
 */
export async function clearMessages(sessionId: number): Promise<void> {
  await apiClient.delete(`/user/chat/sessions/${sessionId}/messages`)
}
