package config

import (
	"crypto/rand"
	"fmt"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/hash"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/helper"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"gorm.io/gorm"
)

// SeedCatalog makes sure the property and facility types exist.
// Agents pick from these lists, so the API needs them even without sample data.
func SeedCatalog(db *gorm.DB) error {
	for _, name := range []string{"Rumah", "Apartemen", "Ruko", "Tanah", "Villa"} {
		if err := db.Where("name = ?", name).FirstOrCreate(&model.PropertyType{Name: name}).Error; err != nil {
			return err
		}
	}
	for _, name := range []string{"Kamar Tidur", "Kamar Mandi", "Garasi", "Kolam Renang", "Taman"} {
		if err := db.Where("name = ?", name).FirstOrCreate(&model.FacilityType{Name: name}).Error; err != nil {
			return err
		}
	}
	return nil
}

// SeedSample fills an empty database with made-up users and listings, and never touches existing data.
// Without a password the sample accounts get random ones, so nobody can log in to them.
func SeedSample(db *gorm.DB, password string) error {
	var listings int64
	if err := db.Unscoped().Model(&model.Property{}).Count(&listings).Error; err != nil || listings > 0 {
		return err
	}
	if password == "" {
		password = rand.Text()
	}
	hashed, err := hash.HashPassword(password)
	if err != nil {
		return err
	}
	// One transaction: a failure halfway leaves the database empty, so the next start tries again.
	return db.Transaction(func(tx *gorm.DB) error { return seedSample(tx, hashed) })
}

func seedSample(tx *gorm.DB, hashed string) error {
	// newUser builds an account that is clearly not a real person's.
	newUser := func(n int, username, name string, role model.UserRole) model.User {
		return model.User{
			NIK: fmt.Sprintf("%016d", n), Username: username, FullName: name, Role: role,
			Email: username + "@example.com", PhoneNumber: fmt.Sprintf("08000000%04d", n), Password: hashed,
		}
	}

	reviewers := []model.User{
		newUser(1, "budi_santoso", "Budi Santoso", model.RoleUser),
		newUser(2, "siti_rahma", "Siti Rahmawati", model.RoleUser),
	}
	if err := tx.Create(&reviewers).Error; err != nil {
		return err
	}
	agents := []model.Agent{
		{
			User:           newUser(3, "andi_wijaya", "Andi Wijaya", model.RoleAgent),
			BioDescription: helper.Ptr("Menangani rumah, apartemen, dan villa di Jabodetabek, Bandung, dan Bali."),
			SIUP4:          helper.Ptr("CONTOH-001"), Status: model.AgentApproved,
			Agency: &model.Agency{AgencyName: "Griya Contoh", Address: "Jl. Contoh No. 1, Jakarta", PhoneNumber: "080000001001", Email: "griya@example.com", NIB: "0000000000001"},
		},
		{
			User:           newUser(4, "dewi_kusuma", "Dewi Kusuma", model.RoleAgent),
			BioDescription: helper.Ptr("Fokus pada rumah, ruko, dan tanah di Surabaya, Malang, dan Semarang."),
			SIUP4:          helper.Ptr("CONTOH-002"), Status: model.AgentApproved,
			Agency: &model.Agency{AgencyName: "Tanah Contoh", Address: "Jl. Contoh No. 2, Surabaya", PhoneNumber: "080000001002", Email: "tanah@example.com", NIB: "0000000000002"},
		},
	}
	if err := tx.Create(&agents).Error; err != nil {
		return err
	}

	// Look up the catalog by name, so the sample does not depend on row order.
	var types []model.PropertyType
	var facilities []model.FacilityType
	if err := tx.Find(&types).Error; err != nil {
		return err
	}
	if err := tx.Find(&facilities).Error; err != nil {
		return err
	}
	typeID, facilityID := map[string]uint{}, map[string]uint{}
	for _, t := range types {
		typeID[t.Name] = t.ID
	}
	for _, f := range facilities {
		facilityID[f.Name] = f.ID
	}

	var properties []model.Property
	for _, s := range sampleListings() {
		p := s.property
		p.AgentID = agents[s.agent].ID
		p.PropertyTypeID = typeID[s.kind]
		if p.Status == "" {
			p.Status = model.StatusAvailable
		}
		if p.RentPeriod == "" {
			p.RentPeriod = "-"
		}
		for i, photo := range s.photos {
			p.Images = append(p.Images, model.PropertyImage{
				ImageURL:  "https://images.unsplash.com/photo-" + photo + "?w=800&q=80&auto=format&fit=crop",
				IsPrimary: i == 0, SortOrder: i + 1,
			})
		}
		for name, amount := range s.facilities {
			p.Facilities = append(p.Facilities, model.PropertyFacility{FacilityTypeID: facilityID[name], Amount: amount})
		}
		properties = append(properties, p)
	}
	if err := tx.Create(&properties).Error; err != nil {
		return err
	}

	reviews := []model.Review{
		{UserID: reviewers[0].ID, PropertyID: properties[0].ID, Rating: 5, Comment: helper.Ptr("Sesuai deskripsi, dan agennya cepat membalas.")},
		{UserID: reviewers[1].ID, PropertyID: properties[0].ID, Rating: 4, Comment: helper.Ptr("Lokasinya enak, harganya sedikit di atas perkiraan saya.")},
		{UserID: reviewers[0].ID, PropertyID: properties[1].ID, Rating: 4, Comment: helper.Ptr("Bersih dan dekat halte. Cocok untuk satu orang.")},
		{UserID: reviewers[1].ID, PropertyID: properties[2].ID, Rating: 3, Comment: helper.Ptr("Strategis, tetapi lantai tiga perlu dicat ulang.")},
		{UserID: reviewers[0].ID, PropertyID: properties[4].ID, Rating: 5, Comment: helper.Ptr("Pemandangan sawahnya bagus dan suasananya tenang.")},
	}
	if err := tx.Create(&reviews).Error; err != nil {
		return err
	}
	logger.Log.Info("Sample data created", "properties", len(properties))
	return nil
}

// sampleListing is a property plus the parts that live in other tables.
type sampleListing struct {
	agent      int // index in the agents slice
	kind       string
	photos     []string // Unsplash photo IDs; the first one is the cover
	facilities map[string]int
	property   model.Property
}

// sampleListings returns made-up properties. The chatbot evaluation asks questions about them,
// so update internal/chateval/questions.json when a fact here changes.
func sampleListings() []sampleListing {
	return []sampleListing{
		{0, "Rumah", []string{"1600585154340-be6161a56a0c", "1600566753190-17f0baa2a6c3", "1540518614846-7eded433c457"},
			map[string]int{"Kamar Tidur": 4, "Kamar Mandi": 3, "Garasi": 2, "Taman": 1},
			model.Property{
				Title:       "Rumah Modern Dua Lantai BSD City",
				Description: "Rumah dua lantai bergaya modern dengan ruang keluarga yang menyatu dengan taman belakang. Sekolah, stasiun, dan pusat belanja bisa dicapai dalam sepuluh menit.",
				Price:       2500000000, Address: "Jl. Contoh Anggrek No. 12, BSD City", City: "Tangerang", Province: "Banten",
				ListingType: model.ListingTypeSell, PaymentMethod: model.PaymentAll, IsNegotiable: true, FacingDirection: helper.Ptr("Timur"),
				HasCarAccess: true, ElectricalPower: 2200, LandSize: 150, BuildingSize: 200, Floors: 2,
				Certificate: "SHM", Furnishing: "Unfurnished", YearBuilt: 2020, IsFeatured: true, ImbPbb: true,
			}},
		{0, "Apartemen", []string{"1522708323590-d24dbb6b0267", "1556909114-f6e7ad7d3136"},
			map[string]int{"Kamar Tidur": 1, "Kamar Mandi": 1},
			model.Property{
				Title:       "Apartemen Studio Sudirman",
				Description: "Studio berperabot lengkap di kawasan perkantoran, lima menit jalan kaki ke halte. Cocok untuk satu orang yang bekerja di pusat kota.",
				Price:       8500000, Address: "Jl. Contoh Melati No. 55, Sudirman", City: "Jakarta Pusat", Province: "DKI Jakarta",
				ListingType: model.ListingTypeRent, RentPeriod: "Monthly", PaymentMethod: model.PaymentCash, FacingDirection: helper.Ptr("Barat"),
				HasCarAccess: true, ElectricalPower: 1300, BuildingSize: 35, Floors: 1,
				Certificate: "HGB", Furnishing: "Furnished", YearBuilt: 2019, IsFeatured: true, ImbPbb: true,
			}},
		{1, "Ruko", []string{"1486325212027-8081e485255e", "1441986300917-64674bd600d8"},
			map[string]int{"Kamar Mandi": 3, "Garasi": 1},
			model.Property{
				Title:       "Ruko Tiga Lantai Gubeng",
				Description: "Ruko tiga lantai di jalan utama dengan parkir depan untuk empat mobil. Lantai satu sudah dipakai sebagai toko, lantai dua dan tiga bisa menjadi kantor.",
				Price:       3800000000, Address: "Jl. Contoh Kenanga No. 33, Gubeng", City: "Surabaya", Province: "Jawa Timur",
				ListingType: model.ListingTypeSell, PaymentMethod: model.PaymentKPR, IsNegotiable: true,
				HasCarAccess: true, ElectricalPower: 5500, LandSize: 100, BuildingSize: 250, Floors: 3,
				Certificate: "SHM", Furnishing: "Unfurnished", YearBuilt: 2015, ImbPbb: true,
			}},
		{1, "Tanah", []string{"1500382017468-9049fed747ef"}, nil,
			model.Property{
				Title:       "Tanah Kavling Surabaya Barat",
				Description: "Kavling siap bangun di dalam perumahan dengan penjagaan 24 jam. Bentuknya persegi dan menghadap jalan selebar delapan meter.",
				Price:       1200000000, Address: "Jl. Contoh Dahlia Blok G No. 7", City: "Surabaya", Province: "Jawa Timur",
				ListingType: model.ListingTypeSell, PaymentMethod: model.PaymentCashBertahap, IsNegotiable: true,
				HasCarAccess: true, LandSize: 300, Certificate: "SHM", Furnishing: "Unfurnished",
			}},
		{0, "Villa", []string{"1537953773345-d172ccf13cf1", "1582268611958-ebfd161ef9cf"},
			map[string]int{"Kamar Tidur": 3, "Kamar Mandi": 3, "Kolam Renang": 1, "Taman": 1},
			model.Property{
				Title:       "Villa Pemandangan Sawah Ubud",
				Description: "Villa tenang dengan teras yang menghadap hamparan sawah. Jalan masuk terakhir hanya bisa dilewati sepeda motor.",
				Price:       450000000, Address: "Jl. Contoh Padi No. 99, Ubud", City: "Gianyar", Province: "Bali",
				ListingType: model.ListingTypeRent, RentPeriod: "Yearly", PaymentMethod: model.PaymentCash, FacingDirection: helper.Ptr("Selatan"),
				ElectricalPower: 4400, LandSize: 500, BuildingSize: 300, Floors: 2,
				Certificate: "SHM", Furnishing: "Furnished", YearBuilt: 2018, IsFeatured: true, ImbPbb: true,
			}},
		{1, "Rumah", []string{"1582268611958-ebfd161ef9cf", "1556909114-f6e7ad7d3136"},
			map[string]int{"Kamar Tidur": 3, "Kamar Mandi": 2, "Garasi": 1},
			model.Property{
				Title:       "Rumah Minimalis Sukolilo Dekat Kampus",
				Description: "Rumah minimalis di lingkungan tenang, sepuluh menit dari beberapa kampus. Dapur dan kamar mandi baru direnovasi tahun lalu.",
				Price:       1350000000, Address: "Jl. Contoh Cemara No. 8, Sukolilo", City: "Surabaya", Province: "Jawa Timur",
				ListingType: model.ListingTypeSell, PaymentMethod: model.PaymentKPR, IsNegotiable: true, FacingDirection: helper.Ptr("Utara"),
				HasCarAccess: true, ElectricalPower: 2200, LandSize: 105, BuildingSize: 90, Floors: 1,
				Certificate: "SHM", Furnishing: "Semi Furnished", YearBuilt: 2016, ImbPbb: true,
			}},
		{1, "Rumah", []string{"1600566753190-17f0baa2a6c3"},
			map[string]int{"Kamar Tidur": 2, "Kamar Mandi": 1},
			model.Property{
				Title:       "Rumah Kontrakan Dinoyo Malang",
				Description: "Rumah satu lantai berhawa sejuk, dekat pasar dan angkutan umum. Tersedia tempat parkir untuk tiga sepeda motor.",
				Price:       28000000, Address: "Jl. Contoh Pinus No. 21, Dinoyo", City: "Malang", Province: "Jawa Timur",
				ListingType: model.ListingTypeRent, RentPeriod: "Yearly", Status: model.StatusRented, PaymentMethod: model.PaymentCash,
				ElectricalPower: 900, LandSize: 72, BuildingSize: 54, Floors: 1,
				Certificate: "SHM", Furnishing: "Semi Furnished", YearBuilt: 2008, ImbPbb: true,
			}},
		{0, "Apartemen", []string{"1554995207-c18c203602cb", "1540518614846-7eded433c457"},
			map[string]int{"Kamar Tidur": 2, "Kamar Mandi": 1, "Kolam Renang": 1},
			model.Property{
				Title:       "Apartemen Dua Kamar Dago",
				Description: "Unit di lantai dua belas dengan pemandangan kota Bandung. Penghuni bisa memakai kolam renang dan ruang olahraga bersama.",
				Price:       850000000, Address: "Jl. Contoh Teratai No. 18, Dago", City: "Bandung", Province: "Jawa Barat",
				ListingType: model.ListingTypeSell, PaymentMethod: model.PaymentKPR, FacingDirection: helper.Ptr("Utara"),
				HasCarAccess: true, ElectricalPower: 2200, BuildingSize: 58, Floors: 1,
				Certificate: "HGB", Furnishing: "Semi Furnished", YearBuilt: 2021, ImbPbb: true,
			}},
		{1, "Ruko", []string{"1497366216548-37526070297c"},
			map[string]int{"Kamar Mandi": 2},
			model.Property{
				Title:       "Ruko Siap Pakai Semarang Tengah",
				Description: "Ruko dua lantai yang sudah ditata sebagai kantor, lengkap dengan sekat kaca dan jaringan internet.",
				Price:       120000000, Address: "Jl. Contoh Merpati No. 88", City: "Semarang", Province: "Jawa Tengah",
				ListingType: model.ListingTypeRent, RentPeriod: "Yearly", PaymentMethod: model.PaymentCash, IsNegotiable: true,
				HasCarAccess: true, ElectricalPower: 3500, LandSize: 75, BuildingSize: 140, Floors: 2,
				Certificate: "HGB", Furnishing: "Furnished", YearBuilt: 2014, ImbPbb: true,
			}},
		{0, "Tanah", []string{"1464822759023-fed622ff2c3b", "1500076656116-558758c991c1"}, nil,
			model.Property{
				Title:       "Tanah Kebun Lembang",
				Description: "Lahan kebun dengan udara sejuk dan sumber air sendiri. Cocok untuk rumah peristirahatan atau kebun sayur.",
				Price:       900000000, Address: "Jl. Contoh Kebun No. 5, Lembang", City: "Bandung Barat", Province: "Jawa Barat",
				ListingType: model.ListingTypeSell, PaymentMethod: model.PaymentCash, IsNegotiable: true,
				HasCarAccess: true, LandSize: 1000, Certificate: "SHM", Furnishing: "Unfurnished",
			}},
		{0, "Villa", []string{"1555400038-63f5ba517a47"},
			map[string]int{"Kamar Tidur": 4, "Kamar Mandi": 4, "Kolam Renang": 1, "Garasi": 1, "Taman": 1},
			model.Property{
				Title:       "Villa Canggu Dekat Pantai",
				Description: "Villa empat kamar, lima menit berkendara ke pantai. Saat ini disewakan harian dan dijual beserta seluruh perabotnya.",
				Price:       6200000000, Address: "Jl. Contoh Ombak No. 3, Canggu", City: "Badung", Province: "Bali",
				ListingType: model.ListingTypeSell, PaymentMethod: model.PaymentCashBertahap, FacingDirection: helper.Ptr("Barat"),
				HasCarAccess: true, ElectricalPower: 6600, LandSize: 400, BuildingSize: 320, Floors: 2,
				Certificate: "HGB", Furnishing: "Furnished", YearBuilt: 2022, ImbPbb: true,
			}},
		{0, "Rumah", []string{"1556909114-f6e7ad7d3136"},
			map[string]int{"Kamar Tidur": 3, "Kamar Mandi": 2, "Garasi": 1},
			model.Property{
				Title:       "Rumah Keluarga Margonda Depok",
				Description: "Rumah keluarga dengan dapur luas, lima belas menit jalan kaki ke stasiun.",
				Price:       1100000000, Address: "Jl. Contoh Mawar No. 40, Margonda", City: "Depok", Province: "Jawa Barat",
				ListingType: model.ListingTypeSell, Status: model.StatusSold, PaymentMethod: model.PaymentAll,
				HasCarAccess: true, ElectricalPower: 1300, LandSize: 98, BuildingSize: 110, Floors: 2,
				Certificate: "SHM", Furnishing: "Unfurnished", YearBuilt: 2012, ImbPbb: true,
			}},
	}
}
