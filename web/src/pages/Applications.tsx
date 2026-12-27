import { useState } from 'react'
import { request, useApi, type Agent } from '../api'
import { date, label } from '../format'
import { ConfirmButton, Empty, Loading, Problem, useAction, useToast } from '../ui'

/** The owner decides who may list properties. */
export function ApplicationsPage() {
  const { data, error, reload } = useApi<Agent[]>('/agent/applications')
  const [all, setAll] = useState(false)
  const toast = useToast()
  const reindex = useAction()
  const shown = data?.filter((a) => all || a.status === 'pending')

  const decide = async (a: Agent, status: 'approved' | 'rejected') => {
    await request(`/agent/${encodeURIComponent(a.user.username)}/status`, 'PUT', { status })
    toast(`${a.user.full_name}: ${label(status).toLowerCase()}.`)
    reload()
  }

  return (
    <>
      <title>Pengajuan agen | RumahKu</title>
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-3xl">Pengajuan agen</h1>
        <label className="flex min-h-11 items-center gap-3 font-medium">
          <input type="checkbox" className="size-5 accent-pine" checked={all} onChange={(e) => setAll(e.target.checked)} />
          Tampilkan yang sudah diputuskan
        </label>
      </div>
      {error ? (
        <Problem error={error} retry={reload} />
      ) : !shown ? (
        <Loading />
      ) : shown.length === 0 ? (
        <Empty title="Tidak ada pengajuan yang menunggu" />
      ) : (
        <ul className="grid gap-4">
          {shown.map((a) => (
            <li key={a.id} className="panel flex flex-wrap items-start justify-between gap-4">
              <div className="min-w-0 flex-1 basis-72">
                <h2 className="text-lg">
                  {a.user.full_name} <span className="text-base font-medium text-muted">@{a.user.username}</span>
                </h2>
                <p className="text-sm text-muted">
                  {label(a.status)} · diajukan {date(a.created_at)} · {a.user.phone_number} · SIUP4 {a.siup4 ?? 'tidak diisi'}
                </p>
                <p className="mt-2 break-words">{a.bio_description ?? 'Tanpa deskripsi.'}</p>
              </div>
              <div className="flex gap-3">
                {a.status !== 'rejected' && (
                  <ConfirmButton question={a.status === 'approved' ? `Cabut izin ${a.user.full_name}? Semua propertinya akan disembunyikan.` : `Tolak pengajuan ${a.user.full_name}?`} action={() => decide(a, 'rejected')}>
                    {a.status === 'approved' ? 'Cabut izin' : 'Tolak'}
                  </ConfirmButton>
                )}
                {a.status !== 'approved' && (
                  <ConfirmButton className="btn" question={`Setujui ${a.user.full_name} sebagai agen?`} action={() => decide(a, 'approved')}>
                    Setujui
                  </ConfirmButton>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}

      <section className="panel mt-10">
        <h2 className="text-lg">Pengetahuan chatbot</h2>
        <p className="mt-1 mb-4 text-muted">Diperbarui otomatis saat properti berubah. Bangun ulang kalau jawabannya tampak ketinggalan. Ini memakai kuota Gemini.</p>
        <button
          className="btn btn-quiet"
          disabled={reindex.busy}
          onClick={() =>
            void reindex.run(async () => {
              await request('/ai/reindex', 'POST')
              toast('Pengetahuan chatbot sudah dibangun ulang.')
            })
          }
        >
          {reindex.busy ? 'Membangun ulang…' : 'Bangun ulang'}
        </button>
        {reindex.error && (
          <p role="alert" className="mt-3 text-alert">
            {reindex.error}
          </p>
        )}
      </section>
    </>
  )
}
