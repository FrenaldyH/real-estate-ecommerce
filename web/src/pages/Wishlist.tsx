import { Link } from 'react-router'
import { useApi, type WishlistItem } from '../api'
import { CardGrid } from '../property'
import { useSession } from '../session'
import { Empty, Loading, Problem } from '../ui'

export function WishlistPage() {
  const { data, error, reload } = useApi<WishlistItem[]>('/wishlist')
  const { saved } = useSession()
  // A card disappears as soon as its heart is switched off.
  const items = data?.map((w) => w.property).filter((p) => saved.has(p.id))
  return (
    <>
      <title>Wishlist | RumahKu</title>
      <h1 className="mb-6 text-3xl">Wishlist</h1>
      {error ? (
        <Problem error={error} retry={reload} />
      ) : !items ? (
        <Loading />
      ) : items.length === 0 ? (
        <Empty title="Belum ada yang disimpan">
          Tekan ikon hati di sebuah properti untuk menyimpannya.{' '}
          <Link to="/" className="link">
            Cari properti
          </Link>
        </Empty>
      ) : (
        <CardGrid items={items} />
      )}
    </>
  )
}
