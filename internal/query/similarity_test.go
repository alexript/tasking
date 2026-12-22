package query

import (
	"math"
	"testing"

	"github.com/alexript/tasking/internal/domain"
)

func TestSimilarityWeightsSumToOne(t *testing.T) {
	total := SimilarityWeightTitle + SimilarityWeightDescription + SimilarityWeightResult +
		SimilarityWeightKind + SimilarityWeightParent + SimilarityWeightRelated
	if math.Abs(total-1) > 1e-9 {
		t.Fatalf("weights sum = %f", total)
	}
	if len(SimilarityWeights()) != 6 {
		t.Fatalf("weights map = %#v", SimilarityWeights())
	}
}

func TestScoreSimilarityIdenticalDocuments(t *testing.T) {
	document := SimilarityDocument{
		Kind: domain.KindTask, Title: "Fix locale escaping",
		Description: "The messages files must escape quotes", Result: "Escaping fixed",
		Parent: "STO-1", RelatedTo: []domain.ID{"TSK-1", "TSK-2"},
	}
	result := ScoreSimilarity(document, document)
	if result.Score != 1 {
		t.Fatalf("score = %f", result.Score)
	}
	for _, factor := range result.Factors {
		if factor.Score != 1 {
			t.Fatalf("factor %s = %f", factor.Name, factor.Score)
		}
		if len(factor.Terms) == 0 {
			t.Fatalf("factor %s has no matched terms", factor.Name)
		}
	}
}

func TestScoreSimilarityDisjointDocuments(t *testing.T) {
	query := SimilarityDocument{
		Kind: domain.KindTask, Title: "Fix locale escaping",
		Description: "escape quotes", Result: "done",
		Parent: "STO-1", RelatedTo: []domain.ID{"TSK-1"},
	}
	candidate := SimilarityDocument{
		Kind: domain.KindBug, Title: "Оптимизировать загрузку",
		Description: "ускорить запуск", Result: "готово",
		Parent: "STO-2", RelatedTo: []domain.ID{"TSK-9"},
	}
	result := ScoreSimilarity(query, candidate)
	if result.Score != 0 {
		t.Fatalf("score = %f", result.Score)
	}
}

func TestScoreSimilarityNormalizesText(t *testing.T) {
	query := SimilarityDocument{Title: "Создать задачу"}
	candidate := SimilarityDocument{Title: "создать   ЗАДАЧУ"}
	result := ScoreSimilarity(query, candidate)
	if result.Factors[0].Score != 1 {
		t.Fatalf("title factor = %f, terms = %#v", result.Factors[0].Score, result.Factors[0].Terms)
	}
	if result.Score != SimilarityWeightTitle {
		t.Fatalf("score = %f", result.Score)
	}

	decomposed := "fix cafe\u0301 menu"
	result = ScoreSimilarity(SimilarityDocument{Title: "fix café menu"}, SimilarityDocument{Title: decomposed})
	if result.Factors[0].Score != 1 {
		t.Fatalf("NFC title factor = %f", result.Factors[0].Score)
	}

	english := ScoreSimilarity(
		SimilarityDocument{Title: "Fix the locale files"},
		SimilarityDocument{Title: "fix locale files now"})
	if english.Factors[0].Score != 6.0/7.0 {
		t.Fatalf("english title factor = %f, terms = %#v", english.Factors[0].Score, english.Factors[0].Terms)
	}
}

func TestScoreSimilarityPartialOverlap(t *testing.T) {
	query := SimilarityDocument{
		Kind: domain.KindTask, Title: "add validation for locale files",
		Description: "reject malformed yaml", Result: "",
	}
	candidate := SimilarityDocument{
		Kind: domain.KindTask, Title: "validate locale files strictly",
		Description: "catch malformed yaml and duplicates", Result: "fixed",
	}
	result := ScoreSimilarity(query, candidate)
	if result.Score <= 0 || result.Score >= 1 {
		t.Fatalf("score = %f", result.Score)
	}
	byName := map[string]SimilarityFactor{}
	for _, factor := range result.Factors {
		byName[factor.Name] = factor
	}
	if byName["title"].Score != 0.5 || len(byName["title"].Terms) != 2 {
		t.Fatalf("title factor = %#v", byName["title"])
	}
	if byName["description"].Score != 4.0/7.0 {
		t.Fatalf("description factor = %#v", byName["description"])
	}
	if byName["result"].Score != 0 {
		t.Fatalf("result factor = %#v", byName["result"])
	}
	if byName["kind"].Score != 1 || byName["kind"].Terms[0] != "task" {
		t.Fatalf("kind factor = %#v", byName["kind"])
	}

	expected := 0.5*SimilarityWeightTitle + (4.0/7.0)*SimilarityWeightDescription + SimilarityWeightKind
	if math.Abs(result.Score-expected) > 1e-9 {
		t.Fatalf("score = %f, expected %f", result.Score, expected)
	}
}

func TestScoreSimilarityEmptySides(t *testing.T) {
	empty := SimilarityDocument{}
	result := ScoreSimilarity(empty, empty)
	if result.Score != 0 {
		t.Fatalf("empty score = %f", result.Score)
	}
	for _, factor := range result.Factors {
		if factor.Score != 0 || len(factor.Terms) != 0 {
			t.Fatalf("factor %s = %#v", factor.Name, factor)
		}
	}

	onlyKind := ScoreSimilarity(SimilarityDocument{Kind: domain.KindTask}, SimilarityDocument{Kind: domain.KindTask})
	if onlyKind.Score != SimilarityWeightKind {
		t.Fatalf("kind only score = %f", onlyKind.Score)
	}

	text := SimilarityDocument{Title: "Fix locale"}
	result = ScoreSimilarity(text, empty)
	if result.Score != 0 {
		t.Fatalf("empty candidate score = %f", result.Score)
	}
}

func TestScoreSimilarityParentAndRelatedFactors(t *testing.T) {
	query := SimilarityDocument{Parent: "STO-1", RelatedTo: []domain.ID{"TSK-1", "TSK-2"}}
	candidate := SimilarityDocument{Parent: "STO-2", RelatedTo: []domain.ID{"TSK-2", "TSK-3"}}
	result := ScoreSimilarity(query, candidate)
	byName := map[string]SimilarityFactor{}
	for _, factor := range result.Factors {
		byName[factor.Name] = factor
	}
	if byName["parent"].Score != 0 {
		t.Fatalf("parent factor = %#v", byName["parent"])
	}
	if byName["related"].Score != 0.5 || len(byName["related"].Terms) != 1 || byName["related"].Terms[0] != "TSK-2" {
		t.Fatalf("related factor = %#v", byName["related"])
	}
	expected := SimilarityWeightRelated * 0.5
	if math.Abs(result.Score-expected) > 1e-9 {
		t.Fatalf("score = %f, expected %f", result.Score, expected)
	}

	sameParent := ScoreSimilarity(
		SimilarityDocument{Parent: "STO-1"},
		SimilarityDocument{Parent: "STO-1"})
	if sameParent.Factors[4].Score != 1 || sameParent.Score != SimilarityWeightParent {
		t.Fatalf("parent score = %f", sameParent.Score)
	}

	noRelated := ScoreSimilarity(
		SimilarityDocument{RelatedTo: []domain.ID{"TSK-1"}},
		SimilarityDocument{})
	if noRelated.Factors[5].Score != 0 {
		t.Fatalf("related factor with empty candidate = %#v", noRelated.Factors[5])
	}
}

func TestScoreSimilarityDeterministic(t *testing.T) {
	query := SimilarityDocument{Kind: domain.KindTask, Title: "Fix locale escaping", RelatedTo: []domain.ID{"TSK-2", "TSK-1"}}
	candidate := SimilarityDocument{Kind: domain.KindTask, Title: "Locale escaping fix", RelatedTo: []domain.ID{"TSK-1", "TSK-2"}}
	first := ScoreSimilarity(query, candidate)
	second := ScoreSimilarity(query, candidate)
	if first.Score != second.Score {
		t.Fatalf("scores differ: %f != %f", first.Score, second.Score)
	}
	for index := range first.Factors {
		if len(first.Factors[index].Terms) != len(second.Factors[index].Terms) {
			t.Fatalf("term counts differ for factor %s", first.Factors[index].Name)
		}
		for position, term := range first.Factors[index].Terms {
			if term != second.Factors[index].Terms[position] {
				t.Fatalf("terms differ for factor %s", first.Factors[index].Name)
			}
		}
	}
}

func TestScoreSimilaritySingleSharedNeighborDoesNotAddRelatedScore(t *testing.T) {
	left := SimilarityDocument{Title: "Same title", RelatedTo: []domain.ID{"TSK-shared"}}
	right := SimilarityDocument{Title: "Same title", RelatedTo: []domain.ID{"TSK-shared"}}
	result := ScoreSimilarity(left, right)
	if result.Factors[5].Score != 0 || result.Score != SimilarityWeightTitle {
		t.Fatalf("single-neighbor score = %#v", result)
	}
	if len(result.Factors[5].Terms) != 1 || result.Factors[5].Terms[0] != "TSK-shared" {
		t.Fatalf("shared neighbor evidence = %#v", result.Factors[5])
	}
	left.RelatedTo = append(left.RelatedTo, "TSK-left")
	right.RelatedTo = append(right.RelatedTo, "TSK-right")
	result = ScoreSimilarity(left, right)
	if result.Factors[5].Score != 0.5 || math.Abs(result.Score-(SimilarityWeightTitle+SimilarityWeightRelated/2)) > 1e-9 {
		t.Fatalf("sufficiently large related sets = %#v", result)
	}
}
