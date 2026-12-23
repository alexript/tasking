package storage

import (
	"bytes"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestNormalizeBodyText(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"text", "text"},
		{"text\n", "text"},
		{"text\n\n\n", "text"},
		{"line one\r\nline two\r\n", "line one\nline two"},
		{"a\n\nb", "a\n\nb"},
		{"\n", ""},
	}
	for _, item := range cases {
		if got := NormalizeBodyText(item.input); got != item.want {
			t.Fatalf("NormalizeBodyText(%q) = %q, want %q", item.input, got, item.want)
		}
	}
}

func TestEntityBodyRoundTripKeepsDescription(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	for _, body := range []string{"", "abc", "abc\n", "abc\n\n\n", "line one\nline two\n\n"} {
		entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", now)
		if err != nil {
			t.Fatal(err)
		}
		entity.Description = body
		data, err := MarshalEntity(entity)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := ParseEntity(data)
		if err != nil {
			t.Fatal(err)
		}
		if decoded.Description != NormalizeBodyText(body) {
			t.Fatalf("description round trip for %q = %q", body, decoded.Description)
		}
		canonical, err := MarshalEntity(decoded)
		if err != nil || !bytes.Equal(data, canonical) {
			t.Fatalf("round trip changed data for %q", body)
		}
		if decoded.Description != "" {
			if !bytes.HasSuffix(data, []byte("\n")) || bytes.HasSuffix(data[:len(data)-1], []byte("\n")) {
				t.Fatalf("body %q serialized without single trailing newline:\n%q", body, data)
			}
		}
	}
}

func TestRegressionPlanBodyRoundTripKeepsDescription(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	for _, body := range []string{"", "abc", "abc\n", "line one\nline two\n\n"} {
		plan, err := domain.NewRegressionPlan("TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", "Plan", body, now)
		if err != nil {
			t.Fatal(err)
		}
		data, err := MarshalRegressionPlan(plan)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := ParseRegressionPlan(data)
		if err != nil {
			t.Fatal(err)
		}
		if decoded.Description != NormalizeBodyText(body) {
			t.Fatalf("description round trip for %q = %q", body, decoded.Description)
		}
		canonical, err := MarshalRegressionPlan(decoded)
		if err != nil || !bytes.Equal(data, canonical) {
			t.Fatalf("round trip changed data for %q", body)
		}
	}
}

func TestDocumentBodyRoundTripKeepsContent(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	for _, body := range []string{"", "abc", "abc\n", "line one\nline two\n\n"} {
		document, err := domain.NewDocument("Notes", "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", now)
		if err != nil {
			t.Fatal(err)
		}
		document.Content = body
		data, err := MarshalDocument(document)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := ParseDocument(data)
		if err != nil {
			t.Fatal(err)
		}
		if decoded.Content != NormalizeBodyText(body) {
			t.Fatalf("content round trip for %q = %q", body, decoded.Content)
		}
		canonical, err := MarshalDocument(decoded)
		if err != nil || !bytes.Equal(data, canonical) {
			t.Fatalf("round trip changed data for %q", body)
		}
	}
}

func TestRegressionRunBodyRoundTripKeepsSummary(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	for _, body := range []string{"", "summary", "summary\n", "## Summary\n\nOne failure.\n\n"} {
		run, err := domain.NewRegressionRun("RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV", "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", "digest", nil, body, now)
		if err != nil {
			t.Fatal(err)
		}
		data, err := MarshalRegressionRun(run)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := ParseRegressionRun(data)
		if err != nil {
			t.Fatal(err)
		}
		if decoded.Summary != NormalizeBodyText(body) {
			t.Fatalf("summary round trip for %q = %q", body, decoded.Summary)
		}
		canonical, err := MarshalRegressionRun(decoded)
		if err != nil || !bytes.Equal(data, canonical) {
			t.Fatalf("round trip changed data for %q", body)
		}
	}
}
