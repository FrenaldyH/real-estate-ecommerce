import assert from 'node:assert/strict'
import { test } from 'node:test'
import { footprint, rupiah, shortRupiah } from './format.ts'
import { translate } from './messages.ts'

test('prices use Indonesian separators', () => {
  assert.equal(rupiah(2500000000), 'Rp 2.500.000.000')
  assert.equal(shortRupiah(2500000000), 'Rp 2,5 miliar')
  assert.equal(shortRupiah(1350000000), 'Rp 1,35 miliar')
  assert.equal(shortRupiah(8500000), 'Rp 8,5 juta')
  assert.equal(shortRupiah(750000), 'Rp 750.000')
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
