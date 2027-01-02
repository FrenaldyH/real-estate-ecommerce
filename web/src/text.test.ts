import assert from 'node:assert/strict'
import { test } from 'node:test'
import { footprint, perMetre, rupiah, shortRupiah } from './format.ts'
import { translate } from './messages.ts'

test('prices use Indonesian separators', () => {
  assert.equal(rupiah(2500000000), 'Rp 2.500.000.000')
  assert.equal(shortRupiah(2500000000), 'Rp 2,5 miliar')
  assert.equal(shortRupiah(1350000000), 'Rp 1,35 miliar')
  assert.equal(shortRupiah(8500000), 'Rp 8,5 juta')
  assert.equal(shortRupiah(750000), 'Rp 750.000')
})

test('price per square metre names the area it uses', () => {
  assert.equal(perMetre(2500000000, 150, 200), 'Rp 16,7 juta/m² tanah')
  assert.equal(perMetre(850000000, 0, 58), 'Rp 14,7 juta/m² bangunan')
  assert.equal(perMetre(50000000, 1000, 0), 'Rp 50.000/m² tanah')
  assert.equal(perMetre(50000000, 0, 0), '')
})

test('land without floors does not divide by zero', () => assert.equal(footprint(0, 0), 0))

test('errors say what to fix', () => {
  assert.equal(translate(400, 'Email is already registered'), 'Email ini sudah terdaftar.')
  assert.equal(
    translate(400, "Key: 'X.NIK' Error:Field validation for 'NIK' failed on the 'len' tag\nKey: 'X.Email' Error:Field validation for 'Email' failed on the 'email' tag"),
    'Periksa lagi: NIK, email.',
  )
  assert.equal(translate(429, 'too many requests'), 'Terlalu banyak percobaan. Tunggu satu menit, lalu coba lagi.')
  assert.match(translate(500, 'pq: connection refused'), /kesalahan di server/)
})
