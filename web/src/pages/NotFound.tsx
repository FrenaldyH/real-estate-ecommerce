import { Link } from 'react-router'
import { Empty } from '../ui'

/** Shown when a page crashes, instead of a blank screen or a stack trace. */
export function CrashPage() {
  return (
    <div className="mx-auto max-w-xl p-8">
      <Empty title={<h1 className="text-xl">Halaman ini gagal ditampilkan</h1>}>
        <a href="/" className="link">
          Kembali ke pencarian
        </a>
      </Empty>
    </div>
  )
}

export function NotFoundPage() {
  return (
    <Empty title={<h1 className="text-xl">Halaman ini tidak ada</h1>}>
      <title>Tidak ditemukan | RumahKu</title>
      <Link to="/" className="link">
        Kembali ke pencarian
      </Link>
    </Empty>
  )
}
