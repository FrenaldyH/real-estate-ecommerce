// Package chateval measures how well the chatbot answers a fixed list of questions about the sample data.
package chateval

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
)

//go:embed questions.json
var questionsJSON []byte

// Question is one test case. A question with Refuse has no answer in the knowledge base,
// so the only right reaction is to say so.
type Question struct {
	Question  string     `json:"question"`
	Sources   []string   `json:"sources"` // at least one of these titles must be retrieved
	Facts     [][]string `json:"facts"`   // each fact lists its accepted spellings
	Refuse    bool       `json:"refuse"`
	Forbidden []string   `json:"forbidden"` // an honest refusal must not contain these words
}

// Questions returns the built-in test cases.
func Questions() ([]Question, error) {
	var qs []Question
	return qs, json.Unmarshal(questionsJSON, &qs)
}

var separators = strings.NewReplacer(".", "", ",", "", "*", "", "(", "", ")", "", ":", "", "²", "2")

// Normalize removes formatting, so "Rp 2.500.000.000" and "**Rp 2500000000**" compare as equal.
func Normalize(s string) string {
	return strings.Join(strings.Fields(separators.Replace(strings.ToLower(s))), " ")
}

// Contains reports whether text has any of the accepted spellings.
func Contains(text string, spellings []string) bool {
	text = " " + Normalize(text) + " "
	for _, s := range spellings {
		// Only the start must be a word boundary, so "300 m" also matches "300 m2".
		if strings.Contains(text, " "+Normalize(s)) {
			return true
		}
	}
	return false
}

// refusal matches phrases such as "tidak tersedia" and "belum memiliki informasi".
// It is a word check, not real understanding, so read the printed answers as well.
var refusal = regexp.MustCompile(`\b(tidak|belum) (\w+ ){0,2}(ada|tersedia|punya|mempunyai|memiliki|menemukan|ditemukan|bisa|dapat|tahu|mengetahui|menghitung|menyediakan|mencantumkan|tercantum|disebutkan|menyebutkan)\b`)

// Result says what went right for one answer.
type Result struct{ Source, Answer bool }

// Check compares one answer and its retrieved titles with the expected ones.
func Check(q Question, answer string, retrieved []string) Result {
	if q.Refuse {
		return Result{Source: true, Answer: refusal.MatchString(Normalize(answer)) &&
			(len(q.Forbidden) == 0 || !Contains(answer, q.Forbidden))}
	}
	r := Result{Answer: true, Source: slices.ContainsFunc(q.Sources, func(s string) bool { return slices.Contains(retrieved, s) })}
	for _, fact := range q.Facts {
		r.Answer = r.Answer && Contains(answer, fact)
	}
	return r
}

// Run asks every question, waits between them to respect the API quota, and prints a report.
func Run(ctx context.Context, out io.Writer, qs []Question, delay time.Duration,
	ask func(ctx context.Context, question string) (answer string, sources []string, err error)) error {
	var answerable, sources, facts, unanswerable, refused int
	var total time.Duration
	for i, q := range qs {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		start := time.Now()
		answer, retrieved, err := ask(ctx, q.Question)
		if err != nil {
			return fmt.Errorf("pertanyaan %d: %w", i+1, err) // a partial score would mislead
		}
		total += time.Since(start)

		r := Check(q, answer, retrieved)
		if q.Refuse {
			unanswerable++
			refused += count(r.Answer)
		} else {
			answerable++
			sources += count(r.Source)
			facts += count(r.Answer)
		}
		mark := "OK   "
		if !r.Source || !r.Answer {
			mark = "SALAH"
		}
		fmt.Fprintf(out, "%s %2d. %s\n", mark, i+1, q.Question)
		if mark != "OK   " {
			fmt.Fprintf(out, "      sumber: %s\n      jawaban: %s\n", strings.Join(retrieved, "; "), strings.ReplaceAll(answer, "\n", " "))
		}
	}
	fmt.Fprintf(out, "\nSumber yang benar ditemukan : %d/%d\nFakta jawaban benar         : %d/%d\nMenolak dengan jujur        : %d/%d\nRata-rata waktu             : %s\n",
		sources, answerable, facts, answerable, refused, unanswerable, (total / time.Duration(max(len(qs), 1))).Round(time.Millisecond))
	return nil
}

func count(ok bool) int {
	if ok {
		return 1
	}
	return 0
}
