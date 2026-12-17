package service

import "github.com/alexript/tasking/internal/query"

type SearchInput struct {
	Pattern string
	Filter  query.Filter
	Sort    query.SortSpec
	Group   query.GroupOptions
	Limit   int
}

type SearchResult struct {
	Results []query.Result `json:"results"`
	Groups  []query.Group  `json:"groups"`
}

func (s *Service) Search(input SearchInput) SearchResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	results := query.SortResults(s.index.Search(input.Filter, input.Pattern), s.index.ByID, input.Sort)
	if input.Limit > 0 && len(results) > input.Limit {
		results = results[:input.Limit]
	}
	return SearchResult{
		Results: results,
		Groups:  query.GroupResults(results, s.index.ByID, input.Group),
	}
}
