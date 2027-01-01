package service

// The fixed texts the chatbot may answer from. They describe only what the site really does,
// so change them together with the feature they describe.

type knowledgeText struct {
	title   string
	content string
}

// staticFAQs answers one question each.
func staticFAQs() []knowledgeText {
	return []knowledgeText{
		{"Bagaimana cara menjadi agen di RumahKu?",
			"Daftar akun, buka halaman Profil, lalu isi formulir pengajuan agen. Pemilik situs memeriksa pengajuan itu. Setelah disetujui, menu Properti Saya langsung muncul tanpa perlu masuk ulang. Pengajuan yang ditolak boleh dikirim lagi."},
		{"Bagaimana cara memasang properti untuk dijual atau disewakan?",
			"Hanya agen yang sudah disetujui yang bisa memasang properti. Buka menu Properti Saya, pilih Tambah Properti, isi datanya, lalu tambahkan foto lewat tautan gambar."},
		{"Apakah RumahKu gratis?",
			"Ya. Mencari properti tidak perlu akun. Akun diperlukan untuk menyimpan properti ke wishlist, menulis ulasan, dan mengajukan diri sebagai agen."},
		{"Bagaimana cara menghubungi agen?",
			"Buka halaman detail properti. Nama dan nomor telepon agen ada di sana. Email agen tidak ditampilkan."},
		{"Apa arti dijual dan disewa?",
			"Dijual berarti kepemilikan berpindah ke pembeli. Disewa berarti properti dipakai selama jangka waktu tertentu, dengan harga per bulan atau per tahun yang tertulis di samping harga."},
		{"Apakah harga bisa ditawar?",
			"Tergantung penjual. Halaman detail menandai properti yang harganya bisa dinegosiasikan. Penawaran dibicarakan langsung dengan agennya."},
		{"Bagaimana cara menyimpan properti ke wishlist?",
			"Masuk ke akun, lalu tekan ikon hati di kartu atau halaman detail properti. Semua yang disimpan ada di menu Wishlist."},
		{"Bagaimana cara menulis ulasan?",
			"Masuk ke akun, buka halaman detail properti, lalu isi bintang dan komentar di bagian Ulasan. Satu akun hanya punya satu ulasan per properti, tetapi ulasan itu bisa diubah atau dihapus."},
		{"Bagaimana cara mencari properti?",
			"Di halaman pencarian, properti bisa disaring menurut kota, provinsi, tipe, dijual atau disewa, status, dan rentang harga. Semua saringan bisa digabung, dan hasilnya bisa diurutkan menurut harga atau yang terbaru."},
		{"Bagaimana cara mengubah profil atau mengganti password?",
			"Buka halaman Profil. Untuk mengganti password, password lama wajib diisi. Belum ada fitur untuk memulihkan password yang lupa."},
		{"Apa perbedaan SHM dan HGB?",
			"SHM (Sertifikat Hak Milik) adalah hak milik atas tanah tanpa batas waktu dan bisa diwariskan. HGB (Hak Guna Bangunan) adalah hak mendirikan dan memiliki bangunan di atas tanah yang bukan miliknya, dengan jangka waktu tertentu yang bisa diperpanjang."},
		{"Apa perbedaan tunai, KPR, dan tunai bertahap?",
			"Tunai berarti dibayar penuh sekaligus. KPR berarti bank membiayai pembelian dan pembeli mencicil ke bank. Tunai bertahap berarti pembeli mencicil langsung ke penjual tanpa bank. Syarat dan bunganya berbeda di setiap bank dan penjual."},
		{"Apa itu PPJB dan AJB?",
			"PPJB (Perjanjian Pengikatan Jual Beli) adalah perjanjian awal sebelum syarat jual beli lengkap. AJB (Akta Jual Beli) adalah akta pemindahan hak yang dibuat di hadapan PPAT dan menjadi dasar balik nama sertifikat."},
		{"Apa itu IMB, PBG, dan PBB?",
			"IMB adalah izin mendirikan bangunan, yang sekarang digantikan oleh PBG (Persetujuan Bangunan Gedung). PBB adalah Pajak Bumi dan Bangunan yang dibayar setiap tahun. Halaman detail menandai apakah dokumen IMB dan PBB tersedia."},
	}
}

// staticBusinessContext describes the site as a whole.
func staticBusinessContext() []knowledgeText {
	return []knowledgeText{
		{"Tentang RumahKu",
			"RumahKu adalah proyek portofolio berupa situs pencarian properti. Semua properti, agen, dan nomor telepon di dalamnya adalah data contoh, bukan penawaran sungguhan. Tidak ada pembayaran atau transaksi di situs ini."},
		{"Batas layanan RumahKu",
			"RumahKu tidak punya tim layanan pelanggan, nomor pusat bantuan, atau fitur pelaporan. RumahKu juga tidak menghitung cicilan KPR, menilai harga, dan memberi nasihat hukum atau investasi."},
		{"Jenis dan status properti",
			"Jenis properti: rumah, apartemen, ruko, tanah, dan villa. Status properti: tersedia, terjual, tersewa, atau tidak aktif. Properti yang tidak aktif disembunyikan dari pencarian."},
		{"Peran pengguna",
			"Pengguna biasa bisa menyimpan wishlist dan menulis ulasan. Agen juga bisa memasang dan mengelola propertinya sendiri. Pemilik situs memeriksa pengajuan agen dan memperbarui pengetahuan chatbot."},
		{"Langkah membeli atau menyewa properti",
			"Saring properti sesuai kebutuhan, simpan pilihan ke wishlist, hubungi agen lewat nomor di halaman detail, lihat propertinya langsung, lalu periksa sertifikat dan dokumennya sebelum menandatangani perjanjian apa pun."},
	}
}
