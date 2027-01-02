import { useEffect, useId, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { useApi, type Listing } from './api'
import { rentUnit, shortRupiah } from './format'
import { Icon } from './ui'

type Suggestions = { cities: { city: string; province: string; total: number }[]; properties: Listing[] }

const WAIT = 250 // ms without typing before asking the server

/** Search field with suggestions. It follows the ARIA combobox pattern: focus stays in the field. */
export function SearchBox() {
  const [params, setParams] = useSearchParams()
  const navigate = useNavigate()
  const searched = params.get('q') ?? ''
  const [text, setText] = useState(searched)
  const [query, setQuery] = useState('') // the text after the pause
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(-1)
  const timer = useRef(0)
  const id = useId()
  const { data } = useApi<Suggestions>(query.length >= 2 ? `/property/suggest?q=${encodeURIComponent(query)}` : null, true)

  useEffect(() => setText(searched), [searched]) // for example after the back button
  useEffect(() => setActive(-1), [data])
  useEffect(() => () => clearTimeout(timer.current), [])

  /** Starts a new search by text or by city. The filters stay. */
  const search = (name: 'q' | 'city', value: string) => {
    clearTimeout(timer.current)
    setOpen(false)
    setText(name === 'q' ? value : '')
    const next = new URLSearchParams(window.location.search)
    for (const key of ['q', 'city', 'page']) next.delete(key)
    if (value) next.set(name, value)
    setParams(next, { preventScrollReset: true })
  }

  const type = (value: string) => {
    setText(value)
    setOpen(true)
    setActive(-1)
    clearTimeout(timer.current) // every new letter restarts the wait
    timer.current = window.setTimeout(() => setQuery(value.trim()), WAIT)
  }

  const cities = (data?.cities ?? []).map((c) => ({
    key: `${c.city}, ${c.province}`,
    title: c.city,
    note: `${c.province} · ${c.total} properti`,
    pick: () => search('city', c.city),
  }))
  const properties = (data?.properties ?? []).map((p) => ({
    key: String(p.id),
    title: p.title,
    note: shortRupiah(p.price) + (p.listing_type === 'disewa' ? rentUnit(p.rent_period) : ''),
    pick: () => void navigate(`/properti/${p.id}`),
  }))
  const options = [...cities, ...properties]
  const shown = open && text.trim().length >= 2 && data !== undefined

  const send = (e: FormEvent) => {
    e.preventDefault()
    const chosen = shown ? options[active] : undefined
    if (chosen) chosen.pick()
    else search('q', text.trim())
  }
  const move = (e: KeyboardEvent) => {
    if (!shown) return
    if (e.key === 'Escape') {
      e.preventDefault() // otherwise the browser also empties the field
      setOpen(false)
    }
    if (options.length > 0 && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
      e.preventDefault()
      const step = e.key === 'ArrowDown' ? 1 : active < 0 ? 0 : -1
      setActive((active + step + options.length) % options.length)
    }
  }

  const group = (name: string, items: typeof options, start: number) =>
    items.length > 0 && (
      <div role="group" aria-label={name}>
        <p aria-hidden="true" className="px-2.5 pt-2 pb-1 text-[13px] font-semibold text-muted">
          {name}
        </p>
        {items.map((o, i) => (
          <div
            key={o.key}
            id={`${id}-${start + i}`}
            role="option"
            aria-selected={start + i === active}
            onClick={o.pick}
            className="flex min-h-11 cursor-pointer items-center justify-between gap-3 rounded px-2.5 py-1 hover:bg-soft aria-selected:bg-soft"
          >
            <span>
              <Highlight text={o.title} words={query} />
            </span>
            <span className="shrink-0 text-right text-[13px] text-muted">{o.note}</span>
          </div>
        ))}
      </div>
    )

  return (
    <form role="search" onSubmit={send} className="flex gap-2">
      <div className="relative min-w-0 flex-1" onBlur={() => setOpen(false)}>
        <input
          type="search"
          className="input min-h-12 bg-page text-ink"
          role="combobox"
          aria-label="Cari properti"
          aria-expanded={shown}
          aria-controls={`${id}-list`}
          aria-autocomplete="list"
          aria-activedescendant={shown && active >= 0 ? `${id}-${active}` : undefined}
          placeholder="Kota, daerah, atau tipe properti"
          autoComplete="off"
          enterKeyHint="search"
          maxLength={100}
          value={text}
          onChange={(e) => type(e.target.value)}
          onKeyDown={move}
        />
        {/* Without preventDefault a click would move the focus and close the list first. */}
        <div hidden={!shown} onMouseDown={(e) => e.preventDefault()} className="float absolute inset-x-0 top-[calc(100%+6px)] z-20 rounded-lg p-1.5">
          <div role="listbox" id={`${id}-list`} aria-label="Rekomendasi">
            {group('Kota', cities, 0)}
            {group('Properti', properties, cities.length)}
          </div>
          <p role="status" className={options.length === 0 ? 'px-2.5 py-2 text-sm text-muted' : 'sr-only'}>
            {shown && (options.length === 0 ? 'Tidak ada rekomendasi. Tekan Enter untuk tetap mencari.' : `${options.length} rekomendasi`)}
          </p>
        </div>
      </div>
      <button className="btn btn-search px-4 sm:px-5">
        <Icon d="M11 4.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 1 0 0-13M16 16l4.5 4.5" />
        Cari
      </button>
    </form>
  )
}

/** Marks the typed words inside a suggestion. */
function Highlight({ text, words }: { text: string; words: string }) {
  const safe = words.split(/\s+/).filter(Boolean).map((w) => w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
  if (safe.length === 0) return text
  // split() with a capture group puts every match at an odd position.
  return text.split(new RegExp(`(${safe.join('|')})`, 'i')).map((part, i) =>
    i % 2 ? (
      <mark key={i} className="bg-transparent font-bold text-link">
        {part}
      </mark>
    ) : (
      part
    ),
  )
}
