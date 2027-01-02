// Pieces that show a property in more than one page.
import { useRef, useState, type ReactNode } from 'react'
import { Link, useNavigate } from 'react-router'
import { ApiError, type Facility, type Listing, type Property } from './api'
import { footprint, label, perMetre, rentUnit, shortRupiah } from './format'
import { useSession } from './session'
import { Icon, play, useToast } from './ui'

/** The wishlist returns full properties, while the search returns short ones; cards accept both. */
type CardData = Listing | Property

const cover = (p: CardData) => ('primary_image' in p ? p.primary_image : 'images' in p ? p.images?.[0] : undefined)
const amount = (facilities: Facility[] | undefined, name: string) => facilities?.find((f) => f.facility_type.name === name)?.amount

export function Photo({ src, alt, className = '' }: { src?: string; alt: string; className?: string }) {
  const [broken, setBroken] = useState('') // the address that failed, so a new one gets its chance
  if (!src || src === broken) return <div className={`grid place-items-center bg-soft text-sm text-muted ${className}`}>Belum ada foto</div>
  return <img src={src} alt={alt} loading="lazy" onError={() => setBroken(src)} className={`bg-soft object-cover ${className}`} />
}

export function SaveButton({ id, title, className = '' }: { id: number; title: string; className?: string }) {
  const { user, saved, toggleSaved } = useSession()
  const navigate = useNavigate()
  const toast = useToast()
  const isSaved = saved.has(id)
  const button = useRef<HTMLButtonElement>(null)
  const click = async () => {
    if (!user) return navigate('/masuk', { state: { from: `/properti/${id}` } })
    try {
      await toggleSaved(id)
      play(button.current?.firstElementChild, [{ transform: 'scale(1)' }, { transform: 'scale(1.28)' }, { transform: 'scale(1)' }])
      toast(isSaved ? 'Dihapus dari wishlist.' : 'Disimpan ke wishlist.')
    } catch (e) {
      toast((e as ApiError).message)
    }
  }
  return (
    <button
      ref={button}
      type="button"
      onClick={() => void click()}
      aria-pressed={isSaved}
      aria-label={`Simpan ${title} ke wishlist`}
      className={`heart grid size-11 cursor-pointer place-items-center rounded-full border border-line bg-surface hover:bg-soft ${className}`}
    >
      <Icon d="M12 20s-7.5-4.6-7.5-10A4.3 4.3 0 0 1 12 7.3 4.3 4.3 0 0 1 19.5 10c0 5.4-7.5 10-7.5 10z" className={`size-6 ${isSaved ? 'fill-error stroke-error' : ''}`} />
    </button>
  )
}

/** Price with its rent period. A long rent without a period would look like a sale. */
export function Price({ p, className = '' }: { p: CardData; className?: string }) {
  return (
    <p className={`font-bold ${className}`}>
      {shortRupiah(p.price)}
      <span className="text-[0.6em] font-semibold text-muted">{p.listing_type === 'disewa' && rentUnit(p.rent_period)}</span>
    </p>
  )
}

// ── Arrangement of the cards: a grid or a list, remembered in this browser ──

export type View = 'grid' | 'daftar'
const VIEW_KEY = 'rumahku-susunan'
export const savedView = (): View => (localStorage.getItem(VIEW_KEY) === 'daftar' ? 'daftar' : 'grid')
export const saveView = (view: View) => localStorage.setItem(VIEW_KEY, view)

const Cards = ({ view, children }: { view: View; children: ReactNode }) => (
  <div className="cards" data-view={view}>
    {children}
  </div>
)

/** One card for both arrangements; index.css moves its three parts. */
function PropertyCard({ p, view }: { p: CardData; view: View }) {
  const facts = [
    ['Tanah', p.land_size > 0 && `${p.land_size.toLocaleString('id-ID')} m²`],
    ['Bangunan', p.building_size > 0 && `${p.building_size.toLocaleString('id-ID')} m²`],
    ['Kamar tidur', amount(p.facilities, 'Kamar Tidur')],
    ['Kamar mandi', amount(p.facilities, 'Kamar Mandi')],
  ].filter(([, v]) => v)
  const page = `/properti/${p.id}`
  return (
    <article className="card">
      <div className="card-photo">
        <Photo src={cover(p)?.image_url} alt="" className="absolute inset-0 size-full" />
        {p.status !== 'available' && (
          <p className="absolute inset-x-0 bottom-0 bg-photo-overlay/90 py-1 text-center text-sm font-semibold text-on-photo-overlay">{label(p.status)}</p>
        )}
        <SaveButton id={p.id} title={p.title} className="absolute top-2 right-2 z-10" />
      </div>
      <div className="card-info">
        <p className="text-[13px] font-semibold text-kind">
          {p.property_type.name} {label(p.listing_type).toLowerCase()}
          {p.is_featured && <span className="ml-1.5 rounded bg-badge px-1.5 py-px whitespace-nowrap text-on-badge">Pilihan</span>}
        </p>
        <h3 className="line-clamp-2 text-base text-wrap leading-[1.3] font-semibold">
          {/* The link covers the whole card, except the buttons above it. */}
          <Link to={page} className="after:absolute after:inset-0">
            {p.title}
          </Link>
        </h3>
        <p className="text-sm text-muted">
          {p.city}, {p.province}
        </p>
        <ul className="mt-1 flex flex-wrap gap-x-3.5 gap-y-0.5 text-sm font-semibold">
          {facts.map(([name, value]) => (
            <li key={String(name)}>
              <span className="font-normal text-muted">{name}</span> {value}
            </li>
          ))}
        </ul>
        <p className="mt-1.5 flex flex-wrap gap-1.5 text-[13px] max-md:hidden">
          <span className="rounded bg-soft px-1.5 py-0.5">{p.certificate}</span>
          {p.is_negotiable && <span className="rounded bg-soft px-1.5 py-0.5">Bisa ditawar</span>}
        </p>
      </div>
      <div className="card-price">
        <Price p={p} className="text-lg leading-tight md:text-[21px]" />
        {p.listing_type === 'dijual' && <p className="text-[13px] text-muted">{perMetre(p.price, p.land_size, p.building_size)}</p>}
        {view === 'daftar' && (
          // The title already links there, so keyboards and screen readers skip this one.
          <Link to={page} tabIndex={-1} aria-hidden="true" className="btn relative mt-auto max-md:hidden">
            Lihat
            <Icon d="M5 12h14M13 6l6 6-6 6" className="arrow" />
          </Link>
        )}
      </div>
    </article>
  )
}

export const CardGrid = ({ items, view = savedView() }: { items: CardData[]; view?: View }) => (
  <Cards view={view}>
    {items.map((p) => (
      <PropertyCard key={p.id} p={p} view={view} />
    ))}
  </Cards>
)

/** Empty cards in the size of real ones, shown while the first results load. */
export const CardSkeletons = ({ view }: { view: View }) => (
  <Cards view={view}>
    {Array.from({ length: 8 }, (_, i) => (
      <div key={i} className="card" aria-hidden="true">
        <div className="card-photo" />
        <div className="card-info">
          {['w-1/2', 'w-full', 'w-2/3', 'w-full', 'w-3/4', 'w-1/3'].map((width, line) => (
            <span key={line} className={`my-1 h-4 rounded bg-soft ${width}`} />
          ))}
        </div>
        <div className="card-price">
          <span className="my-1 block h-9 w-3/4 rounded bg-soft" />
        </div>
      </div>
    ))}
  </Cards>
)

/** Draws the building on its land, to scale, so the square metres become something to see. */
export function SizePlan({ p }: { p: Property }) {
  const ground = footprint(p.building_size, p.floors)
  const largest = Math.max(p.land_size, ground)
  if (largest === 0) return null
  const side = (area: number) => Math.sqrt(area / largest) * 100
  const land = side(p.land_size)
  const building = side(ground)
  const tall = p.floors > 1 ? `${p.building_size} m² dalam ${p.floors} lantai` : `${p.building_size} m²`
  const summary = [p.building_size > 0 && `Bangunan ${tall}`, p.land_size > 0 && `tanah ${p.land_size.toLocaleString('id-ID')} m²`].filter(Boolean).join(', ')
  return (
    <figure className="flex flex-wrap items-end gap-6">
      <svg viewBox="-3 -3 106 106" className="w-44 shrink-0" role="img" aria-label={`Denah berskala: ${summary}`}>
        {p.land_size > 0 && <rect x="0" y={100 - land} width={land} height={land} className="fill-soft stroke-link" strokeWidth="1.5" strokeDasharray="4 3" />}
        {ground > 0 && <rect x="0" y={100 - building} width={building} height={building} className="fill-primary" />}
      </svg>
      <figcaption className="grid gap-2 text-sm">
        {ground > 0 && (
          <p className="flex items-center gap-2">
            <span className="size-4 bg-primary" /> Bangunan {tall}
          </p>
        )}
        {p.land_size > 0 && (
          <p className="flex items-center gap-2">
            <span className="size-4 border-[1.5px] border-dashed border-link bg-soft" /> Tanah {p.land_size.toLocaleString('id-ID')} m²
          </p>
        )}
        <p className="max-w-64 text-muted">
          Perbandingan luas, bukan bentuk aslinya.{p.floors > 1 && ' Tapak bangunan dihitung dari luas dibagi jumlah lantai.'}
        </p>
      </figcaption>
    </figure>
  )
}
