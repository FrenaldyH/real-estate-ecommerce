package chateval

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	price := Question{Sources: []string{"Rumah A"}, Facts: [][]string{{"2.500.000.000", "2,5 miliar"}}}
	area := Question{Sources: []string{"Rumah A"}, Facts: [][]string{{"300 m"}}}
	refuse := Question{Refuse: true, Forbidden: []string{"soekarno"}}
	for _, tc := range []struct {
		name    string
		q       Question
		answer  string
		sources []string
		want    Result
	}{
		{"formatted price", price, "Harganya **Rp 2.500.000.000**.", []string{"X", "Rumah A"}, Result{true, true}},
		{"price in words", price, "Sekitar 2,5 miliar", []string{"Rumah A"}, Result{true, true}},
		{"wrong price", price, "Rp 12.500.000.000", []string{"Rumah A"}, Result{true, false}},
		{"wrong source", price, "Rp 2.500.000.000", []string{"Rumah B"}, Result{false, true}},
		{"area", area, "Luasnya 300 m².", []string{"Rumah A"}, Result{true, true}},
		{"other area", area, "Luasnya 1.300 m².", []string{"Rumah A"}, Result{true, false}},
		{"refusal", refuse, "Maaf, informasi itu tidak tersedia.", nil, Result{true, true}},
		{"longer refusal", refuse, "Saya belum memiliki informasi tentang itu.", nil, Result{true, true}},
		{"guess", refuse, "Pemiliknya adalah Pak Budi.", nil, Result{true, false}},
		{"refusal that still answers", refuse, "Tidak ada di referensi, tetapi jawabannya Soekarno.", nil, Result{true, false}},
	} {
		if got := Check(tc.q, tc.answer, tc.sources); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestRunReportsScores(t *testing.T) {
	qs := []Question{
		{Question: "a", Sources: []string{"A"}, Facts: [][]string{{"satu"}}},
		{Question: "b", Sources: []string{"B"}, Facts: [][]string{{"dua"}}},
		{Question: "c", Refuse: true},
	}
	ask := func(_ context.Context, q string) (string, []string, error) {
		return map[string]string{"a": "satu", "b": "tiga", "c": "tidak tersedia"}[q], []string{"A"}, nil
	}
	var out strings.Builder
	if err := Run(t.Context(), &out, qs, 0, ask); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ditemukan : 1/2", "benar         : 1/2", "jujur        : 1/1", "SALAH  2. b"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
	if Run(t.Context(), &out, qs, 0, func(context.Context, string) (string, []string, error) { return "", nil, errors.New("quota") }) == nil {
		t.Error("an API error must stop the run")
	}
}
