// Turns stored values into the words and numbers shown on the pages.
export const rupiah = (n: number) => 'Rp ' + Math.round(n).toLocaleString('id-ID')

/** Short price for cards: 2500000000 becomes "Rp 2,5 miliar". */
export function shortRupiah(n: number): string {
  for (const [size, word] of [[1e12, 'triliun'], [1e9, 'miliar'], [1e6, 'juta']] as const) {
    if (n >= size) return `Rp ${(n / size).toLocaleString('id-ID', { maximumFractionDigits: 2 })} ${word}`
  }
  return rupiah(n)
}

/** Price per square metre of a sale. It names the area used, because land and building differ a lot. */
export function perMetre(price: number, land: number, building: number): string {
  const size = land || building
  if (!size) return ''
  return `${shortRupiah(Number((price / size).toPrecision(3)))}/m² ${land ? 'tanah' : 'bangunan'}`
}

export const rentUnit = (period?: string) => ({ Monthly: '/bulan', Yearly: '/tahun' })[period ?? ''] ?? ''

const labels: Record<string, string> = {
  available: 'Tersedia', sold: 'Terjual', rented: 'Tersewa', inactive: 'Tidak aktif',
  dijual: 'Dijual', disewa: 'Disewa',
  cash: 'Tunai', kpr: 'KPR', cash_bertahap: 'Tunai bertahap', all: 'Tunai, KPR, atau bertahap',
  Furnished: 'Berperabot lengkap', 'Semi Furnished': 'Berperabot sebagian', Unfurnished: 'Kosong',
  pending: 'Menunggu', approved: 'Disetujui', rejected: 'Ditolak',
}
export const label = (value: string) => labels[value] ?? value

export const date = (iso: string) =>
  new Date(iso).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })

/** The ground a building covers, estimated as its floor area divided by its floors. */
export const footprint = (building: number, floors: number) => building / Math.max(floors, 1)
