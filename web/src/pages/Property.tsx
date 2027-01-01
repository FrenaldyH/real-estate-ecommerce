import { useState } from 'react'
import { Link, useLocation, useParams } from 'react-router'
import { request, useApi, type Photo as PhotoData, type Property, type Review } from '../api'
import { date, label, rentUnit, rupiah } from '../format'
import { Photo, SaveButton, SizePlan } from '../property'
import { useSession } from '../session'
import { ConfirmButton, Empty, Form, Loading, Problem, text, Textarea, useToast } from '../ui'

export function PropertyPage() {
  const { id } = useParams()
  const { data: p, error, reload } = useApi<Property>(`/property/${id}`)
  if (error) return <Problem error={error} retry={error.status === 404 ? undefined : reload} />
  if (!p) return <Loading />

  const specs = [
    ['Sertifikat', p.certificate],
    ['Pembayaran', label(p.payment_method)],
    ['Perabot', p.building_size > 0 && label(p.furnishing)],
    ['Tahun dibangun', p.year_built || null],
    ['Daya listrik', p.electrical_power > 0 && `${p.electrical_power.toLocaleString('id-ID')} VA`],
    ['Menghadap', p.facing_direction],
    ['Akses mobil', p.has_car_access ? 'Ada' : 'Tidak ada'],
    ['Dokumen IMB dan PBB', p.imb_pbb ? 'Ada' : 'Belum ada'],
    ...(p.facilities ?? []).map((f) => [f.facility_type.name, f.amount]),
  ].filter(([, v]) => v) as [string, string | number][]

  return (
    <>
      <title>{`${p.title} | RumahKu`}</title>
      <Gallery photos={p.images ?? []} title={p.title} />
      <div className="mt-8 grid gap-10 lg:grid-cols-[1fr_22rem]">
        <div>
          <p className="font-semibold text-pine">
            {p.property_type.name} {label(p.listing_type).toLowerCase()}
          </p>
          <h1 className="mt-1 text-3xl sm:text-4xl">{p.title}</h1>
          <p className="mt-2 text-muted">
            {p.address}, {p.city}, {p.province}
          </p>
          <p className="mt-6 max-w-prose leading-relaxed whitespace-pre-line">{p.description}</p>

          <h2 className="mt-10 mb-4 text-xl">Ukuran</h2>
          <SizePlan p={p} />

          <h2 className="mt-10 mb-2 text-xl">Rincian</h2>
          <dl className="grid gap-x-10 sm:grid-cols-2">
            {specs.map(([name, v]) => (
              <div key={name} className="flex justify-between gap-4 border-b border-line py-3">
                <dt className="text-muted">{name}</dt>
                <dd className="text-right font-semibold">{v}</dd>
              </div>
            ))}
          </dl>
          <Reviews propertyId={p.id} />
        </div>

        <aside className="order-first lg:order-none">
          <div className="panel lg:sticky lg:top-6">
            {p.status !== 'available' && <p className="mb-3 rounded-lg bg-ink px-3 py-2 text-center font-bold text-white">{label(p.status)}</p>}
            <div className="flex items-start justify-between gap-3">
              <div>
                <p className="text-2xl font-extrabold tracking-tight">
                  {rupiah(p.price)}
                  <span className="text-base font-semibold text-muted">{p.listing_type === 'disewa' && rentUnit(p.rent_period)}</span>
                </p>
                <p className="mt-1 text-sm text-muted">{p.is_negotiable ? 'Harga bisa ditawar' : 'Harga tetap'}</p>
              </div>
              <SaveButton id={p.id} title={p.title} />
            </div>
            {p.agent && (
              <div className="mt-5 border-t border-line pt-5">
                <p className="text-sm text-muted">Agen</p>
                <Link to={`/agen/${encodeURIComponent(p.agent.user.username)}`} className="link text-lg">
                  {p.agent.user.full_name}
                </Link>
                {p.agent.agency && <p className="text-sm text-muted">{p.agent.agency.agency_name}</p>}
                {p.agent.user.phone_number && (
                  <a href={`tel:${p.agent.user.phone_number}`} className="btn mt-4 w-full">
                    Telepon {p.agent.user.phone_number}
                  </a>
                )}
              </div>
            )}
          </div>
        </aside>
      </div>
    </>
  )
}

function Gallery({ photos, title }: { photos: PhotoData[]; title: string }) {
  const [chosen, setChosen] = useState(0)
  const current = photos[chosen] ?? photos[0]
  return (
    <div className="grid gap-3">
      <Photo src={current?.image_url} alt={`Foto ${title}`} className="aspect-[4/3] max-h-[30rem] w-full rounded-xl sm:aspect-[16/7]" />
      {photos.length > 1 && (
        <div className="flex gap-3 overflow-x-auto p-1">
          {photos.map((photo, i) => (
            <button key={photo.id} onClick={() => setChosen(i)} aria-label={`Tampilkan foto ${i + 1}`} aria-pressed={photo === current} className="shrink-0 cursor-pointer rounded-lg aria-pressed:ring-3 aria-pressed:ring-pine">
              <Photo src={photo.image_url} alt="" className="h-16 w-24 rounded-lg" />
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

function Reviews({ propertyId }: { propertyId: number }) {
  const { user } = useSession()
  const { data, error, reload } = useApi<Review[]>(`/property/${propertyId}/review`)
  const toast = useToast()
  const location = useLocation()
  const mine = data?.find((r) => r.user_id === user?.id)
  const average = data?.length ? data.reduce((sum, r) => sum + r.rating, 0) / data.length : 0

  const save = async (form: FormData) => {
    const review = { rating: Number(form.get('rating')), comment: text(form, 'comment') }
    await (mine ? request(`/review/${propertyId}`, 'PUT', review) : request(`/property/${propertyId}/review`, 'POST', review))
    toast('Ulasan tersimpan.')
    reload()
  }

  return (
    <section className="mt-10">
      <h2 className="text-xl">
        Ulasan{data && data.length > 0 && ` (${average.toLocaleString('id-ID', { maximumFractionDigits: 1 })} dari 5)`}
      </h2>
      {error ? (
        <Problem error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : (
        <>
          {data.length === 0 && (
            <div className="mt-4">
              <Empty title="Belum ada ulasan" />
            </div>
          )}
          <ul className="divide-y divide-line">
            {data.map((r) => (
              <li key={r.id} className="py-4">
                <p className="flex flex-wrap items-center gap-x-3">
                  <span className="font-semibold">{r.user.full_name}</span>
                  <Stars n={r.rating} />
                  <span className="text-sm text-muted">{date(r.created_at)}</span>
                </p>
                {r.comment && <p className="mt-1 max-w-prose break-words">{r.comment}</p>}
              </li>
            ))}
          </ul>

          <div className="panel mt-6">
            {user ? (
              <>
                <h3 className="mb-4 text-lg">{mine ? 'Ubah ulasanmu' : 'Tulis ulasan'}</h3>
                <Form
                  key={mine?.id ?? 'new'}
                  onSend={save}
                  submit={mine ? 'Simpan perubahan' : 'Kirim ulasan'}
                  extra={
                    mine && (
                      <ConfirmButton
                        question="Hapus ulasanmu?"
                        action={async () => {
                          await request(`/review/${propertyId}`, 'DELETE')
                          reload()
                        }}
                      >
                        Hapus ulasan
                      </ConfirmButton>
                    )
                  }
                >
                  <fieldset>
                    <legend className="mb-1.5 text-sm font-semibold">Bintang</legend>
                    <div className="flex flex-wrap gap-2">
                      {[1, 2, 3, 4, 5].map((n) => (
                        <label key={n} className="grid min-h-11 min-w-11 cursor-pointer place-items-center rounded-lg border border-[#a9b5af] font-bold has-checked:border-ink has-checked:bg-sun has-focus-visible:outline-2 has-focus-visible:outline-pine">
                          <input type="radio" name="rating" value={n} required defaultChecked={mine?.rating === n} className="sr-only" />
                          {n}
                        </label>
                      ))}
                    </div>
                  </fieldset>
                  <Textarea label="Komentar (boleh kosong)" name="comment" minLength={10} maxLength={500} defaultValue={mine?.comment} hint="10 sampai 500 karakter." />
                </Form>
              </>
            ) : (
              <p>
                <Link to="/masuk" state={{ from: location.pathname }} className="link">
                  Masuk
                </Link>{' '}
                untuk menulis ulasan.
              </p>
            )}
          </div>
        </>
      )}
    </section>
  )
}

const Stars = ({ n }: { n: number }) => (
  <span role="img" aria-label={`${n} dari 5 bintang`} className="tracking-widest">
    <span aria-hidden="true" className="text-[#b97f00]">{'★'.repeat(n)}</span>
    <span aria-hidden="true" className="text-line">{'★'.repeat(5 - n)}</span>
  </span>
)
