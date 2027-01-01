import { Link } from 'react-router'
import { Empty } from '../ui'

/** Shown when a page crashes, instead of a blank screen or a stack trace. */
export function CrashPage() {
  return (
    <div className="mx-auto max-w-xl p-8">
      <Empty title="Halaman ini gagal ditampilkan">
        <a href="/" className="link">
          Kembali ke pencarian
        </a>
      </Empty>
    </div>
  )
}

export function NotFoundPage() {
  return (
    <Empty title="Halaman ini tidak ada">
      <title>Tidak ditemukan | RumahKu</title>
      <Link to="/" className="link">
        Kembali ke pencarian
      </Link>
    </Empty>
  )
}
