import { useNavigate } from 'react-router'
import { request, useApi, type Agent } from '../api'
import { useSession } from '../session'
import { ConfirmButton, Form, Input, Loading, Problem, text, Textarea, useToast } from '../ui'

export function ProfilePage() {
  const { user, refresh, logout } = useSession()
  const toast = useToast()
  const navigate = useNavigate()
  if (!user) return null // Private already guarantees a user
  const path = `/user/${encodeURIComponent(user.username)}`

  return (
    <div className="mx-auto grid max-w-2xl gap-6">
      <title>Profil | RumahKu</title>
      <h1 className="text-3xl">Profil {user.username}</h1>

      <section className="panel">
        <h2 className="mb-4 text-xl">Data diri</h2>
        <Form
          submit="Simpan"
          onSend={async (f) => {
            await request(path, 'PUT', { full_name: text(f, 'full_name'), email: text(f, 'email'), phone_number: text(f, 'phone_number') })
            await refresh()
            toast('Profil tersimpan.')
          }}
        >
          <Input label="Nama lengkap" name="full_name" required maxLength={100} defaultValue={user.full_name} />
          <Input label="Email" name="email" type="email" required maxLength={255} defaultValue={user.email} />
          <Input label="Nomor HP" name="phone_number" type="tel" required pattern="[0-9+]{7,20}" title="7 sampai 20 angka" defaultValue={user.phone_number} hint={user.role === 'agent' ? 'Terlihat oleh semua orang di properti dan halaman agenmu.' : 'Hanya terlihat olehmu.'} />
        </Form>
      </section>

      <section className="panel">
        <h2 className="mb-4 text-xl">Ganti password</h2>
        <Form
          submit="Ganti password"
          onSend={async (f, form) => {
            await request(path, 'PUT', { old_password: String(f.get('old')), password: String(f.get('new')) })
            form.reset()
            toast('Password sudah diganti.')
          }}
        >
          <Input label="Password lama" name="old" type="password" autoComplete="current-password" required />
          <Input label="Password baru" name="new" type="password" autoComplete="new-password" required minLength={8} maxLength={72} hint="Minimal 8 karakter." />
        </Form>
      </section>

      {user.role !== 'owner' && <AgentSection username={user.username} />}

      <section className="panel">
        <h2 className="mb-2 text-xl">Hapus akun</h2>
        <p className="mb-4 text-muted">Akun dan semua properti yang kamu pasang tidak bisa dibuka lagi. Username ini juga tidak bisa dipakai ulang.</p>
        <ConfirmButton
          question="Hapus akun ini selamanya?"
          action={async () => {
            await request('/user', 'DELETE')
            await navigate('/', { flushSync: true })
            logout()
          }}
        >
          Hapus akun
        </ConfirmButton>
      </section>
    </div>
  )
}

/** Application, waiting, rejected or agent profile, depending on the status. */
function AgentSection({ username }: { username: string }) {
  const { refresh } = useSession()
  const toast = useToast()
  const path = `/agent/${encodeURIComponent(username)}`
  const { data: agent, error, reload } = useApi<Agent>(path)
  if (error && error.status !== 404) return <Problem error={error} retry={reload} />
  if (!agent && !error) return <Loading />

  const changed = async (message: string) => {
    await refresh()
    reload()
    toast(message)
  }
  const fields = (
    <>
      <Textarea label="Deskripsi" name="bio" required minLength={10} maxLength={1000} defaultValue={agent?.bio_description} hint="Kota dan tipe properti yang kamu tangani." />
      <Input label="Nomor SIUP4 (boleh kosong)" name="siup4" minLength={5} maxLength={50} defaultValue={agent?.siup4} />
    </>
  )
  const body = (f: FormData) => ({ bio_description: text(f, 'bio'), siup4: text(f, 'siup4') })

  if (agent?.status === 'approved') {
    return (
      <section className="panel">
        <h2 className="mb-4 text-xl">Profil agen</h2>
        <Form
          submit="Simpan"
          onSend={async (f) => {
            await request(path, 'PUT', body(f))
            await changed('Profil agen tersimpan.')
          }}
          extra={
            <ConfirmButton
              question="Berhenti menjadi agen? Semua propertimu akan disembunyikan."
              action={async () => {
                await request('/agent', 'DELETE')
                await changed('Kamu bukan agen lagi.')
              }}
            >
              Berhenti jadi agen
            </ConfirmButton>
          }
        >
          {fields}
        </Form>
      </section>
    )
  }
  if (agent?.status === 'pending') {
    return (
      <section className="panel">
        <h2 className="mb-2 text-xl">Pengajuan agen sedang diperiksa</h2>
        <p className="mb-4 text-muted">Menu Properti saya muncul setelah pemilik situs menyetujuinya.</p>
        <div className="flex flex-wrap gap-3">
          <button className="btn btn-quiet" onClick={() => void changed('Status diperbarui.')}>
            Periksa status
          </button>
          <ConfirmButton
            question="Batalkan pengajuan agen?"
            action={async () => {
              await request('/agent', 'DELETE')
              await changed('Pengajuan dibatalkan.')
            }}
          >
            Batalkan pengajuan
          </ConfirmButton>
        </div>
      </section>
    )
  }
  return (
    <section className="panel">
      <h2 className="mb-2 text-xl">{agent ? 'Pengajuan agen ditolak' : 'Jadi agen'}</h2>
      <p className="mb-4 text-muted">{agent ? 'Perbaiki datanya, lalu kirim lagi.' : 'Agen bisa memasang properti. Pemilik situs memeriksa pengajuanmu dulu.'}</p>
      <Form
        submit="Kirim pengajuan"
        onSend={async (f) => {
          await request('/agent', 'POST', body(f))
          await changed('Pengajuan terkirim.')
        }}
      >
        {fields}
      </Form>
    </section>
  )
}
