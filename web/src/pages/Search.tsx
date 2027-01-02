import { useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { useApi, type Listing, type Named } from '../api'
import { label, shortRupiah } from '../format'
import { CardGrid, CardSkeletons, savedView, saveView, type View } from '../property'
import { SearchBox } from '../SearchBox'
import { Empty, Icon, Input, Pager, play, Problem } from '../ui'

type Changes = Record<string, string>

/** Every filter in the address, with the text on its label. The search text and the order are not filters. */
const filters: [string, (value: string) => string][] = [
  ['city', (v) => v],
  ['listing-type', label],
  ['type', (v) => v],
  ['status', label],
  ['province', (v) => v],
  ['min', (v) => `Mulai ${shortRupiah(Number(v))}`],
  ['max', (v) => `Sampai ${shortRupiah(Number(v))}`],
]

export function SearchPage() {
  const [params, setParams] = useSearchParams()
  const [view, setView] = useState(savedView)
  const results = useRef<HTMLDivElement>(null)
  const filterButton = useRef<HTMLButtonElement>(null)
  // The old results stay on the page until the new ones arrive.
  const { data, meta, error, loading, reload } = useApi<Listing[]>('/property?' + params, true)

  const page = Number(params.get('page') ?? 1)
  const pages = meta ? Math.ceil(meta.total / meta.limit) : 1
  const active = filters.filter(([name]) => params.has(name))

  // The filters live in the address, so a search can be shared and the back button works.
  const update = (changes: Changes) => {
    // Read the real address: leaving a field and clicking a choice are two changes in one click,
    // and the second one would undo the first if it started from the params of the last render.
    const next = new URLSearchParams(window.location.search)
    next.delete('page')
    for (const [name, value] of Object.entries(changes)) value ? next.set(name, value) : next.delete(name)
    setParams(next, { preventScrollReset: true })
  }
  /** Removes filters. Their own button disappears, so the focus moves to a place that stays. */
  const remove = (names: string[]) => {
    update(Object.fromEntries(names.map((name) => [name, ''])))
    filterButton.current?.focus()
  }
  const go = (n: number) => {
    const next = new URLSearchParams(params)
    next.set('page', String(n))
    setParams(next, { preventScrollReset: true })
    results.current?.scrollIntoView()
  }
  const arrange = (next: View) => {
    setView(next)
    saveView(next)
    play(results.current, [{ opacity: 0.2 }, { opacity: 1 }], 180)
  }

  return (
    <>
      <title>Cari properti | RumahKu</title>
      <section className="hero">
        <div className="wrap py-6">
          <h1 className="mb-3 text-2xl tracking-normal">Cari properti untuk dibeli atau disewa</h1>
          <SearchBox />
        </div>
      </section>

      <div className="wrap pt-4 pb-8">
        <div className="mb-3 flex flex-wrap items-center gap-3">
          <h2 className="text-base" role="status">
            {meta ? `${meta.total} properti` : 'Memuat…'}
          </h2>
          <div className="views max-md:ml-auto" data-view={view} role="group" aria-label="Susunan">
            <ViewButton chosen={view === 'grid'} onClick={() => arrange('grid')} icon="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z">
              Grid
            </ViewButton>
            <ViewButton chosen={view === 'daftar'} onClick={() => arrange('daftar')} icon="M4 6h16M4 12h16M4 18h16">
              Daftar
            </ViewButton>
          </div>
          <label className="flex items-center gap-2 text-muted max-md:flex-[1_0_55%] md:ml-auto">
            <span className="max-md:sr-only">Urutkan</span>
            <select className="input font-semibold text-ink" value={params.get('sort') ?? ''} onChange={(e) => update({ sort: e.target.value })}>
              <option value="">Pilihan dulu</option>
              <option value="newest">Terbaru</option>
              <option value="price-asc">Harga terendah</option>
              <option value="price-desc">Harga tertinggi</option>
            </select>
          </label>
          <FilterMenu params={params} count={active.length} update={update} button={filterButton} />
        </div>

        {active.length > 0 && (
          <div className="mb-3 flex flex-wrap gap-1.5">
            {active.map(([name, text]) => {
              const shown = text(params.get(name)!)
              return (
                <button key={name} type="button" onClick={() => remove([name])} aria-label={`Hapus filter ${shown}`} className="flex min-h-11 cursor-pointer items-center gap-1.5 rounded-full bg-soft px-3 text-sm font-semibold text-link-hover">
                  {shown}
                  <span aria-hidden="true" className="cross">
                    ✕
                  </span>
                </button>
              )
            })}
            {active.length > 1 && (
              <button type="button" className="link min-h-11 cursor-pointer px-3 text-sm" onClick={() => remove(active.map(([name]) => name))}>
                Hapus semua
              </button>
            )}
          </div>
        )}

        <div ref={results} className={`scroll-mt-4 transition-opacity ${loading && data ? 'opacity-60' : ''}`} aria-busy={loading}>
          {error ? (
            <Problem error={error} retry={reload} />
          ) : !data ? (
            <CardSkeletons view={view} />
          ) : data.length === 0 ? (
            <Empty title="Tidak ada properti yang cocok">Coba kata lain atau hapus salah satu filter.</Empty>
          ) : (
            <CardGrid items={data} view={view} />
          )}
        </div>

        <Pager page={page} pages={pages} go={go} />
      </div>
    </>
  )
}

const ViewButton = ({ chosen, onClick, icon, children }: { chosen: boolean; onClick: () => void; icon: string; children: string }) => (
  <button type="button" aria-pressed={chosen} onClick={onClick} className="flex min-h-[42px] w-24 cursor-pointer items-center justify-center gap-1.5 rounded-lg font-semibold aria-pressed:text-link-hover">
    <Icon d={icon} className="size-4" />
    {children}
  </button>
)

/** The Filter button and its panel. Every choice applies at once and the panel stays open. */
function FilterMenu({ params, count, update, button }: { params: URLSearchParams; count: number; update: (c: Changes) => void; button: React.RefObject<HTMLButtonElement | null> }) {
  const [open, setOpen] = useState(false)
  const box = useRef<HTMLDivElement>(null)
  const types = useApi<Named[]>('/property-type')
  const value = (name: string) => params.get(name) ?? ''

  useEffect(() => {
    if (!open) return
    const outside = (e: PointerEvent) => !box.current?.contains(e.target as Node) && setOpen(false)
    document.addEventListener('pointerdown', outside)
    return () => document.removeEventListener('pointerdown', outside)
  }, [open])

  const choices = (title: string, name: string, options: string[]) => (
    <fieldset>
      <legend className="mb-1.5 text-sm font-semibold">{title}</legend>
      <div className="flex flex-wrap gap-1.5">
        {options.map((o) => (
          <button
            key={o}
            type="button"
            aria-pressed={value(name) === o}
            onClick={() => update({ [name]: value(name) === o ? '' : o })}
            className="min-h-11 cursor-pointer rounded-full border border-field px-3.5 hover:bg-soft aria-pressed:border-primary aria-pressed:bg-primary aria-pressed:text-on-primary"
          >
            {label(o)}
          </button>
        ))}
      </div>
    </fieldset>
  )

  return (
    <div
      ref={box}
      className="relative"
      onKeyDown={(e) => {
        if (e.key !== 'Escape' || !open) return
        setOpen(false)
        button.current?.focus()
      }}
    >
      <button ref={button} type="button" className="btn btn-quiet bg-surface px-3.5" aria-expanded={open} aria-controls="filter" onClick={() => setOpen(!open)}>
        Filter
        {count > 0 && (
          <span key={count} className="pop min-w-[21px] rounded-full bg-primary px-1.5 text-[13px] leading-[21px] text-on-primary">
            {count}
          </span>
        )}
        <Icon d="M6 9l6 6 6-6" className="caret" />
      </button>
      <div id="filter" hidden={!open} className="float absolute top-[calc(100%+6px)] right-0 z-20 grid w-[400px] max-w-[calc(100vw-32px)] gap-3.5 rounded-lg p-4">
        {choices('Dijual atau disewa', 'listing-type', ['dijual', 'disewa'])}
        {choices('Tipe', 'type', types.data?.map((t) => t.name) ?? [])}
        {choices('Status', 'status', ['available', 'sold', 'rented'])}
        <TextFilters names={{ province: 'Provinsi' }} params={params} update={update} />
        <TextFilters names={{ min: 'Harga minimum (Rp)', max: 'Harga maksimum (Rp)' }} params={params} update={update} />
      </div>
    </div>
  )
}

/** Typed filters. They apply on Enter or when the field loses focus, not on every letter. */
function TextFilters({ names, params, update }: { names: Record<string, string>; params: URLSearchParams; update: (c: Changes) => void }) {
  const fromAddress = () => Object.fromEntries(Object.keys(names).map((n) => [n, params.get(n) ?? '']))
  const [draft, setDraft] = useState(fromAddress)
  const [wrong, setWrong] = useState(false)
  const address = Object.keys(names).map((n) => params.get(n) ?? '').join('|')
  const seen = useRef(draft)
  useEffect(() => {
    // Follows the address, for example after the back button, but never replaces a field that is being edited.
    const now = fromAddress()
    const before = seen.current
    seen.current = now
    setDraft((old) => Object.fromEntries(Object.entries(old).map(([n, v]) => [n, v === before[n] ? now[n]! : v])))
    setWrong(false)
  }, [address])

  const apply = () => {
    const bad = Boolean(draft.min && draft.max && Number(draft.min) > Number(draft.max))
    setWrong(bad)
    const clean = Object.fromEntries(Object.entries(draft).map(([n, v]) => [n, v.trim()]))
    if (!bad && Object.values(clean).join('|') !== address) update(clean)
  }
  const isPrice = 'min' in names
  return (
    <div className="grid grid-cols-[repeat(auto-fit,minmax(140px,1fr))] items-end gap-3">
      {Object.entries(names).map(([n, text]) => (
        <Input
          key={n}
          label={text}
          value={draft[n]}
          maxLength={isPrice ? 15 : 100}
          inputMode={isPrice ? 'numeric' : undefined}
          aria-invalid={wrong}
          onChange={(e) => setDraft({ ...draft, [n]: isPrice ? e.target.value.replace(/\D/g, '') : e.target.value })}
          onBlur={apply}
          onKeyDown={(e) => e.key === 'Enter' && apply()}
        />
      ))}
      {wrong && (
        <p role="alert" className="col-span-full text-sm text-error">
          Harga minimum tidak boleh lebih besar dari harga maksimum.
        </p>
      )}
    </div>
  )
}
