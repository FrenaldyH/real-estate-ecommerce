// The API reports most errors in English; visitors read them in Indonesian.
const known: [RegExp, string][] = [
  [/email is already registered/i, 'Email ini sudah terdaftar.'],
  [/nik has already been registered/i, 'NIK ini sudah terdaftar.'],
  [/username is already registered/i, 'Username ini sudah dipakai.'],
  [/siup4 has already exist/i, 'Nomor SIUP4 ini sudah dipakai agen lain.'],
  [/old password is wrong/i, 'Password lama salah.'],
  [/already an agent/i, 'Pengajuanmu sudah terkirim.'],
  [/already in wishlist/i, 'Properti ini sudah ada di wishlist.'],
  [/already reviewed/i, 'Kamu sudah mengulas properti ini.'],
  [/min price cannot be greater/i, 'Harga minimum tidak boleh lebih besar dari harga maksimum.'],
  [/failed to add facility/i, 'Fasilitas ini sudah ada. Ubah jumlahnya saja.'],
]

const fields: Record<string, string> = {
  NIK: 'NIK', Username: 'username', FullName: 'nama lengkap', Email: 'email', PhoneNumber: 'nomor HP',
  Password: 'password', OldPassword: 'password lama', BioDescription: 'deskripsi', SIUP4: 'nomor SIUP4',
  Title: 'judul', Description: 'deskripsi', Price: 'harga', Address: 'alamat', City: 'kota', Province: 'provinsi',
  YearBuilt: 'tahun dibangun', ImageURL: 'tautan foto', Rating: 'bintang', Comment: 'komentar', Amount: 'jumlah',
  Message: 'pesan', PropertyTypeID: 'tipe properti', FacilityTypeID: 'fasilitas', Min: 'harga minimum', Max: 'harga maksimum',
}

const byStatus: Record<number, string> = {
  401: 'Username atau password salah.',
  403: 'Kamu tidak punya akses untuk ini.',
  404: 'Data tidak ditemukan.',
  429: 'Terlalu banyak percobaan. Tunggu satu menit, lalu coba lagi.',
  503: 'Chatbot sedang tidak tersedia. Coba lagi nanti.',
}

/** Turns an API error into a sentence that says what to fix. */
export function translate(status: number, error = ''): string {
  for (const [pattern, text] of known) if (pattern.test(error)) return text
  // Validation errors look like: Field validation for 'Email' failed on the 'email' tag
  const invalid = [...error.matchAll(/validation for '(\w+)'/g)].map((m) => fields[m[1]!] ?? m[1]!)
  if (invalid.length > 0) return `Periksa lagi: ${[...new Set(invalid)].join(', ')}.`
  return byStatus[status] ?? 'Terjadi kesalahan di server. Coba lagi sebentar lagi.'
}
