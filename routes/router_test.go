package routes_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/config"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/chateval"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/dto"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/repository"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/service"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/gemini"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/hash"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/jwt"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/routes"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const password = "rahasia-123"

// fakeLLM replaces Gemini. Set err to simulate an outage or an empty quota.
// Background index updates use it too, so the fields are guarded by a lock.
type fakeLLM struct {
	mu      sync.Mutex
	err     error
	prompt  string
	history []gemini.ChatMessage
}

// fail makes every following call return err; nil repairs it.
func (f *fakeLLM) fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

func (f *fakeLLM) EmbedDocument(context.Context, string, string) ([]float32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v := make([]float32, 3072)
	v[0] = 1
	return v, f.err
}

func (f *fakeLLM) EmbedQuery(ctx context.Context, q string) ([]float32, error) {
	return f.EmbedDocument(ctx, "", q)
}

func (f *fakeLLM) Generate(_ context.Context, prompt string, h []gemini.ChatMessage, _ string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompt, f.history = prompt, h
	return "jawaban", f.err
}

// app is one API instance backed by an empty test database.
type app struct {
	t   *testing.T
	db  *gorm.DB
	llm *fakeLLM
	ai  service.AIService
	r   *gin.Engine
}

// migrate runs once per test run, because checking every table takes a while.
var migrate sync.Once

// newApp connects to TEST_DATABASE_URL, empties every table, and builds the router.
func newApp(t *testing.T) *app {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	// The tests truncate tables, so refuse any database that is not clearly for tests.
	if !strings.Contains(dsn, "_test") {
		t.Fatal("TEST_DATABASE_URL must point to a database whose name contains _test")
	}
	t.Setenv("JWT_KEY", "test-key")
	t.Setenv("JWT_EXP", "60")
	gin.SetMode(gin.TestMode)
	hash.Cost = bcrypt.MinCost

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if conn, err := db.DB(); err == nil {
			conn.Close()
		}
	})
	config.DB = db
	migrate.Do(config.MigrateDB)
	if err := db.Exec(`TRUNCATE users, agents, agencies, property_types, facility_types, properties,
		property_images, property_facilities, reviews, wishlists, knowledge_chunks RESTART IDENTITY CASCADE`).Error; err != nil {
		t.Fatal(err)
	}
	db.Create(&model.PropertyType{Name: "Rumah"})
	db.Create(&model.FacilityType{Name: "Garasi"})

	llm := &fakeLLM{}
	ai := service.NewAIService(llm, repository.NewKnowledgeRepository(db), repository.NewPropertyRepository(db))
	t.Cleanup(ai.Wait) // runs before the connection closes
	return &app{t: t, db: db, llm: llm, ai: ai, r: routes.SetupRouter(db, ai)}
}

// call sends a JSON request and fails the test when the status differs from want.
func (a *app) call(method, path, token string, body any, want int) string {
	a.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			a.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	a.r.ServeHTTP(w, req)
	if w.Code != want {
		a.t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body)
	}
	return w.Body.String()
}

// data decodes the "data" object of a response.
func (a *app) data(body string) map[string]any {
	a.t.Helper()
	var res struct{ Data map[string]any }
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		a.t.Fatalf("not one valid JSON object: %v: %s", err, body)
	}
	return res.Data
}

// profile returns valid user data; n keeps NIK and email unique.
func profile(username string, n int) map[string]any {
	return map[string]any{
		"username": username, "full_name": "Nama " + username, "password": password,
		"nik": fmt.Sprintf("357800000000%04d", n), "email": fmt.Sprintf("u%d@example.com", n), "phone_number": "081234567890",
	}
}

func (a *app) login(username, pass string) string {
	a.t.Helper()
	body := a.call("POST", "/api/login", "", map[string]any{"username": username, "password": pass}, http.StatusOK)
	return a.data(body)["token"].(string)
}

// user registers an account and returns its token.
func (a *app) user(username string, n int) string {
	a.t.Helper()
	a.call("POST", "/api/user", "", profile(username, n), http.StatusCreated)
	return a.login(username, password)
}

// owner returns a token of the site owner. Its high ID leaves the numbering of other users alone.
func (a *app) owner() string {
	a.t.Helper()
	a.db.FirstOrCreate(&model.User{
		ID: 9000, NIK: "3578000000009000", Username: "pemilik", FullName: "Pemilik", Email: "u9000@example.com",
		PhoneNumber: "081234567890", Password: "x", Role: model.RoleOwner,
	}, 9000)
	token, err := jwt.GenerateToken("pemilik")
	if err != nil {
		a.t.Fatal(err)
	}
	return token
}

// agent registers an account, gets it approved as an agent, and returns its token.
func (a *app) agent(username string, n int) string {
	a.t.Helper()
	token := a.user(username, n)
	a.call("POST", "/api/agent", token, map[string]any{}, http.StatusCreated)
	a.call("PUT", "/api/agent/"+username+"/status", a.owner(), map[string]any{"status": "approved"}, http.StatusOK)
	return token
}

// property creates a listing and returns its API path.
func (a *app) property(token string) string {
	a.t.Helper()
	body := a.call("POST", "/api/property", token, map[string]any{
		"property_type_id": 1, "title": "Rumah dua lantai", "description": "Rumah nyaman dekat kampus.",
		"price": 500000000, "address": "Jalan Contoh Nomor 1", "city": "Surabaya", "province": "Jawa Timur",
		"listing_type": "dijual", "payment_method": "all", "land_size": 100, "building_size": 80, "floors": 2,
		"certificate": "SHM", "furnishing": "unfurnished", "year_built": 2020,
	}, http.StatusCreated)
	return fmt.Sprintf("/api/property/%v", a.data(body)["id"])
}

func TestPasswordStaysHashedAfterProfileUpdate(t *testing.T) {
	for _, role := range []string{"user", "agent"} {
		t.Run(role, func(t *testing.T) {
			a := newApp(t)
			token := map[string]func(string, int) string{"user": a.user, "agent": a.agent}[role]("budi", 1)
			change := func(old string, want int) {
				a.call("PUT", "/api/"+role+"/budi", token, map[string]any{"password": "sandi-baru-123", "old_password": old}, want)
			}
			change("", map[string]int{"user": http.StatusBadRequest, "agent": http.StatusUnprocessableEntity}[role])
			change("salah-sandi", http.StatusBadRequest)
			a.login("budi", password)
			change(password, http.StatusOK)

			var u model.User
			a.db.First(&u)
			if !strings.HasPrefix(u.Password, "$2") {
				t.Fatalf("password is not a bcrypt hash: %q", u.Password)
			}
			a.login("budi", "sandi-baru-123")
		})
	}
}

// bcrypt refuses more than 72 bytes; the old agent update then stored an empty password.
func TestTooLongPasswordIsRejected(t *testing.T) {
	a := newApp(t)
	token := a.agent("budi", 1)
	p := map[string]any{"old_password": password, "password": strings.Repeat("a", 80)}
	a.call("PUT", "/api/agent/budi", token, p, http.StatusUnprocessableEntity)
	p["password"] = strings.Repeat("é", 40) // 40 characters but 80 bytes
	a.call("PUT", "/api/agent/budi", token, p, http.StatusBadRequest)
	a.login("budi", password)
}

func TestProfileUpdateKeepsFieldsThatWereNotSent(t *testing.T) {
	for _, role := range []string{"user", "agent"} {
		t.Run(role, func(t *testing.T) {
			a := newApp(t)
			token := map[string]func(string, int) string{"user": a.user, "agent": a.agent}[role]("budi", 1)
			a.user("siti", 2)
			d := a.data(a.call("PUT", "/api/"+role+"/budi", token, map[string]any{"phone_number": "089999999999"}, http.StatusOK))
			if d["phone_number"] != "089999999999" || d["email"] != "u1@example.com" || d["full_name"] != "Nama budi" {
				t.Errorf("partial update is wrong: %v", d)
			}
			a.login("budi", password)
			a.call("PUT", "/api/"+role+"/budi", token, map[string]any{"email": "u1@example.com"}, http.StatusOK)
			if body := a.call("PUT", "/api/"+role+"/budi", token, map[string]any{"email": "u2@example.com"}, http.StatusBadRequest); !strings.Contains(body, "already") {
				t.Errorf("a taken email needs a clear message: %s", body)
			}
		})
	}
}

func TestAgentNeedsApproval(t *testing.T) {
	a := newApp(t)
	owner, andi, budi := a.owner(), a.user("andi", 1), a.user("budi", 2)
	decide := func(token, status string, want int) {
		t.Helper()
		a.call("PUT", "/api/agent/andi/status", token, map[string]any{"status": status}, want)
	}
	listing := map[string]any{} // empty on purpose: 403 comes before validation
	a.call("POST", "/api/agent", andi, map[string]any{"siup4": "SIUP-001"}, http.StatusCreated)
	a.call("POST", "/api/agent", andi, map[string]any{}, http.StatusBadRequest)
	a.call("POST", "/api/agent", owner, map[string]any{}, http.StatusBadRequest)

	// A pending application is visible only to the applicant and the owner.
	a.call("POST", "/api/property", andi, listing, http.StatusForbidden)
	a.call("GET", "/api/agent/andi", "", nil, http.StatusNotFound)
	a.call("GET", "/api/agent/andi", budi, nil, http.StatusNotFound)
	if d := a.data(a.call("GET", "/api/agent/andi", andi, nil, http.StatusOK)); d["status"] != "pending" {
		t.Errorf("want pending, got %v", d["status"])
	}
	if body := a.call("GET", "/api/agent", "", nil, http.StatusOK); strings.Contains(body, "andi") {
		t.Errorf("a pending agent is listed: %s", body)
	}
	a.call("GET", "/api/agent/applications", budi, nil, http.StatusForbidden)
	if body := a.call("GET", "/api/agent/applications", owner, nil, http.StatusOK); !strings.Contains(body, "SIUP-001") {
		t.Errorf("the application is missing: %s", body)
	}

	decide("", "approved", http.StatusUnauthorized)
	decide(andi, "approved", http.StatusForbidden)
	decide(owner, "pending", http.StatusUnprocessableEntity)

	// A rejected user may apply again.
	decide(owner, "rejected", http.StatusOK)
	a.call("POST", "/api/agent", andi, map[string]any{"siup4": "SIUP-001"}, http.StatusCreated)

	// Approval works at once, with the token from before.
	decide(owner, "approved", http.StatusOK)
	prop := a.property(andi)
	if ids, _ := a.search(""); len(ids) != 1 {
		t.Errorf("want 1 listing, got %v", ids)
	}

	// So does taking the role away; the listings disappear with it.
	decide(owner, "rejected", http.StatusOK)
	a.call("POST", "/api/property", andi, listing, http.StatusForbidden)
	a.call("GET", prop, "", nil, http.StatusNotFound)
	if ids, _ := a.search("status=all"); len(ids) != 0 {
		t.Errorf("listings of a rejected agent are visible: %v", ids)
	}
	a.call("PUT", "/api/agent/budi/status", owner, map[string]any{"status": "approved"}, http.StatusBadRequest)
}

func TestDeletedAccountLosesItsRole(t *testing.T) {
	a := newApp(t)
	andi := a.agent("andi", 1)
	a.property(andi)
	a.call("DELETE", "/api/user", andi, nil, http.StatusOK)
	a.call("POST", "/api/property", andi, map[string]any{}, http.StatusUnauthorized)
	if ids, _ := a.search("status=all"); len(ids) != 0 {
		t.Errorf("listings of a deleted account are visible: %v", ids)
	}
}

func TestPrivateDataIsNotPublic(t *testing.T) {
	a := newApp(t)
	agent, reviewer := a.agent("andi", 1), a.user("budi", 2)
	prop := a.property(agent)
	a.call("POST", prop+"/review", reviewer, map[string]any{"rating": 5}, http.StatusCreated)

	guest := a.user("tamu", 3)
	for _, path := range []string{"/api/user", "/api/user/budi", "/api/user/andi", "/api/agent", "/api/agent/top", "/api/agent/andi", prop, prop + "/review"} {
		for name, token := range map[string]string{"anonymous": "", "other user": guest} {
			body := a.call("GET", path, token, nil, http.StatusOK)
			if strings.Contains(body, "357800000000") || strings.Contains(body, "@example.com") {
				t.Errorf("%s leaks private data to %s: %s", path, name, body)
			}
		}
	}
	if d := a.data(a.call("GET", "/api/user/budi", reviewer, nil, http.StatusOK)); d["email"] != "u2@example.com" {
		t.Errorf("owner must still see the full profile, got %v", d)
	}
}

func TestAgentProfileIncludesContact(t *testing.T) {
	a := newApp(t)
	a.agent("andi", 1)
	u := a.data(a.call("GET", "/api/agent/andi", "", nil, http.StatusOK))["user"].(map[string]any)
	if u["full_name"] != "Nama andi" || u["phone_number"] != "081234567890" {
		t.Errorf("agent contact is missing: %v", u)
	}
}

func TestPropertyUpdateOnlyTouchesAllowedFields(t *testing.T) {
	a := newApp(t)
	andi, dewi := a.agent("andi", 1), a.agent("dewi", 2)
	prop := a.property(andi)

	// Unknown and protected fields are ignored, real ones are saved, false and 0 included.
	d := a.data(a.call("PUT", prop, andi, map[string]any{
		"agent_id": 2, "id": 99, "is_featured": true, "price": 450000000, "status": "sold", "is_negotiable": true, "land_size": 120, "imb_pbb": true,
	}, http.StatusOK))
	if d["agent_id"] != 1.0 || d["is_featured"] != false {
		t.Errorf("protected fields changed: %v", d)
	}
	if d["price"] != 450000000.0 || d["status"] != "sold" || d["is_negotiable"] != true || d["land_size"] != 120.0 || d["imb_pbb"] != true {
		t.Errorf("allowed fields were not saved: %v", d)
	}
	if d = a.data(a.call("PUT", prop, andi, map[string]any{"is_negotiable": false}, http.StatusOK)); d["is_negotiable"] != false || d["price"] != 450000000.0 {
		t.Errorf("partial update is wrong: %v", d)
	}

	a.call("PUT", prop, andi, map[string]any{"price": -5}, http.StatusBadRequest)
	a.call("PUT", prop, andi, map[string]any{"status": "gratis"}, http.StatusBadRequest)
	a.call("PUT", prop, dewi, map[string]any{"price": 1}, http.StatusForbidden)
	a.call("DELETE", prop, dewi, nil, http.StatusForbidden)
	a.call("PUT", prop, a.user("budi", 3), map[string]any{"price": 1}, http.StatusForbidden)
	a.call("PUT", prop, "", map[string]any{"price": 1}, http.StatusUnauthorized)
}

// search returns the ids on one page and the total number of matches.
func (a *app) search(query string) ([]int, int) {
	a.t.Helper()
	var res struct {
		Data []struct{ ID int }
		Meta struct{ Total int }
	}
	body := a.call("GET", "/api/property?"+query, "", nil, http.StatusOK)
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		a.t.Fatal(err)
	}
	ids := []int{}
	for _, p := range res.Data {
		ids = append(ids, p.ID)
	}
	return ids, res.Meta.Total
}

func TestPropertySearch(t *testing.T) {
	a := newApp(t)
	andi, dewi := a.agent("andi", 1), a.agent("dewi", 2)
	set := func(token string, changes map[string]any) {
		a.call("PUT", a.property(token), token, changes, http.StatusOK)
	}
	set(andi, map[string]any{"city": "Bandung", "price": 100})                       // 1
	set(andi, map[string]any{"city": "Bandung", "price": 300})                       // 2
	set(dewi, map[string]any{"city": "Jakarta Barat", "price": 200})                 // 3
	set(dewi, map[string]any{"city": "Bandung", "price": 200, "status": "sold"})     // 4
	set(dewi, map[string]any{"city": "Bandung", "price": 200, "status": "inactive"}) // 5

	for _, tc := range []struct {
		query string
		want  []int
		total int
	}{
		{"", []int{4, 3, 2, 1}, 4},
		{"city=bandung&min=150", []int{4, 2}, 2},
		{"city=bandung&min=150&max=250&status=sold", []int{4}, 1},
		{"city=jakarta", []int{3}, 1},
		{"city=%25", []int{}, 0},
		{"q=rumah+BANDUNG", []int{4, 2, 1}, 3}, // words may match different columns
		{"q=jalan+contoh&min=250", []int{2}, 1},
		{"q=jakarta+disewa", []int{}, 0},
		{"q=%25", []int{}, 0},
		{"type=Rumah&listing-type=dijual&sort=price-asc", []int{1, 4, 3, 2}, 4},
		{"type=Kastil", []int{}, 0},
		{"agent=2&status=all", []int{5, 4, 3}, 3},
		{"limit=3&page=2", []int{1}, 4},
		{"limit=3&page=9", []int{}, 4},
	} {
		if ids, total := a.search(tc.query); !slices.Equal(ids, tc.want) || total != tc.total {
			t.Errorf("%q: got %v of %d, want %v of %d", tc.query, ids, total, tc.want, tc.total)
		}
	}
	for _, bad := range []string{"min=abc", "min=-1", "min=5&max=1", "status=gratis", "page=0", "limit=51", "sort=id"} {
		a.call("GET", "/api/property?"+bad, "", nil, http.StatusUnprocessableEntity)
	}
}

func TestSuggestions(t *testing.T) {
	a := newApp(t)
	andi, dewi := a.agent("andi", 1), a.agent("dewi", 2)
	a.property(andi)
	a.property(andi)
	a.call("PUT", a.property(andi), andi, map[string]any{"city": "Malang"}, http.StatusOK)
	a.call("PUT", a.property(andi), andi, map[string]any{"status": "inactive"}, http.StatusOK)
	a.property(dewi)
	a.call("PUT", "/api/agent/dewi/status", a.owner(), map[string]any{"status": "rejected"}, http.StatusOK)

	ask := func(q string) (cities []string, properties []int) {
		t.Helper()
		var res struct{ Data dto.SuggestResponse }
		if err := json.Unmarshal([]byte(a.call("GET", "/api/property/suggest?q="+q, "", nil, http.StatusOK)), &res); err != nil {
			t.Fatal(err)
		}
		for _, c := range res.Data.Cities {
			cities = append(cities, fmt.Sprintf("%s %d", c.City, c.Total))
		}
		for _, p := range res.Data.Properties {
			properties = append(properties, int(p.ID))
		}
		return
	}
	for _, tc := range []struct {
		q          string
		cities     []string
		properties []int
	}{
		{"suraba", []string{"Surabaya 2"}, []int{2, 1}}, // not the hidden one, nor those of a rejected agent
		{"jawa", []string{"Surabaya 2", "Malang 1"}, []int{3, 2, 1}},
		{"%25%25", nil, nil},
	} {
		if cities, ids := ask(tc.q); !slices.Equal(cities, tc.cities) || !slices.Equal(ids, tc.properties) {
			t.Errorf("%q: got %v %v, want %v %v", tc.q, cities, ids, tc.cities, tc.properties)
		}
	}
	a.call("GET", "/api/property/suggest?q=a", "", nil, http.StatusUnprocessableEntity)
}

// Land has no building, floors or year, so zero must be accepted there.
func TestLandCanBeListed(t *testing.T) {
	a := newApp(t)
	land := map[string]any{
		"property_type_id": 1, "title": "Tanah kavling contoh", "description": "Tanah kosong siap bangun.",
		"price": 900000000, "address": "Jalan Contoh Nomor 2", "city": "Surabaya", "province": "Jawa Timur",
		"listing_type": "dijual", "payment_method": "cash", "land_size": 300, "building_size": 0, "floors": 0,
		"certificate": "SHM", "furnishing": "Unfurnished", "year_built": 0,
	}
	andi := a.agent("andi", 1)
	d := a.data(a.call("POST", "/api/property", andi, land, http.StatusCreated))
	a.call("PUT", fmt.Sprintf("/api/property/%v", d["id"]), andi, map[string]any{"year_built": 0}, http.StatusOK)
	land["rent_period"] = "setiap purnama"
	a.call("POST", "/api/property", andi, land, http.StatusBadRequest)
}

func TestPropertyDetailShowsAgentContact(t *testing.T) {
	a := newApp(t)
	d := a.data(a.call("GET", a.property(a.agent("andi", 1)), "", nil, http.StatusOK))
	agent, ok := d["agent"].(map[string]any)
	if !ok || agent["user"].(map[string]any)["phone_number"] != "081234567890" {
		t.Errorf("agent contact is missing: %v", d["agent"])
	}
}

func TestDeletePropertyImage(t *testing.T) {
	a := newApp(t)
	andi, dewi := a.agent("andi", 1), a.agent("dewi", 2)
	prop, other := a.property(andi), a.property(dewi)
	add := func(path, token string) string {
		d := a.data(a.call("POST", path+"/image", token, map[string]any{"image_url": "https://example.com/a.jpg"}, http.StatusCreated))
		return fmt.Sprintf("/image/%v", d["id"])
	}
	add(prop, andi)
	img, theirs := add(prop, andi), add(other, dewi)
	a.call("DELETE", prop+theirs, andi, nil, http.StatusInternalServerError)
	a.call("DELETE", prop+img, andi, nil, http.StatusOK)
	var left int64
	a.db.Model(&model.PropertyImage{}).Count(&left)
	if left != 2 {
		t.Errorf("want 2 images left, got %d", left)
	}
}

// Cards show exactly one cover: the photo marked last, or simply the first photo.
func TestCoverPhoto(t *testing.T) {
	a := newApp(t)
	andi := a.agent("andi", 1)
	prop := a.property(andi)
	add := func(url string, cover bool, want int) {
		t.Helper()
		a.call("POST", prop+"/image", andi, map[string]any{"image_url": url, "is_primary": cover}, want)
	}
	cover := func() string {
		var res struct {
			Data []struct {
				PrimaryImage struct {
					ImageURL string `json:"image_url"`
				} `json:"primary_image"`
			}
		}
		if err := json.Unmarshal([]byte(a.call("GET", "/api/property", "", nil, http.StatusOK)), &res); err != nil {
			t.Fatal(err)
		}
		return res.Data[0].PrimaryImage.ImageURL
	}
	for _, step := range []struct {
		url    string
		marked bool
		want   string
	}{
		{"https://example.com/1.jpg", false, "https://example.com/1.jpg"},
		{"https://example.com/2.jpg", true, "https://example.com/2.jpg"},
		{"https://example.com/3.jpg", true, "https://example.com/3.jpg"},
		{"https://example.com/4.jpg", false, "https://example.com/3.jpg"},
	} {
		add(step.url, step.marked, http.StatusCreated)
		if got := cover(); got != step.want {
			t.Errorf("after %s: cover is %q, want %q", step.url, got, step.want)
		}
	}
	add("javascript:alert(1)", false, http.StatusBadRequest)
	add("https://example.com/"+strings.Repeat("a", 250), false, http.StatusBadRequest)
}

func TestReviewUpdate(t *testing.T) {
	a := newApp(t)
	prop, budi := a.property(a.agent("andi", 1)), a.user("budi", 2)
	a.call("POST", prop+"/review", budi, map[string]any{"rating": 2}, http.StatusCreated)
	a.call("POST", prop+"/review", budi, map[string]any{"rating": 2}, http.StatusUnprocessableEntity)
	if d := a.data(a.call("PUT", "/api/review/1", budi, map[string]any{"rating": 5}, http.StatusOK)); d["rating"] != 5.0 {
		t.Errorf("rating was not saved: %v", d)
	}
}

func TestWishlistCanBeAddedAgain(t *testing.T) {
	a := newApp(t)
	andi := a.agent("andi", 1)
	prop := a.property(andi)
	budi := a.user("budi", 2)
	item := map[string]any{"property_id": 1}
	a.call("POST", "/api/wishlist", budi, item, http.StatusCreated)
	a.call("POST", "/api/wishlist", budi, item, http.StatusUnprocessableEntity)
	a.call("DELETE", "/api/wishlist/1", budi, nil, http.StatusOK)
	a.call("POST", "/api/wishlist", budi, item, http.StatusCreated)

	// A deleted listing leaves the wishlist instead of becoming an empty card.
	if body := a.call("GET", "/api/wishlist", budi, nil, http.StatusOK); !strings.Contains(body, "Rumah dua lantai") {
		t.Errorf("the wishlist is empty: %s", body)
	}
	a.call("DELETE", prop, andi, nil, http.StatusOK)
	if body := a.call("GET", "/api/wishlist", budi, nil, http.StatusOK); !strings.Contains(body, `"data":[]`) {
		t.Errorf("a deleted listing is still in the wishlist: %s", body)
	}
}

func TestCatalogRepositoriesUpdateTheirOwnTable(t *testing.T) {
	a := newApp(t)
	a.db.Create(&model.Agency{AgencyName: "Lama", Address: "x", PhoneNumber: "1", Email: "a@example.com", NIB: "1"})
	name := map[string]any{"name": "Baru"}
	if err := repository.NewFacilityTypeRepository(a.db).Update(1, name); err != nil {
		t.Error("facility type:", err)
	}
	if err := repository.NewPropertyTypeRepository(a.db).Update(1, name); err != nil {
		t.Error("property type:", err)
	}
	if err := repository.NewAgencyRepository(a.db).Update(1, map[string]any{"agency_name": "Baru"}); err != nil {
		t.Error("agency:", err)
	}
}

func TestDeletedRowsDoNotBlockNewOnes(t *testing.T) {
	a := newApp(t)
	andi := a.agent("andi", 1)
	prop := a.property(andi)
	facility := map[string]any{"facility_type_id": 1, "amount": 1}
	a.call("POST", prop+"/facility", andi, facility, http.StatusCreated)
	a.call("DELETE", prop+"/facility/1", andi, nil, http.StatusOK)
	a.call("POST", prop+"/facility", andi, facility, http.StatusCreated)

	// Leaving the agent role gives the user role back, and joining again works.
	a.call("DELETE", "/api/agent", andi, nil, http.StatusOK)
	var u model.User
	a.db.First(&u)
	if u.Role != model.RoleUser {
		t.Errorf("role is still %q", u.Role)
	}
	a.call("POST", "/api/agent", andi, map[string]any{}, http.StatusCreated)

	// The same person can register again, but an old username stays reserved: tokens
	// identify users by username, so a new owner would inherit the old tokens.
	a.call("DELETE", "/api/user", andi, nil, http.StatusOK)
	a.call("POST", "/api/user", "", profile("andi", 1), http.StatusInternalServerError)
	a.call("POST", "/api/user", "", profile("andi_baru", 1), http.StatusCreated)
}

func TestUnknownUserReturnsOneResponse(t *testing.T) {
	a := newApp(t)
	a.data(a.call("GET", "/api/user/tidak_ada", "", nil, http.StatusNotFound))
}

func TestIndexSurvivesLLMFailure(t *testing.T) {
	a := newApp(t)
	a.property(a.agent("andi", 1))
	count := func() (n int64) {
		a.db.Model(&model.KnowledgeChunk{}).Count(&n)
		return n
	}
	index := func() {
		a.ai.IndexBusinessContext(t.Context())
		a.ai.IndexFAQ(t.Context())
		a.ai.IndexProperties(t.Context())
	}
	index()
	before := count()
	a.llm.fail(errors.New("quota exceeded"))
	index()
	if before == 0 || count() != before {
		t.Errorf("knowledge went from %d to %d chunks", before, count())
	}
	a.llm.fail(nil)
	index()
	if count() != before {
		t.Errorf("re-index duplicated chunks: %d to %d", before, count())
	}
}

// The create-owner command makes an account that can log in and use the owner pages.
func TestCreateOwner(t *testing.T) {
	a := newApp(t)
	_, err := service.NewUserService(repository.NewUserRepository(a.db)).CreateOwner(dto.CreateUserRequest{
		NIK: "0000000000000009", Username: "bos", FullName: "Bos", Email: "bos@example.com", PhoneNumber: "080000000009", Password: password,
	})
	if err != nil {
		t.Fatal(err)
	}
	a.call("GET", "/api/agent/applications", a.login("bos", password), nil, http.StatusOK)
}

// The chatbot must know about a change without a full re-index, and forget hidden listings.
func TestChatbotFollowsPropertyChanges(t *testing.T) {
	a := newApp(t)
	andi := a.agent("andi", 1)
	prop := a.property(andi)
	// knows reports whether the text reached the model as reference material.
	knows := func(text string) bool {
		t.Helper()
		a.ai.Wait()
		a.call("POST", "/api/ai/chat", "", map[string]any{"message": "halo"}, http.StatusOK)
		return strings.Contains(a.llm.prompt, text)
	}
	if !knows("Harga: Rp 500.000.000\n") {
		t.Error("a new listing is unknown")
	}
	a.call("PUT", prop, andi, map[string]any{"price": 450000000}, http.StatusOK)
	a.call("POST", prop+"/facility", andi, map[string]any{"facility_type_id": 1, "amount": 2}, http.StatusCreated)
	if !knows("Harga: Rp 450.000.000\n") || !knows("Garasi (2)") || knows("500.000.000\n") {
		t.Error("the changes are unknown:", a.llm.prompt)
	}

	a.call("PUT", prop, andi, map[string]any{"status": "inactive"}, http.StatusOK)
	if knows("Rumah dua lantai") {
		t.Error("an inactive listing is still used")
	}
	a.call("PUT", prop, andi, map[string]any{"status": "available"}, http.StatusOK)
	if !knows("Rumah dua lantai") {
		t.Error("the listing did not come back")
	}
	a.call("PUT", "/api/agent/andi/status", a.owner(), map[string]any{"status": "rejected"}, http.StatusOK)
	if knows("Rumah dua lantai") {
		t.Error("a listing of a rejected agent is still used")
	}
	a.call("PUT", "/api/agent/andi/status", a.owner(), map[string]any{"status": "approved"}, http.StatusOK)

	a.call("DELETE", prop, andi, nil, http.StatusOK)
	a.ai.Wait()
	var chunks int64
	if a.db.Model(&model.KnowledgeChunk{}).Count(&chunks); chunks != 0 {
		t.Errorf("want no chunks after deleting the listing, got %d", chunks)
	}
}

// The evaluation is only as good as its answer key, so every expected fact must be in the knowledge base.
func TestEvaluationAnswerKeyMatchesTheData(t *testing.T) {
	a := newApp(t)
	err := errors.Join(config.SeedCatalog(a.db), config.SeedSample(a.db, ""),
		a.ai.IndexBusinessContext(t.Context()), a.ai.IndexFAQ(t.Context()), a.ai.IndexProperties(t.Context()))
	questions, err2 := chateval.Questions()
	if err != nil || err2 != nil || len(questions) != 40 {
		t.Fatal(err, err2, len(questions))
	}
	for _, q := range questions {
		if q.Refuse {
			continue
		}
		var texts []string
		a.db.Model(&model.KnowledgeChunk{}).Where("title IN ?", q.Sources).Pluck("title || ' ' || content", &texts)
		if len(texts) != len(q.Sources) || len(q.Facts) == 0 {
			t.Errorf("%s: found %d of %d sources", q.Question, len(texts), len(q.Sources))
		}
		for _, fact := range q.Facts {
			if !chateval.Contains(strings.Join(texts, " "), fact) {
				t.Errorf("%s: %q is not in the data", q.Question, fact)
			}
		}
	}
}

func TestReindexIsOwnerOnly(t *testing.T) {
	a := newApp(t)
	a.call("POST", "/api/ai/reindex", "", nil, http.StatusUnauthorized)
	a.call("POST", "/api/ai/reindex", a.user("budi", 1), nil, http.StatusForbidden)
	a.call("POST", "/api/ai/reindex", a.owner(), nil, http.StatusOK)
}

func TestChatLimits(t *testing.T) {
	a := newApp(t)
	chat := func(msg string, turns, want int) {
		t.Helper()
		var h []map[string]string
		for range turns {
			h = append(h, map[string]string{"role": "user", "content": "halo"})
		}
		a.call("POST", "/api/ai/chat", "", map[string]any{"message": msg, "history": h}, want)
	}
	chat("halo", 50, http.StatusOK)
	if len(a.llm.history) != 20 {
		t.Errorf("want the last 20 history messages, got %d", len(a.llm.history))
	}
	chat(strings.Repeat("a", 2001), 0, http.StatusBadRequest)
	for range 18 {
		chat("halo", 0, http.StatusOK)
	}
	chat("halo", 0, http.StatusTooManyRequests)
}

// Guessing passwords and mass registration are slowed down per IP.
func TestLoginAndRegistrationLimits(t *testing.T) {
	a := newApp(t)
	wrong := map[string]any{"username": "budi", "password": "salah"}
	for range 10 {
		a.call("POST", "/api/login", "", wrong, http.StatusUnauthorized)
	}
	a.call("POST", "/api/login", "", wrong, http.StatusTooManyRequests)
	for range 20 {
		a.call("POST", "/api/user", "", map[string]any{}, http.StatusBadRequest)
	}
	a.call("POST", "/api/user", "", map[string]any{}, http.StatusTooManyRequests)
}

func TestSampleDataNeverTouchesExistingData(t *testing.T) {
	a := newApp(t)
	seed := func(password string) (users, listings, photos int64) {
		t.Helper()
		if err := errors.Join(config.SeedCatalog(a.db), config.SeedSample(a.db, password)); err != nil {
			t.Fatal(err)
		}
		a.db.Model(&model.User{}).Count(&users)
		a.db.Model(&model.Property{}).Count(&listings)
		a.db.Model(&model.PropertyImage{}).Count(&photos)
		return
	}
	if users, listings, photos := seed(password); users != 4 || listings != 12 || photos < 12 {
		t.Fatalf("got %d users, %d listings, %d photos", users, listings, photos)
	}
	a.login("andi_wijaya", password)
	if _, total := a.search("status=all"); total != 12 {
		t.Errorf("want 12 visible listings, got %d", total)
	}

	// A second start changes nothing, even after the user deleted a listing.
	a.db.Delete(&model.Property{}, 1)
	if _, listings, _ := seed("sandi-lain"); listings != 11 {
		t.Errorf("want 11 listings, got %d", listings)
	}
	a.login("andi_wijaya", password)
}

// Gemini being down is not a bug in this server, so the status must say "try later".
func TestChatReportsOutage(t *testing.T) {
	a := newApp(t)
	a.llm.fail(errors.New("quota exceeded"))
	a.call("POST", "/api/ai/chat", "", map[string]any{"message": "halo"}, http.StatusServiceUnavailable)
}
