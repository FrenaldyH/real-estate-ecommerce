import { createContext, useCallback, useContext, useId, useRef, useState, type ComponentProps, type FormEvent, type ReactNode } from 'react'
import { ApiError } from './api'

// ── Icons and motion ────────────────────────────────────────

/** A 24 by 24 line icon that takes the colour of the text around it. */
export const Icon = ({ d, className = '' }: { d: string; className?: string }) => (
  <svg viewBox="0 0 24 24" className={`icon ${className}`} aria-hidden="true">
    <path d={d} />
  </svg>
)

/** Plays one short animation, unless the visitor asked for less motion. */
export function play(element: Element | null | undefined, frames: Keyframe[], duration = 240) {
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
  element?.animate(frames, { duration, easing: 'cubic-bezier(0.2, 0, 0, 1)' })
}

// ── Messages ────────────────────────────────────────────────

const ToastContext = createContext<(message: string) => void>(() => {})
export const useToast = () => useContext(ToastContext)

/** Shows one short message at a time, for results that change nothing visible on the page. */
export function ToastProvider({ children }: { children: ReactNode }) {
  const [message, setMessage] = useState('')
  const timer = useRef(0)
  const show = useCallback((text: string) => {
    clearTimeout(timer.current)
    setMessage(text)
    timer.current = window.setTimeout(() => setMessage(''), 4000)
  }, [])
  return (
    <ToastContext value={show}>
      {children}
      <div role="status" className="pointer-events-none fixed inset-x-4 bottom-20 z-40 flex justify-center">
        {message && <p className="rounded-lg bg-ink px-4 py-3 text-sm font-semibold text-surface">{message}</p>}
      </div>
    </ToastContext>
  )
}

export function Loading() {
  return (
    <p role="status" className="py-16 text-center text-muted">
      Memuat…
    </p>
  )
}

export function Problem({ error, retry }: { error: ApiError; retry?: () => void }) {
  return (
    <div role="alert" className="py-16 text-center">
      <p className="mx-auto max-w-prose">{error.message}</p>
      {retry && (
        <button className="btn btn-quiet mt-4" onClick={retry}>
          Coba lagi
        </button>
      )}
    </div>
  )
}

/** Previous and next page; hidden when there is only one. On phones the number sits above the buttons. */
export const Pager = ({ page, pages, go }: { page: number; pages: number; go: (page: number) => void }) =>
  pages > 1 && (
    <nav aria-label="Halaman" className="mt-8 flex flex-wrap items-center justify-center gap-x-4 gap-y-3">
      <button className="btn btn-quiet" disabled={page <= 1} onClick={() => go(page - 1)}>
        Sebelumnya
      </button>
      <span className="text-center max-sm:order-first max-sm:w-full">
        Halaman {page} dari {pages}
      </span>
      <button className="btn btn-quiet" disabled={page >= pages} onClick={() => go(page + 1)}>
        Berikutnya
      </button>
    </nav>
  )

export function Empty({ title, children }: { title: ReactNode; children?: ReactNode }) {
  return (
    <div className="rounded-lg border border-dashed border-field px-6 py-14 text-center">
      <div className="text-xl font-bold">{title}</div>
      {children && <div className="mx-auto mt-2 max-w-prose text-muted">{children}</div>}
    </div>
  )
}

// ── Forms ───────────────────────────────────────────────────

type FieldProps = { label: string; hint?: ReactNode }

/** A label tied to one control, with an optional hint that screen readers announce too. */
function Field({ label, hint, children }: FieldProps & { children: (ids: { id: string; 'aria-describedby'?: string }) => ReactNode }) {
  const id = useId()
  return (
    <div className="min-w-0">
      <label htmlFor={id} className="mb-1.5 block text-sm font-semibold">
        {label}
      </label>
      {children({ id, 'aria-describedby': hint ? `${id}-hint` : undefined })}
      {hint && (
        <p id={`${id}-hint`} className="mt-1.5 text-sm text-muted">
          {hint}
        </p>
      )}
    </div>
  )
}

export const Input = ({ label, hint, ...props }: FieldProps & ComponentProps<'input'>) => (
  <Field label={label} hint={hint}>
    {(ids) => <input className="input" {...ids} {...props} />}
  </Field>
)

export const Textarea = ({ label, hint, ...props }: FieldProps & ComponentProps<'textarea'>) => (
  <Field label={label} hint={hint}>
    {(ids) => <textarea className="input" rows={4} {...ids} {...props} />}
  </Field>
)

export const Select = ({ label, hint, options, ...props }: FieldProps & ComponentProps<'select'> & { options: [string | number, string][] }) => (
  <Field label={label} hint={hint}>
    {(ids) => (
      <select className="input" {...ids} {...props}>
        {options.map(([value, text]) => (
          <option key={value} value={value}>
            {text}
          </option>
        ))}
      </select>
    )}
  </Field>
)

export const Checkbox = ({ label, ...props }: { label: string } & ComponentProps<'input'>) => (
  <label className="flex min-h-11 items-center gap-3 font-semibold">
    <input type="checkbox" className="size-5 accent-primary" {...props} />
    {label}
  </label>
)

/** Runs one action at a time and keeps its error message. */
export function useAction() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const run = useCallback(async (action: () => Promise<void>) => {
    setBusy(true)
    setError('')
    try {
      await action()
    } catch (e) {
      if (!(e instanceof ApiError)) throw e
      setError(e.message)
    } finally {
      setBusy(false)
    }
  }, [])
  return { busy, error, run }
}

/** A form that blocks double sends and shows the error next to its button. */
export function Form({
  onSend,
  submit,
  children,
  extra,
  className = 'grid gap-4',
}: {
  onSend: (data: FormData, form: HTMLFormElement) => Promise<void>
  submit: string
  children: ReactNode
  extra?: ReactNode
  className?: string
}) {
  const { busy, error, run } = useAction()
  const send = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const form = e.currentTarget
    void run(() => onSend(new FormData(form), form))
  }
  return (
    <form className={className} onSubmit={send}>
      {children}
      {error && (
        <p role="alert" className="col-span-full font-semibold text-error">
          {error}
        </p>
      )}
      <div className="col-span-full flex flex-wrap items-center gap-3">
        <button className="btn" disabled={busy}>
          {busy ? 'Mengirim…' : submit}
        </button>
        {extra}
      </div>
    </form>
  )
}

/** Reads a text field; empty text becomes undefined, so the API leaves that field alone. */
export const text = (data: FormData, name: string) => String(data.get(name) ?? '').trim() || undefined

/** A button that asks first, for actions that cannot be undone. */
export function ConfirmButton({ question, action, children, className = 'btn btn-danger' }: { question: string; action: () => Promise<void>; children: ReactNode; className?: string }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const { busy, error, run } = useAction()
  return (
    <>
      <button type="button" className={className} onClick={() => dialog.current?.showModal()}>
        {children}
      </button>
      <dialog ref={dialog} className="float m-auto max-w-md rounded-lg p-6 text-left backdrop:bg-black/50">
        <p className="text-lg font-bold">{question}</p>
        {error && (
          <p role="alert" className="mt-3 text-error">
            {error}
          </p>
        )}
        <div className="mt-6 flex justify-end gap-3">
          <button type="button" className="btn btn-quiet" onClick={() => dialog.current?.close()}>
            Batal
          </button>
          <button
            type="button"
            className="btn btn-danger"
            disabled={busy}
            onClick={() =>
              void run(async () => {
                await action()
                dialog.current?.close()
              })
            }
          >
            {children}
          </button>
        </div>
      </dialog>
    </>
  )
}
