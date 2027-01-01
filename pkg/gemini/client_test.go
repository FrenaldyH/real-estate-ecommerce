package gemini

import (
	"errors"
	"testing"
)

func TestClientWithoutKeyIsOffButUsable(t *testing.T) {
	c, err := NewClient(t.Context(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.EmbedQuery(t.Context(), "halo"); !errors.Is(err, ErrNoKey) {
		t.Errorf("embed: got %v", err)
	}
	if _, err := c.Generate(t.Context(), "", nil, "halo"); !errors.Is(err, ErrNoKey) {
		t.Errorf("generate: got %v", err)
	}
}
