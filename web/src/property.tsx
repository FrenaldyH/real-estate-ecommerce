// Pieces that show a property in more than one page.
import { Link, useNavigate } from 'react-router'
import { ApiError, type Facility, type Listing, type Property } from './api'
import { footprint, label, rentUnit, shortRupiah } from './format'
import { useSession } from './session'
import { useToast } from './ui'

/** The wishlist returns full properties, while the search returns short ones; cards accept both. */
type CardData = Listing | Property

const cover = (p: CardData) => ('primary_image' in p ? p.primary_image : 'images' in p ? p.images?.[0] : undefined)
const amount = (facilities: Facility[] | undefined, name: string) => facilities?.find((f) => f.facility_type.name === name)?.amount

export function Photo({ src, alt, className = '' }: { src?: string; alt: string; className?: string }) {
  if (!src) return <div className={`grid place-items-center bg-mist text-sm text-muted ${className}`}>Belum ada foto</div>
  return <img src={src} alt={alt} loading="lazy" className={`bg-mist object-cover ${className}`} />
}

export function SaveButton({ id, title, className = '' }: { id: number; title: string; className?: string }) {
  const { user, saved, toggleSaved } = useSession()
  const navigate = useNavigate()
  const toast = useToast()
  const isSaved = saved.has(id)
  const click = async () => {
    if (!user) return navigate('/masuk', { state: { from: `/properti/${id}` } })
    try {
      await toggleSaved(id)
      toast(isSaved ? 'Dihapus dari wishlist.' : 'Disimpan ke wishlist.')
    } catch (e) {
      toast((e as ApiError).message)
    }
  }
  return (
    <button
      type="button"
      onClick={() => void click()}
      aria-pressed={isSaved}
      aria-label={`Simpan ${title} ke wishlist`}
      className={`grid size-11 cursor-pointer place-items-center rounded-full border border-line bg-white hover:bg-mist ${className}`}
    >
      <svg viewBox="0 0 24 24" className={`size-6 stroke-2 ${isSaved ? 'fill-alert stroke-alert' : 'fill-none stroke-ink'}`} aria-hidden="true">
        <path d="M12 20s-7.5-4.6-7.5-10A4.3 4.3 0 0 1 12 7.3 4.3 4.3 0 0 1 19.5 10c0 5.4-7.5 10-7.5 10z" strokeLinejoin="round" />
      </svg>
    </button>
  )
}

/** Price with its rent period. A long rent without a period would look like a sale. */
export function Price({ p, className = '' }: { p: CardData; className?: string }) {
  return (
    <p className={`font-extrabold tracking-tight ${className}`}>
      {shortRupiah(p.price)}
      <span className="text-[0.6em] font-semibold text-muted">{p.listing_type === 'disewa' && rentUnit(p.rent_period)}</span>
    </p>
  )
}

export function PropertyCard({ p }: { p: CardData }) {
  const facts = [
    p.building_size > 0 && `${p.building_size} m² bangunan`,
    p.land_size > 0 && `${p.land_size.toLocaleString('id-ID')} m² tanah`,
    amount(p.facilities, 'Kamar Tidur') && `${amount(p.facilities, 'Kamar Tidur')} kamar tidur`,
  ].filter(Boolean)
  return (
    <article className="group relative flex flex-col overflow-hidden rounded-xl border border-line bg-white">
      <div className="relative">
        <Photo src={cover(p)?.image_url} alt="" className="aspect-[4/3] w-full" />
        {p.status !== 'available' && (
          <p className="absolute inset-x-0 bottom-0 bg-ink/85 py-1.5 text-center text-sm font-bold text-white">{label(p.status)}</p>
        )}
      </div>
      <SaveButton id={p.id} title={p.title} className="absolute top-3 right-3 z-10" />
      <div className="flex flex-1 flex-col p-4">
        <p className="text-sm font-semibold text-pine">
          {p.property_type.name} {label(p.listing_type).toLowerCase()}
          {p.is_featured && <span className="ml-2 rounded bg-sun px-1.5 py-0.5 text-ink">Pilihan</span>}
        </p>
        <Price p={p} className="mt-1 text-2xl" />
        <h3 className="mt-1 leading-snug">
          {/* The link covers the whole card, except the heart above it. */}
          <Link to={`/properti/${p.id}`} className="after:absolute after:inset-0 group-hover:underline">
            {p.title}
          </Link>
        </h3>
        <p className="text-sm text-muted">
          {p.city}, {p.province}
        </p>
        <p className="mt-auto pt-3 text-sm">{facts.join(' · ')}</p>
      </div>
    </article>
  )
}

export const CardGrid = ({ items }: { items: CardData[] }) => (
  <div className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
    {items.map((p) => (
      <PropertyCard key={p.id} p={p} />
    ))}
  </div>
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
        {p.land_size > 0 && <rect x="0" y={100 - land} width={land} height={land} className="fill-mist stroke-pine" strokeWidth="1.5" strokeDasharray="4 3" />}
        {ground > 0 && <rect x="0" y={100 - building} width={building} height={building} className="fill-pine" />}
      </svg>
      <figcaption className="grid gap-2 text-sm">
        {ground > 0 && (
          <p className="flex items-center gap-2">
            <span className="size-4 bg-pine" /> Bangunan {tall}
          </p>
        )}
        {p.land_size > 0 && (
          <p className="flex items-center gap-2">
            <span className="size-4 border-[1.5px] border-dashed border-pine bg-mist" /> Tanah {p.land_size.toLocaleString('id-ID')} m²
          </p>
        )}
        <p className="max-w-64 text-muted">
          Perbandingan luas, bukan bentuk aslinya.{p.floors > 1 && ' Tapak bangunan dihitung dari luas dibagi jumlah lantai.'}
        </p>
      </figcaption>
    </figure>
  )
}
