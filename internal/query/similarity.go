package query

import (
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/alexript/tasking/internal/domain"
)

const (
	SimilarityWeightTitle       = 0.40
	SimilarityWeightDescription = 0.25
	SimilarityWeightResult      = 0.15
	SimilarityWeightKind        = 0.10
	SimilarityWeightParent      = 0.05
	SimilarityWeightRelated     = 0.05
)

type SimilarityDocument struct {
	Kind        domain.Kind
	Title       string
	Description string
	Result      string
	Parent      domain.ID
	RelatedTo   []domain.ID
}

type SimilarityFactor struct {
	Name   string
	Weight float64
	Score  float64
	Terms  []string
}

type SimilarityResult struct {
	Score   float64
	Factors []SimilarityFactor
}

func SimilarityWeights() map[string]float64 {
	return map[string]float64{
		"title":       SimilarityWeightTitle,
		"description": SimilarityWeightDescription,
		"result":      SimilarityWeightResult,
		"kind":        SimilarityWeightKind,
		"parent":      SimilarityWeightParent,
		"related":     SimilarityWeightRelated,
	}
}

var similarityStopWords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "of": true,
	"to": true, "in": true, "for": true, "on": true, "with": true, "is": true, "be": true,
	"и": true, "в": true, "во": true, "не": true, "на": true, "с": true, "со": true,
	"а": true, "но": true, "по": true, "для": true, "из": true, "от": true, "до": true, "при": true, "это": true,
}

func ScoreSimilarity(query, candidate SimilarityDocument) SimilarityResult {
	factors := []SimilarityFactor{
		similarityFactor("title", SimilarityWeightTitle, query.Title, candidate.Title),
		similarityFactor("description", SimilarityWeightDescription, query.Description, candidate.Description),
		similarityFactor("result", SimilarityWeightResult, query.Result, candidate.Result),
		similarityKindFactor(query.Kind, candidate.Kind),
		similarityParentFactor(query.Parent, candidate.Parent),
		similarityRelatedFactor(query.RelatedTo, candidate.RelatedTo),
	}
	score := 0.0
	for _, factor := range factors {
		score += factor.Weight * factor.Score
	}
	if score < 0 {
		score = 0
	}
	if score > 1 {
		score = 1
	}
	return SimilarityResult{Score: score, Factors: factors}
}

func similarityFactor(name string, weight float64, query, candidate string) SimilarityFactor {
	queryTokens := similarityTokens(query)
	candidateTokens := similarityTokens(candidate)
	score, terms := similarityDice(queryTokens, candidateTokens)
	return SimilarityFactor{Name: name, Weight: weight, Score: score, Terms: terms}
}

func similarityKindFactor(query, candidate domain.Kind) SimilarityFactor {
	if query == "" || candidate == "" || query != candidate {
		return SimilarityFactor{Name: "kind", Weight: SimilarityWeightKind, Score: 0}
	}
	return SimilarityFactor{Name: "kind", Weight: SimilarityWeightKind, Score: 1, Terms: []string{string(query)}}
}

func similarityParentFactor(query, candidate domain.ID) SimilarityFactor {
	if query == "" || candidate == "" || query != candidate {
		return SimilarityFactor{Name: "parent", Weight: SimilarityWeightParent, Score: 0}
	}
	return SimilarityFactor{Name: "parent", Weight: SimilarityWeightParent, Score: 1, Terms: []string{string(query)}}
}

func similarityRelatedFactor(query, candidate []domain.ID) SimilarityFactor {
	if len(query) == 0 || len(candidate) == 0 {
		return SimilarityFactor{Name: "related", Weight: SimilarityWeightRelated, Score: 0}
	}
	querySet := similarityIDSet(query)
	candidateSet := similarityIDSet(candidate)
	var matched []string
	for id := range querySet {
		if candidateSet[id] {
			matched = append(matched, string(id))
		}
	}
	sort.Strings(matched)
	total := len(querySet) + len(candidateSet)
	score := float64(2*len(matched)) / float64(total)
	return SimilarityFactor{Name: "related", Weight: SimilarityWeightRelated, Score: score, Terms: matched}
}

func similarityIDSet(ids []domain.ID) map[domain.ID]bool {
	result := make(map[domain.ID]bool, len(ids))
	for _, id := range ids {
		result[id] = true
	}
	return result
}

func similarityDice(query, candidate []string) (float64, []string) {
	if len(query) == 0 || len(candidate) == 0 {
		return 0, nil
	}
	querySet := make(map[string]bool, len(query))
	for _, token := range query {
		querySet[token] = true
	}
	candidateSet := make(map[string]bool, len(candidate))
	for _, token := range candidate {
		candidateSet[token] = true
	}
	var matched []string
	for token := range querySet {
		if candidateSet[token] {
			matched = append(matched, token)
		}
	}
	sort.Strings(matched)
	score := float64(2*len(matched)) / float64(len(querySet)+len(candidateSet))
	return score, matched
}

func similarityTokens(text string) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	normalized := norm.NFC.String(strings.ToLower(text))
	var tokens []string
	var current strings.Builder
	for _, runeValue := range normalized {
		if unicode.IsLetter(runeValue) || unicode.IsDigit(runeValue) {
			current.WriteRune(runeValue)
			continue
		}
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	var kept []string
	for _, token := range tokens {
		if similarityStopWords[token] {
			continue
		}
		kept = append(kept, token)
	}
	return kept
}
