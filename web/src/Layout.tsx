import { useEffect, useState } from 'react'
import { Link, NavLink, Outlet, ScrollRestoration, useLocation, useNavigate } from 'react-router'
import { Chat } from './Chat'
import { useSession } from './session'

/** Header, footer and chatbot around every page. */
export function Layout() {
  const { user, loading, logout } = useSession()
  const [open, setOpen] = useState(false)
  const { pathname } = useLocation()
  const navigate = useNavigate()
  useEffect(() => setOpen(false), [pathname]) // the phone menu closes after a choice

  const links: [string, string][] = [
    ['/', 'Cari properti'],
    ['/agen', 'Agen'],
    ...(user ? [['/wishlist', 'Wishlist'] as [string, string]] : []),
    ...(user?.role === 'agent' ? [['/properti-saya', 'Properti saya'] as [string, string]] : []),
    ...(user?.role === 'owner' ? [['/pengajuan-agen', 'Pengajuan agen'] as [string, string]] : []),
    ...(user ? [['/profil', 'Profil'] as [string, string]] : []),
  ]
  const item = 'flex min-h-11 items-center rounded-lg px-3 font-semibold hover:bg-mist aria-[current=page]:text-pine aria-[current=page]:underline aria-[current=page]:decoration-2 aria-[current=page]:underline-offset-8'

  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#isi" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:m-3 focus:rounded-lg focus:bg-white focus:p-3">
        Langsung ke isi
      </a>
      <header className="border-b border-line">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-x-6 px-4 py-2 sm:px-6">
          <Link to="/" className="flex min-h-11 items-center gap-2.5 text-xl font-extrabold tracking-tight">
            <img src="/icon.svg" alt="" className="size-8" />
            RumahKu
          </Link>
          <button className="btn btn-quiet md:hidden" aria-expanded={open} aria-controls="menu" onClick={() => setOpen(!open)}>
            {open ? 'Tutup' : 'Menu'}
          </button>
          <nav id="menu" aria-label="Menu utama" className={`${open ? 'flex' : 'hidden'} w-full flex-col gap-1 py-2 md:flex md:w-auto md:flex-row md:items-center md:py-0`}>
            {links.map(([to, text]) => (
              <NavLink key={to} to={to} end={to === '/'} className={item}>
                {text}
              </NavLink>
            ))}
            {user ? (
              <button
                className={`${item} cursor-pointer`}
                // Leave first: a private page would send a signed-out visitor to the login page.
                onClick={async () => {
                  await navigate('/', { flushSync: true })
                  logout()
                }}
              >
                Keluar
              </button>
            ) : (
              !loading && (
                <Link to="/masuk" className="btn md:ml-2">
                  Masuk
                </Link>
              )
            )}
          </nav>
        </div>
      </header>

      <main id="isi" className="mx-auto w-full max-w-7xl flex-1 px-4 py-8 sm:px-6">
        <Outlet />
      </main>

      <footer className="mt-12 border-t border-line bg-mist">
        <p className="mx-auto max-w-7xl px-4 py-8 pb-24 text-sm text-muted sm:px-6">
          RumahKu adalah proyek portofolio. Semua properti, agen, dan nomor telepon di sini adalah data contoh, bukan penawaran sungguhan. Foto dari Unsplash.
        </p>
      </footer>
      {/* A new key clears the conversation when another person signs in or out. */}
      {/* On form pages its button would cover the fields on a phone. */}
      {!/^\/(masuk|daftar|profil|properti-saya)/.test(pathname) && <Chat key={user?.id ?? 0} />}
      <ScrollRestoration />
    </div>
  )
}
