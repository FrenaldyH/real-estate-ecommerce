import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { createBrowserRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import './index.css'
import { Layout } from './Layout'
import { AgentPage, AgentsPage } from './pages/Agents'
import { ApplicationsPage } from './pages/Applications'
import { LoginPage, RegisterPage } from './pages/Auth'
import { ListingEditPage, ListingNewPage, MyListingsPage } from './pages/MyListings'
import { CrashPage, NotFoundPage } from './pages/NotFound'
import { ProfilePage } from './pages/Profile'
import { PropertyPage } from './pages/Property'
import { SearchPage } from './pages/Search'
import { WishlistPage } from './pages/Wishlist'
import { Private, SessionProvider } from './session'
import { ToastProvider } from './ui'

const router = createBrowserRouter([
  {
    element: <Layout />,
    errorElement: <CrashPage />,
    children: [
      { path: '/', element: <SearchPage /> },
      { path: '/properti/:id', element: <PropertyPage /> },
      { path: '/agen', element: <AgentsPage /> },
      { path: '/agen/:username', element: <AgentPage /> },
      { path: '/masuk', element: <LoginPage /> },
      { path: '/daftar', element: <RegisterPage /> },
      { path: '/profil', element: <Private><ProfilePage /></Private> },
      { path: '/wishlist', element: <Private><WishlistPage /></Private> },
      { path: '/properti-saya', element: <Private role="agent"><MyListingsPage /></Private> },
      { path: '/properti-saya/baru', element: <Private role="agent"><ListingNewPage /></Private> },
      { path: '/properti-saya/:id', element: <Private role="agent"><ListingEditPage /></Private> },
      { path: '/pengajuan-agen', element: <Private role="owner"><ApplicationsPage /></Private> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ToastProvider>
      <SessionProvider>
        <RouterProvider router={router} />
      </SessionProvider>
    </ToastProvider>
  </StrictMode>,
)
