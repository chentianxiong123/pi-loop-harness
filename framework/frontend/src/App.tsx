import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import './styles.css'

type Greeting = { title: string; message: string; count: number }
type Message = { id: number; author: string; body: string; created_at: string }
type APIError = { error?: string }

async function requestJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers)
  if (!headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
  const response = await fetch(url, { ...init, headers })
  const payload = (await response.json()) as T & APIError
  if (!response.ok) throw new Error(payload.error ?? `请求失败 (${response.status})`)
  return payload
}

function GreetingCard() {
  const [greeting, setGreeting] = useState<Greeting | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    void refreshGreeting()
  }, [])

  async function refreshGreeting() {
    setLoading(true)
    setError('')
    try {
      setGreeting(await requestJSON<Greeting>('/api/greet'))
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : '无法连接 Go API')
    } finally {
      setLoading(false)
    }
  }

  async function greetAgain() {
    setLoading(true)
    setError('')
    try {
      setGreeting(await requestJSON<Greeting>('/api/greet', { method: 'POST' }))
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : '请求失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="card greeting-card">
      <p className="eyebrow">React + Go + SQLite</p>
      <h2>{greeting?.title ?? 'Framework'}</h2>
      <p className="lead">{greeting?.message ?? '正在连接 Go API…'}</p>
      <button className="primary" onClick={() => void greetAgain()} disabled={loading}>
        {loading ? '处理中…' : '再问候一次'}
      </button>
      {error && <p className="error">{error}</p>}
    </section>
  )
}

function MessageWall() {
  const [messages, setMessages] = useState<Message[]>([])
  const [author, setAuthor] = useState('')
  const [body, setBody] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function loadMessages() {
    setError('')
    try {
      const result = await requestJSON<{ messages: Message[] }>('/api/messages')
      setMessages(result.messages)
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : '无法加载留言')
    }
  }

  useEffect(() => {
    void loadMessages()
  }, [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setLoading(true)
    setError('')
    try {
      await requestJSON<Message>('/api/messages', {
        method: 'POST',
        body: JSON.stringify({ author, body }),
      })
      setAuthor('')
      setBody('')
      await loadMessages()
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : '发布失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="card message-card">
      <div className="section-heading">
        <div>
          <p className="eyebrow">JSON API 示例</p>
          <h2>留言板</h2>
        </div>
        <button type="button" className="quiet" onClick={() => void loadMessages()}>刷新</button>
      </div>
      <form className="message-form" onSubmit={submit}>
        <input value={author} onChange={(event) => setAuthor(event.target.value)} placeholder="昵称" required />
        <textarea value={body} onChange={(event) => setBody(event.target.value)} placeholder="留一句言…" maxLength={500} required />
        <button className="primary" type="submit" disabled={loading}>{loading ? '发布中…' : '发布留言'}</button>
      </form>
      {error && <p className="error">{error}</p>}
      <div className="message-list">
        {messages.length === 0 && <p className="muted">还没有留言，来发第一条。</p>}
        {messages.map((message) => (
          <article className="message" key={message.id}>
            <div className="message-meta"><strong>{message.author}</strong><span>{formatTime(message.created_at)}</span></div>
            <p>{message.body}</p>
          </article>
        ))}
      </div>
    </section>
  )
}

function formatTime(value?: string) {
  if (!value) return ''
  const date = new Date(value)
  return Number.isNaN(date.valueOf()) ? value : date.toLocaleString()
}

export default function App() {
  return (
    <main className="shell">
      <header className="hero">
        <span className="badge">应用模板</span>
        <h1>从清晰的 API 开始构建。</h1>
        <p>React 负责交互，Go 负责 HTTP 与业务组装，SQLite 负责本地持久化。每一层都可以独立测试和替换。</p>
      </header>
      <div className="grid">
        <GreetingCard />
        <MessageWall />
      </div>
    </main>
  )
}
