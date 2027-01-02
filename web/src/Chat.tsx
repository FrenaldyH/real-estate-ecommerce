import { useEffect, useRef, useState, type FormEvent } from 'react'
import { request, type ApiError } from './api'
import { Icon } from './ui'

type Message = { role: 'user' | 'assistant'; content: string }
const examples = ['Ada rumah dekat kampus di Surabaya?', 'Apa bedanya SHM dan HGB?', 'Bagaimana cara menjadi agen?']

/** The chatbot in the corner. The conversation lives in memory and is gone after a reload. */
export function Chat() {
  const [open, setOpen] = useState(false)
  const [messages, setMessages] = useState<Message[]>([])
  const [draft, setDraft] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const end = useRef<HTMLDivElement>(null)
  const input = useRef<HTMLInputElement>(null)
  const opener = useRef<HTMLButtonElement>(null)

  useEffect(() => {
    if (open) input.current?.focus()
  }, [open])
  useEffect(() => {
    // Newer browsers return a promise here, which React would mistake for a cleanup function.
    void end.current?.scrollIntoView({ block: 'end' })
  }, [messages, busy, error])

  const close = () => {
    setOpen(false)
    requestAnimationFrame(() => opener.current?.focus())
  }

  const ask = async (question: string) => {
    if (!question.trim() || busy) return
    setBusy(true)
    setError('')
    setDraft('')
    setMessages((m) => [...m, { role: 'user', content: question }])
    try {
      const { data } = await request<{ answer: string }>('/ai/chat', 'POST', { message: question, history: messages.slice(-20) })
      // The model likes Markdown bold; the panel shows plain text.
      setMessages((m) => [...m, { role: 'assistant', content: data.answer.replaceAll('**', '') }])
    } catch (e) {
      // The question goes back to the input, so nothing has to be typed again.
      setMessages((m) => m.slice(0, -1))
      setDraft(question)
      setError((e as ApiError).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <button ref={opener} hidden={open} aria-label="Tanya chatbot" className="chat-open btn fixed right-4 bottom-4 z-30 size-14 rounded-full p-0 shadow-(--float)" onClick={() => setOpen(true)}>
        <Icon d="M4 5h16v11H10l-4.5 3.5V16H4z" className="size-6.5" />
      </button>
      <section
        hidden={!open}
        aria-label="Chatbot"
          onKeyDown={(e) => e.key === 'Escape' && close()}
          className="float fixed inset-x-0 bottom-0 z-30 flex h-[80dvh] flex-col sm:inset-x-auto sm:right-4 sm:bottom-4 sm:h-[34rem] sm:w-96 sm:rounded-lg"
        >
          <div className="flex items-center justify-between border-b border-line py-2 pr-2 pl-4">
            <h2>Chatbot RumahKu</h2>
            <button className="btn btn-quiet" onClick={close}>
              Tutup
            </button>
          </div>
          <div className="flex-1 space-y-3 overflow-y-auto p-4" aria-live="polite">
            <p className="text-sm text-muted">Jawabannya dibuat AI dari data di situs ini dan bisa keliru. Jangan tulis data pribadi.</p>
            {messages.length === 0 &&
              examples.map((q) => (
                <button key={q} className="block w-full cursor-pointer rounded-lg border border-line px-3 py-2.5 text-left font-semibold hover:bg-soft" onClick={() => void ask(q)}>
                  {q}
                </button>
              ))}
            {messages.map((m, i) => (
              <p key={i} className={`w-fit max-w-[85%] rounded-lg px-3 py-2 break-words whitespace-pre-wrap ${m.role === 'user' ? 'ml-auto bg-primary text-on-primary' : 'bg-soft'}`}>
                {m.content}
              </p>
            ))}
            {busy && <p className="text-sm text-muted">Mencari jawaban…</p>}
            {error && (
              <p role="alert" className="text-error">
                {error}
              </p>
            )}
            <div ref={end} />
          </div>
          <form
            className="flex gap-2 border-t border-line p-3"
            onSubmit={(e: FormEvent) => {
              e.preventDefault()
              void ask(draft)
            }}
          >
            <input ref={input} className="input" aria-label="Pertanyaan" placeholder="Tulis pertanyaan" maxLength={2000} value={draft} onChange={(e) => setDraft(e.target.value)} />
            <button className="btn" disabled={busy || !draft.trim()}>
              Kirim
            </button>
          </form>
      </section>
    </>
  )
}
