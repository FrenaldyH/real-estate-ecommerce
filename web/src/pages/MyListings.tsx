import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { request, useApi, type Agent, type Listing, type Named, type Property } from '../api'
import { label } from '../format'
import { Photo, Price } from '../property'
import { useSession } from '../session'
import { Checkbox, ConfirmButton, Empty, Form, Input, Loading, Problem, Select, text, Textarea, useToast } from '../ui'

export function MyListingsPage() {
  const { user } = useSession()
  const [page, setPage] = useState(1)
  const agent = useApi<Agent>(`/agent/${encodeURIComponent(user!.username)}`)
  const list = useApi<Listing[]>(agent.data ? `/property?agent=${agent.data.id}&status=all&sort=newest&limit=20&page=${page}` : null)
  const error = agent.error ?? list.error
  const pages = list.meta ? Math.ceil(list.meta.total / list.meta.limit) : 1
  return (
    <>
      <title>Properti saya | RumahKu</title>
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-3xl">Properti saya</h1>
        <Link to="/properti-saya/baru" className="btn">
          Tambah properti
        </Link>
      </div>
      {error ? (
        <Problem error={error} retry={agent.error ? agent.reload : list.reload} />
      ) : !list.data ? (
        <Loading />
      ) : list.data.length === 0 ? (
        <Empty title="Kamu belum memasang properti" />
      ) : (
        <ul className="divide-y divide-line border-y border-line">
          {list.data.map((p) => (
            <li key={p.id} className="flex flex-wrap items-center gap-4 py-4">
              <Photo src={p.primary_image?.image_url} alt="" className="h-20 w-28 rounded-lg" />
              <div className="min-w-0 flex-1 basis-56">
                <h2 className="text-base">
                  <Link to={`/properti/${p.id}`} className="hover:underline">
                    {p.title}
                  </Link>
                </h2>
                <Price p={p} />
                <p className="text-sm text-muted">
                  {p.city} · {label(p.status)}
                </p>
              </div>
              <Link to={`/properti-saya/${p.id}`} className="btn btn-quiet">
                Ubah
              </Link>
              <ConfirmButton
                question={`Hapus ${p.title}?`}
                action={async () => {
                  await request(`/property/${p.id}`, 'DELETE')
                  list.reload()
                }}
              >
                Hapus
              </ConfirmButton>
            </li>
          ))}
        </ul>
      )}
      {pages > 1 && (
        <div className="mt-6 flex items-center justify-center gap-4">
          <button className="btn btn-quiet" disabled={page <= 1} onClick={() => setPage(page - 1)}>
            Sebelumnya
          </button>
          Halaman {page} dari {pages}
          <button className="btn btn-quiet" disabled={page >= pages} onClick={() => setPage(page + 1)}>
            Berikutnya
          </button>
        </div>
      )}
    </>
  )
}

export function ListingNewPage() {
  const navigate = useNavigate()
  const toast = useToast()
  return (
    <div className="mx-auto max-w-3xl">
      <title>Tambah properti | RumahKu</title>
      <h1 className="mb-6 text-3xl">Tambah properti</h1>
      <PropertyForm
        submit="Simpan, lalu tambah foto"
        onSave={async (body) => {
          const { data } = await request<Property>('/property', 'POST', body)
          toast('Properti tersimpan. Sekarang tambahkan fotonya.')
          await navigate(`/properti-saya/${data.id}`, { replace: true })
        }}
      />
    </div>
  )
}

export function ListingEditPage() {
  const { id } = useParams()
  const { user } = useSession()
  const toast = useToast()
  const { data: p, error, reload } = useApi<Property>(`/property/${id}`)
  if (error) return <Problem error={error} retry={reload} />
  if (!p) return <Loading />
  if (p.agent?.user.username !== user!.username) return <Empty title="Properti ini bukan milikmu" />
  return (
    <div className="mx-auto grid max-w-3xl gap-6">
      <title>{`Ubah ${p.title} | RumahKu`}</title>
      <div>
        <h1 className="text-3xl">{p.title}</h1>
        <Link to={`/properti/${p.id}`} className="link">
          Lihat halamannya
        </Link>
      </div>
      <PhotoSection p={p} changed={reload} />
      <FacilitySection p={p} changed={reload} />
      <PropertyForm
        p={p}
        submit="Simpan perubahan"
        onSave={async (body) => {
          await request(`/property/${p.id}`, 'PUT', body)
          toast('Perubahan tersimpan.')
          reload()
        }}
      />
    </div>
  )
}

function PhotoSection({ p, changed }: { p: Property; changed: () => void }) {
  return (
    <section className="panel">
      <h2 className="mb-4 text-xl">Foto</h2>
      {p.images?.length ? (
        <ul className="mb-6 grid grid-cols-2 gap-4 sm:grid-cols-3">
          {p.images.map((photo, i) => (
            <li key={photo.id}>
              <Photo src={photo.image_url} alt={`Foto ${i + 1}`} className="aspect-[4/3] w-full rounded-lg" />
              <div className="mt-2 flex items-center justify-between gap-2 text-sm">
                <span className="font-semibold">{i === 0 && 'Sampul'}</span>
                <ConfirmButton
                  className="link cursor-pointer"
                  question="Hapus foto ini?"
                  action={async () => {
                    await request(`/property/${p.id}/image/${photo.id}`, 'DELETE')
                    changed()
                  }}
                >
                  Hapus
                </ConfirmButton>
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <p className="mb-4 text-muted">Belum ada foto. Properti dengan foto lebih mudah dikenali.</p>
      )}
      <Form
        submit="Tambah foto"
        onSend={async (f, form) => {
          await request(`/property/${p.id}/image`, 'POST', { image_url: text(f, 'url'), is_primary: f.has('cover') })
          form.reset()
          changed()
        }}
      >
        <Input label="Tautan foto" name="url" type="url" required maxLength={255} pattern="https://.+" title="Tautan yang diawali https://" placeholder="https://" hint="Unggah fotonya di tempat lain, lalu tempel tautan gambarnya." />
        <Checkbox label="Jadikan sampul" name="cover" />
      </Form>
    </section>
  )
}

function FacilitySection({ p, changed }: { p: Property; changed: () => void }) {
  const types = useApi<Named[]>('/facility-type')
  const used = new Set(p.facilities?.map((f) => f.facility_type.id))
  const free = types.data?.filter((t) => !used.has(t.id)) ?? []
  const path = `/property/${p.id}/facility`
  return (
    <section className="panel">
      <h2 className="mb-4 text-xl">Fasilitas</h2>
      {types.error && <Problem error={types.error} retry={types.reload} />}
      <ul className="mb-6 divide-y divide-line">
        {(p.facilities ?? []).map((f) => (
          <li key={f.id} className="flex flex-wrap items-end justify-between gap-3 py-3">
            <Form
              className="flex flex-1 flex-wrap items-end gap-3"
              submit="Simpan"
              onSend={async (d) => {
                await request(`${path}/${f.id}`, 'PUT', { amount: Number(d.get('amount')) })
                changed()
              }}
              extra={
                <ConfirmButton
                  question={`Hapus ${f.facility_type.name}?`}
                  action={async () => {
                    await request(`${path}/${f.id}`, 'DELETE')
                    changed()
                  }}
                >
                  Hapus
                </ConfirmButton>
              }
            >
              <Input label={f.facility_type.name} name="amount" type="number" required min={1} max={99} defaultValue={f.amount} />
            </Form>
          </li>
        ))}
      </ul>
      {free.length > 0 && (
        <Form
          key={free.length}
          className="grid items-end gap-4 sm:grid-cols-[1fr_8rem_auto]"
          submit="Tambah fasilitas"
          onSend={async (f) => {
            await request(path, 'POST', { facility_type_id: Number(f.get('type')), amount: Number(f.get('amount')) })
            changed()
          }}
        >
          <Select label="Fasilitas" name="type" options={free.map((t) => [t.id, t.name])} />
          <Input label="Jumlah" name="amount" type="number" required min={1} max={99} defaultValue={1} />
        </Form>
      )}
    </section>
  )
}

/** The same form creates and edits a property. It always sends every field. */
function PropertyForm({ p, submit, onSave }: { p?: Property; submit: string; onSave: (body: object) => Promise<void> }) {
  const types = useApi<Named[]>('/property-type')
  const [listingType, setListingType] = useState<string>(p?.listing_type ?? 'dijual')
  const [typeId, setTypeId] = useState(p?.property_type.id ?? 0)
  if (types.error) return <Problem error={types.error} retry={types.reload} />
  if (!types.data) return <Loading />
  const chosen = typeId || types.data[0]!.id
  const isLand = types.data.find((t) => t.id === chosen)?.name === 'Tanah'

  const send = (f: FormData) => {
    const number = (name: string) => Number(f.get(name) ?? 0)
    return onSave({
      property_type_id: chosen,
      title: text(f, 'title'),
      description: text(f, 'description'),
      price: number('price'),
      address: text(f, 'address'),
      city: text(f, 'city'),
      province: text(f, 'province'),
      listing_type: listingType,
      rent_period: listingType === 'disewa' ? f.get('rent_period') : '-',
      payment_method: f.get('payment_method'),
      certificate: f.get('certificate'),
      facing_direction: text(f, 'facing_direction') ?? (p ? '' : undefined), // empty text clears an old value
      land_size: number('land_size'),
      is_negotiable: f.has('is_negotiable'),
      has_car_access: f.has('has_car_access'),
      imb_pbb: f.has('imb_pbb'),
      // Land has no building, so those fields are hidden and sent as empty.
      building_size: number('building_size'),
      floors: number('floors'),
      year_built: number('year_built'),
      electrical_power: number('electrical_power'),
      furnishing: isLand ? 'Unfurnished' : f.get('furnishing'),
      ...(p && { status: f.get('status') }),
    })
  }

  return (
    <section className="panel">
      <h2 className="mb-4 text-xl">Data properti</h2>
      <Form submit={submit} onSend={send} className="grid items-start gap-4 sm:grid-cols-2">
        <div className="col-span-full">
          <Input label="Judul" name="title" required minLength={10} maxLength={255} defaultValue={p?.title} />
        </div>
        <Select label="Tipe" value={chosen} onChange={(e) => setTypeId(Number(e.target.value))} options={types.data.map((t) => [t.id, t.name])} />
        {p ? (
          <Select label="Status" name="status" defaultValue={p.status} options={(['available', 'sold', 'rented', 'inactive'] as const).map((s) => [s, label(s)])} hint="Tidak aktif menyembunyikan properti dari pencarian." />
        ) : (
          <span className="hidden sm:block" />
        )}
        <Select label="Dijual atau disewa" value={listingType} onChange={(e) => setListingType(e.target.value)} options={[['dijual', 'Dijual'], ['disewa', 'Disewa']]} />
        {listingType === 'disewa' ? (
          <Select label="Harga sewa per" name="rent_period" defaultValue={p?.rent_period} options={[['Monthly', 'Bulan'], ['Yearly', 'Tahun']]} />
        ) : (
          <span className="hidden sm:block" />
        )}
        <Input label="Harga (Rp)" name="price" type="number" required min={1} max={999999999999999} inputMode="numeric" defaultValue={p?.price} />
        <Select label="Pembayaran" name="payment_method" defaultValue={p?.payment_method} options={(['all', 'cash', 'kpr', 'cash_bertahap'] as const).map((m) => [m, label(m)])} />
        <div className="col-span-full">
          <Textarea label="Deskripsi" name="description" required minLength={20} defaultValue={p?.description} />
        </div>
        <div className="col-span-full">
          <Input label="Alamat" name="address" required minLength={10} maxLength={255} defaultValue={p?.address} />
        </div>
        <Input label="Kota atau kabupaten" name="city" required minLength={3} maxLength={100} defaultValue={p?.city} />
        <Input label="Provinsi" name="province" required minLength={3} maxLength={100} defaultValue={p?.province} />
        <Input label="Luas tanah (m²)" name="land_size" type="number" required min={isLand ? 1 : 0} max={10000000} defaultValue={p?.land_size} hint={isLand ? undefined : 'Isi 0 untuk apartemen.'} />
        <Select label="Sertifikat" name="certificate" defaultValue={p?.certificate} options={[['SHM', 'SHM'], ['HGB', 'HGB']]} />
        {!isLand && (
          <>
            <Input label="Luas bangunan (m²)" name="building_size" type="number" required min={1} max={10000000} defaultValue={p?.building_size} />
            <Input label="Jumlah lantai" name="floors" type="number" required min={1} max={200} defaultValue={p?.floors ?? 1} />
            <Input label="Tahun dibangun" name="year_built" type="number" required min={1901} max={new Date().getFullYear() + 5} defaultValue={p?.year_built || undefined} />
            <Input label="Daya listrik (VA)" name="electrical_power" type="number" required min={0} max={1000000} defaultValue={p?.electrical_power} />
            <Select label="Perabot" name="furnishing" defaultValue={p?.furnishing} options={['Unfurnished', 'Semi Furnished', 'Furnished'].map((v) => [v, label(v)])} />
          </>
        )}
        <Input label="Menghadap (boleh kosong)" name="facing_direction" minLength={2} maxLength={20} placeholder="Timur" defaultValue={p?.facing_direction} />
        <div className="col-span-full flex flex-wrap gap-x-8">
          <Checkbox label="Harga bisa ditawar" name="is_negotiable" defaultChecked={p?.is_negotiable} />
          <Checkbox label="Bisa dilewati mobil" name="has_car_access" defaultChecked={p?.has_car_access} />
          <Checkbox label="Dokumen IMB dan PBB ada" name="imb_pbb" defaultChecked={p?.imb_pbb} />
        </div>
      </Form>
    </section>
  )
}
