import { useEffect, useState } from 'react'
import { Link, NavLink, Outlet, ScrollRestoration, useLocation, useNavigate } from 'react-router'
import { Chat } from './Chat'
import { useSession } from './session'
import { Icon } from './ui'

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
  const item = 'flex min-h-11 items-center rounded-lg px-3 font-semibold hover:bg-soft aria-[current=page]:text-link aria-[current=page]:underline aria-[current=page]:decoration-2 aria-[current=page]:underline-offset-8'

  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#isi" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:m-3 focus:rounded-lg focus:bg-surface focus:p-3">
        Langsung ke isi
      </a>
      <header className="border-b border-card-line bg-surface">
        <div className="wrap flex min-h-[60px] flex-wrap items-center gap-x-2 md:gap-x-3">
          <Link to="/" aria-label="RumahKu" className="mr-auto flex min-h-11 items-center text-[21px] font-bold">
            Rumah
            <span className="relative">
              K
              <svg viewBox="0 0 20 8" aria-hidden="true" className="absolute top-0 left-1/2 w-[18px] -translate-x-1/2">
                <path d="M2 6.5l8-5 8 5" className="fill-none stroke-accent" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
            </span>
            u
          </Link>
          <nav id="menu" aria-label="Menu utama" className={`${open ? 'flex' : 'hidden'} order-last w-full flex-col gap-1 pb-2 md:order-none md:flex md:w-auto md:flex-row md:pb-0`}>
            {links.map(([to, text]) => (
              <NavLink key={to} to={to} end={to === '/'} className={item}>
                {text}
              </NavLink>
            ))}
          </nav>
          <ThemeButton />
          {user ? (
            <button
              className="btn btn-quiet px-4"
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
              <Link to="/masuk" className="btn px-4">
                Masuk
              </Link>
            )
          )}
          <button className="btn btn-quiet px-3.5 md:hidden" aria-expanded={open} aria-controls="menu" onClick={() => setOpen(!open)}>
            {open ? 'Tutup' : 'Menu'}
          </button>
        </div>
      </header>

      {/* Only the search page has a part that fills the whole width.
          The minimum height keeps the footer below the screen, so it never jumps while a page loads. */}
      <main id="isi" className={`min-h-[calc(100dvh-61px)] flex-1 ${pathname === '/' ? '' : 'wrap py-8'}`}>
        <Outlet />
      </main>

      <footer className="border-t border-line bg-soft">
        <p className="wrap pt-8 pb-24 text-sm text-muted">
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

const MOON = 'M20 14.5A8.5 8.5 0 1 1 9.5 4a7 7 0 0 0 10.5 10.5z'
const SUN = 'M12 8a4 4 0 1 0 0 8 4 4 0 1 0 0-8M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.4 1.4M17.6 17.6L19 19M19 5l-1.4 1.4M6.4 17.6L5 19'

/** Switches between light and dark and remembers the choice. public/tema.js applies it on the next visit. */
function ThemeButton() {
  const [dark, setDark] = useState(document.documentElement.dataset.theme === 'gelap')
  const [used, setUsed] = useState(false) // the icon turns only after a click, not on every page load
  const change = () => {
    const theme = dark ? 'terang' : 'gelap'
    document.documentElement.dataset.theme = theme
    localStorage.setItem('rumahku-tema', theme)
    setDark(!dark)
    setUsed(true)
  }
  return (
    <button type="button" className="theme btn btn-quiet w-11 px-0" aria-label={dark ? 'Pakai mode terang' : 'Pakai mode gelap'} onClick={change}>
      <Icon key={String(dark)} d={dark ? SUN : MOON} className={`size-[22px] ${used ? 'swap' : ''}`} />
    </button>
  )
}
