import { useRef, type FormEvent } from 'react'
import { useSearchParams } from 'react-router'
import { useApi, type Listing, type Named } from '../api'
import { CardGrid } from '../property'
import { Empty, Input, Loading, Problem, Select } from '../ui'

const filters = ['city', 'province', 'type', 'listing-type', 'status', 'min', 'max', 'sort']

export function SearchPage() {
  const [params, setParams] = useSearchParams()
  const form = useRef<HTMLFormElement>(null)
  const types = useApi<Named[]>('/property-type')
  const { data, meta, error, reload } = useApi<Listing[]>('/property?' + params)

  const page = Number(params.get('page') ?? 1)
  const pages = meta ? Math.ceil(meta.total / meta.limit) : 1
  const active = filters.some((f) => params.has(f))
  const value = (name: string) => params.get(name) ?? ''

  // The filters live in the address, so a search can be shared and the back button works.
  const apply = () => {
    const next = new URLSearchParams()
    for (const [name, v] of new FormData(form.current!)) if (String(v).trim()) next.set(name, String(v).trim())
    setParams(next)
  }
  const go = (n: number) => {
    const next = new URLSearchParams(params)
    next.set('page', String(n))
    setParams(next)
  }
  const send = (e: FormEvent) => {
    e.preventDefault()
    apply()
  }

  return (
    <>
      <title>Cari properti | RumahKu</title>
      <h1 className="max-w-3xl text-3xl leading-tight sm:text-5xl">Cari properti untuk dibeli atau disewa</h1>

      {/* The key rebuilds the form when the address changes, for example with the back button. */}
      <form key={params.toString()} ref={form} onSubmit={send} className="mt-7 rounded-xl bg-mist p-4 sm:p-6" role="search">
        <div className="grid items-end gap-4 sm:grid-cols-2 lg:grid-cols-[2fr_1fr_1fr_auto]">
          <Input label="Kota" name="city" type="search" defaultValue={value('city')} placeholder="Surabaya" maxLength={100} />
          <Select label="Dijual atau disewa" name="listing-type" defaultValue={value('listing-type')} onChange={apply} options={[['', 'Keduanya'], ['dijual', 'Dijual'], ['disewa', 'Disewa']]} />
          <Select
            key={types.data ? 'ready' : 'loading'}
            label="Tipe"
            name="type"
            defaultValue={value('type')}
            onChange={apply}
            options={[['', 'Semua tipe'], ...(types.data ?? []).map((t): [string, string] => [t.name, t.name])]}
          />
          <button className="btn">Cari</button>
        </div>
        <details className="mt-3" open={['province', 'status', 'min', 'max', 'sort'].some((f) => params.has(f))}>
          <summary className="link w-fit cursor-pointer py-2">Harga dan saringan lain</summary>
          <div className="mt-2 grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
            <Input label="Harga minimum (Rp)" name="min" type="number" min={0} step="any" inputMode="numeric" defaultValue={value('min')} />
            <Input label="Harga maksimum (Rp)" name="max" type="number" min={0} step="any" inputMode="numeric" defaultValue={value('max')} />
            <Input label="Provinsi" name="province" defaultValue={value('province')} maxLength={100} />
            <Select
              label="Status"
              name="status"
              defaultValue={value('status')}
              onChange={apply}
              options={[['', 'Semua status'], ['available', 'Tersedia'], ['sold', 'Terjual'], ['rented', 'Tersewa']]}
            />
            <Select
              label="Urutkan"
              name="sort"
              defaultValue={value('sort')}
              onChange={apply}
              options={[['', 'Pilihan dulu'], ['newest', 'Terbaru'], ['price-asc', 'Harga terendah'], ['price-desc', 'Harga tertinggi']]}
            />
          </div>
        </details>
      </form>

      <div className="mt-8 mb-4 flex flex-wrap items-center justify-between gap-3">
        <h2 className="text-xl" role="status">
          {meta ? `${meta.total} properti` : 'Properti'}
        </h2>
        {active && (
          <button className="link cursor-pointer" onClick={() => setParams({})}>
            Hapus semua saringan
          </button>
        )}
      </div>

      {error ? (
        <Problem error={error} retry={reload} />
      ) : !data ? (
        <Loading label="Memuat properti…" />
      ) : data.length === 0 ? (
        <Empty title="Tidak ada properti yang cocok">Coba kota lain, atau longgarkan harga dan tipenya.</Empty>
      ) : (
        <CardGrid items={data} />
      )}

      {pages > 1 && (
        <nav aria-label="Halaman" className="mt-8 flex items-center justify-center gap-4">
          <button className="btn btn-quiet" disabled={page <= 1} onClick={() => go(page - 1)}>
            Sebelumnya
          </button>
          <span>
            Halaman {page} dari {pages}
          </span>
          <button className="btn btn-quiet" disabled={page >= pages} onClick={() => go(page + 1)}>
            Berikutnya
          </button>
        </nav>
      )}
    </>
  )
}
