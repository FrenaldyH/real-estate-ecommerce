import { useState, type ReactNode } from 'react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router'
import { request } from '../api'
import { useSession } from '../session'
import { Form, Input, text } from '../ui'

const Narrow = ({ title, children }: { title: string; children: ReactNode }) => (
  <div className="mx-auto max-w-md">
    <title>{`${title} | RumahKu`}</title>
    <h1 className="mb-6 text-3xl">{title}</h1>
    {children}
  </div>
)

export function LoginPage() {
  const { user, login } = useSession()
  const state = useLocation().state as { from?: string } | null
  // Also runs right after a successful login, and leads back to where the visitor came from.
  if (user) return <Navigate to={state?.from ?? '/'} replace />
  return (
    <Narrow title="Masuk">
      <Form submit="Masuk" onSend={(f) => login(text(f, 'username') ?? '', String(f.get('password')))}>
        <Input label="Username" name="username" autoComplete="username" autoCapitalize="none" required maxLength={50} />
        <Input label="Password" name="password" type="password" autoComplete="current-password" required />
      </Form>
      <p className="mt-6">
        Belum punya akun?{' '}
        <Link to="/daftar" state={state} className="link">
          Daftar
        </Link>
      </p>
    </Narrow>
  )
}

export function RegisterPage() {
  const { user, login } = useSession()
  const state = useLocation().state as { from?: string } | null
  const navigate = useNavigate()
  const [nik, setNik] = useState('')
  if (user) return <Navigate to={state?.from ?? '/'} replace />

  const register = async (f: FormData) => {
    const [username, password] = [text(f, 'username') ?? '', String(f.get('password'))]
    await request('/user', 'POST', {
      username, password, nik, full_name: text(f, 'full_name'), email: text(f, 'email'), phone_number: text(f, 'phone_number'),
    })
    try {
      await login(username, password)
    } catch {
      await navigate('/masuk', { state }) // the account exists, only the automatic login failed
    }
  }
  return (
    <Narrow title="Daftar">
      <p className="mb-6 rounded-lg border-l-4 border-sun bg-mist p-4">
        Situs ini hanya contoh. <strong>Jangan isi NIK, nomor HP, atau password yang sungguhan.</strong>
      </p>
      <Form submit="Daftar" onSend={register}>
        <Input label="Nama lengkap" name="full_name" autoComplete="name" required maxLength={100} />
        <Input label="Username" name="username" autoComplete="username" autoCapitalize="none" required minLength={3} maxLength={50} pattern="[a-z0-9_]+" title="Huruf kecil, angka, dan garis bawah" hint="Huruf kecil, angka, dan garis bawah. Tidak bisa diubah nanti." />
        <Input label="Email" name="email" type="email" autoComplete="email" required maxLength={255} />
        <Input label="Nomor HP" name="phone_number" type="tel" required pattern="[0-9+]{7,20}" title="7 sampai 20 angka" defaultValue="080000000000" />
        <Input
          label="NIK (16 angka)"
          name="nik"
          inputMode="numeric"
          required
          pattern="[0-9]{16}"
          title="16 angka"
          value={nik}
          onChange={(e) => setNik(e.target.value)}
          hint={
            <button type="button" className="link cursor-pointer" onClick={() => setNik(sampleNik())}>
              Isi dengan angka acak
            </button>
          }
        />
        <Input label="Password" name="password" type="password" autoComplete="new-password" required minLength={8} maxLength={72} hint="Minimal 8 karakter." />
      </Form>
      <p className="mt-6">
        Sudah punya akun?{' '}
        <Link to="/masuk" state={state} className="link">
          Masuk
        </Link>
      </p>
    </Narrow>
  )
}

/** Sixteen digits that start with 00, which no real NIK does: the first two are a province code. */
const sampleNik = () => '00' + Array.from(crypto.getRandomValues(new Uint8Array(14)), (n) => n % 10).join('')
