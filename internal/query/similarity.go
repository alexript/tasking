package query

import (
	"math"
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
	Branch      domain.ID
	RelatedTo   []domain.ID
}

type SimilarityFactor struct {
	Name             string
	Weight           float64
	Score            float64
	Terms            []string
	DistinctiveTerms []string
}

type similarityCorpus struct {
	documents   map[string]int
	frequencies map[string]map[string]int
}

func newSimilarityCorpus() similarityCorpus {
	return similarityCorpus{documents: map[string]int{}, frequencies: map[string]map[string]int{}}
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
	return scoreSimilarity(query, candidate, similarityCorpus{})
}

func scoreSimilarity(query, candidate SimilarityDocument, corpus similarityCorpus) SimilarityResult {
	factors := []SimilarityFactor{
		similarityFactorWithCorpus("title", SimilarityWeightTitle, query.Title, candidate.Title, corpus),
		similarityFactorWithCorpus("description", SimilarityWeightDescription, query.Description, candidate.Description, corpus),
		similarityFactor("result", SimilarityWeightResult, query.Result, candidate.Result),
		similarityKindFactor(query.Kind, candidate.Kind),
		similarityParentFactor(query, candidate),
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
	return similarityFactorWithCorpus(name, weight, query, candidate, similarityCorpus{})
}

func similarityFactorWithCorpus(name string, weight float64, query, candidate string, corpus similarityCorpus) SimilarityFactor {
	queryTokens := similarityTokens(query)
	candidateTokens := similarityTokens(candidate)
	score, terms, distinctive := similarityDiceWeighted(name, queryTokens, candidateTokens, corpus)
	return SimilarityFactor{Name: name, Weight: weight, Score: score, Terms: terms, DistinctiveTerms: distinctive}
}

func similarityKindFactor(query, candidate domain.Kind) SimilarityFactor {
	if query == "" || candidate == "" || query != candidate {
		return SimilarityFactor{Name: "kind", Weight: SimilarityWeightKind, Score: 0}
	}
	return SimilarityFactor{Name: "kind", Weight: SimilarityWeightKind, Score: 1, Terms: []string{string(query)}}
}

func similarityParentFactor(query, candidate SimilarityDocument) SimilarityFactor {
	if query.Parent != "" && query.Parent == candidate.Parent {
		return SimilarityFactor{Name: "parent", Weight: SimilarityWeightParent, Score: 1, Terms: []string{string(query.Parent)}}
	}
	if query.Branch != "" && query.Branch == candidate.Branch {
		return SimilarityFactor{Name: "parent", Weight: SimilarityWeightParent, Score: 1, Terms: []string{string(query.Branch)}}
	}
	return SimilarityFactor{Name: "parent", Weight: SimilarityWeightParent, Score: 0}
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
	if len(querySet) < 2 || len(candidateSet) < 2 {
		return SimilarityFactor{Name: "related", Weight: SimilarityWeightRelated, Score: 0, Terms: matched}
	}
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
	score, matched, _ := similarityDiceWeighted("", query, candidate, similarityCorpus{})
	return score, matched
}

func similarityDiceWeighted(field string, query, candidate []string, corpus similarityCorpus) (float64, []string, []string) {
	if len(query) == 0 || len(candidate) == 0 {
		return 0, nil, nil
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
	queryWeight := similarityTokenSetWeight(field, querySet, corpus)
	candidateWeight := similarityTokenSetWeight(field, candidateSet, corpus)
	matchedWeight := 0.0
	for _, token := range matched {
		matchedWeight += corpus.tokenWeight(field, token)
	}
	distinctive := append([]string(nil), matched...)
	sort.Slice(distinctive, func(i, j int) bool {
		left, right := corpus.tokenWeight(field, distinctive[i]), corpus.tokenWeight(field, distinctive[j])
		if left != right {
			return left > right
		}
		return distinctive[i] < distinctive[j]
	})
	return 2 * matchedWeight / (queryWeight + candidateWeight), matched, distinctive
}

func similarityTokenSetWeight(field string, tokens map[string]bool, corpus similarityCorpus) float64 {
	ordered := make([]string, 0, len(tokens))
	for token := range tokens {
		ordered = append(ordered, token)
	}
	sort.Strings(ordered)
	total := 0.0
	for _, token := range ordered {
		total += corpus.tokenWeight(field, token)
	}
	return total
}

func (c similarityCorpus) tokenWeight(field, token string) float64 {
	documents := c.documents[field]
	if documents == 0 {
		return 1
	}
	frequency := c.frequencies[field][token]
	return math.Log((1+float64(documents))/(1+float64(frequency))) + 1
}

func (i *Index) addToCorpus(entity *domain.Entity) {
	i.corpus.add("title", entity.Title)
	i.corpus.add("description", entity.Description)
}

func (i *Index) removeFromCorpus(entity *domain.Entity) {
	i.corpus.remove("title", entity.Title)
	i.corpus.remove("description", entity.Description)
}

func (c similarityCorpus) add(field, text string) {
	tokens := similarityTokens(text)
	if len(tokens) == 0 {
		return
	}
	c.documents[field]++
	for token := range tokenSet(tokens) {
		if c.frequencies[field] == nil {
			c.frequencies[field] = map[string]int{}
		}
		c.frequencies[field][token]++
	}
}

func (c similarityCorpus) remove(field, text string) {
	tokens := similarityTokens(text)
	if len(tokens) == 0 || c.documents[field] == 0 {
		return
	}
	c.documents[field]--
	if c.documents[field] == 0 {
		delete(c.documents, field)
	}
	for token := range tokenSet(tokens) {
		frequencies := c.frequencies[field]
		frequencies[token]--
		if frequencies[token] <= 0 {
			delete(frequencies, token)
		}
	}
	if len(c.frequencies[field]) == 0 {
		delete(c.frequencies, field)
	}
}

func tokenSet(tokens []string) map[string]bool {
	set := make(map[string]bool, len(tokens))
	for _, token := range tokens {
		set[token] = true
	}
	return set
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
