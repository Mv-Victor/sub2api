/**
 * useChatStream — composable that wraps the /v1/chat/completions SSE stream.
 *
 * The frontend sends messages DIRECTLY to /v1/chat/completions using the
 * user's selected API key.  After the stream ends, the caller is responsible
 * for persisting the exchange to the backend via chatAPI.appendMessages().
 *
 * Usage:
 *   const { streaming, text, error, send, abort } = useChatStream()
 *   await send({ apiKey, model, messages, onChunk })
 */

import { ref } from 'vue'

/** A single message in OpenAI format (text-only or vision). */
export interface StreamMessage {
  role: 'user' | 'assistant' | 'system'
  content:
    | string
    | Array<
        | { type: 'text'; text: string }
        | { type: 'image_url'; image_url: { url: string } }
      >
}

export interface SendOptions {
  /** User's API key value (the key string, e.g. "sk-...") */
  apiKey: string
  /** Model identifier, e.g. "gpt-4o" or "claude-opus-4-5" */
  model: string
  /** Full message history to send */
  messages: StreamMessage[]
  /** Called on each incremental text chunk from the stream */
  onChunk?: (chunk: string) => void
}

export interface StreamResult {
  /** Accumulated assistant reply text */
  text: string
  /** Model reported in the first chunk (may differ from requested) */
  model?: string
  promptTokens?: number
  completionTokens?: number
  /** Error if the request failed */
  error?: string
}

export function useChatStream() {
  const streaming = ref(false)
  const text = ref('')
  const error = ref<string | null>(null)
  let abortController: AbortController | null = null

  /** Abort an in-progress stream. */
  function abort() {
    abortController?.abort()
    streaming.value = false
  }

  /**
   * Send messages to /v1/chat/completions with stream=true.
   * Returns a StreamResult with the complete assistant reply.
   */
  async function send(opts: SendOptions): Promise<StreamResult> {
    abort() // cancel any previous stream

    streaming.value = true
    error.value = null
    text.value = ''

    abortController = new AbortController()

    const result: StreamResult = { text: '' }

    try {
      const baseUrl = (import.meta.env.VITE_API_GATEWAY_URL as string) || ''
      const response = await fetch(`${baseUrl}/v1/chat/completions`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${opts.apiKey}`,
        },
        body: JSON.stringify({
          model: opts.model,
          messages: opts.messages,
          stream: true,
        }),
        signal: abortController.signal,
      })

      if (!response.ok) {
        let errMsg = `HTTP ${response.status}`
        try {
          const body = await response.json()
          errMsg = body?.error?.message || body?.message || errMsg
        } catch {
          // ignore parse error
        }
        throw new Error(errMsg)
      }

      const reader = response.body?.getReader()
      if (!reader) throw new Error('No response body')

      const decoder = new TextDecoder()
      let buffer = ''

      // eslint-disable-next-line no-constant-condition
      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() ?? ''

        for (const line of lines) {
          const trimmed = line.trim()
          if (!trimmed || trimmed === ':') continue

          if (trimmed.startsWith('data: ')) {
            const payload = trimmed.slice(6)
            if (payload === '[DONE]') break

            try {
              const parsed = JSON.parse(payload)
              // Extract model name from first chunk
              if (!result.model && parsed.model) result.model = parsed.model

              // Usage info (last chunk)
              if (parsed.usage) {
                result.promptTokens = parsed.usage.prompt_tokens
                result.completionTokens = parsed.usage.completion_tokens
              }

              const delta = parsed.choices?.[0]?.delta?.content
              if (delta) {
                text.value += delta
                result.text += delta
                opts.onChunk?.(delta)
              }
            } catch {
              // skip malformed JSON lines
            }
          }
        }
      }
    } catch (e: unknown) {
      if ((e as Error).name === 'AbortError') {
        // user aborted — not an error
        result.text = text.value
      } else {
        const msg = e instanceof Error ? e.message : String(e)
        error.value = msg
        result.error = msg
      }
    } finally {
      streaming.value = false
      abortController = null
    }

    return result
  }

  return { streaming, text, error, send, abort }
}

// ---------- Image generation helper (not a composable, just a utility) ----------

export interface ImageGenOptions {
  apiKey: string
  model?: string
  prompt: string
  n?: number
  size?: string
}

export interface ImageGenResult {
  images: Array<{ url?: string; b64_json?: string }>
  error?: string
}

/**
 * Call /v1/images/generations with the user's API key.
 * Returns an array of generated image objects.
 */
export async function generateImages(opts: ImageGenOptions): Promise<ImageGenResult> {
  try {
    const baseUrl = (import.meta.env.VITE_API_GATEWAY_URL as string) || ''
    const response = await fetch(`${baseUrl}/v1/images/generations`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${opts.apiKey}`,
      },
      body: JSON.stringify({
        model: opts.model ?? 'gpt-image-2',
        prompt: opts.prompt,
        n: opts.n ?? 1,
        size: opts.size ?? '1024x1024',
      }),
    })

    if (!response.ok) {
      let errMsg = `HTTP ${response.status}`
      try {
        const body = await response.json()
        errMsg = body?.error?.message || body?.message || errMsg
      } catch {
        // ignore
      }
      return { images: [], error: errMsg }
    }

    const body = await response.json()
    return { images: body.data ?? [] }
  } catch (e) {
    return { images: [], error: e instanceof Error ? e.message : String(e) }
  }
}

/**
 * Convert a File to a base64 data URL for OpenAI vision.
 * Rejects files larger than 5 MB.
 */
export function fileToDataUrl(file: File): Promise<string> {
  const MAX_SIZE = 5 * 1024 * 1024
  if (file.size > MAX_SIZE) {
    return Promise.reject(new Error('Image file exceeds 5 MB limit'))
  }
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result as string)
    reader.onerror = reject
    reader.readAsDataURL(file)
  })
}
