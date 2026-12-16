package service

import "github.com/alexript/tasking/internal/query"

type SearchInput struct {
	Pattern string
	Filter  query.Filter
	Sort    query.SortSpec
	Group   query.GroupOptions
}

type SearchResult struct {
	Results []query.Result `json:"results"`
	Groups  []query.Group  `json:"groups"`
}

func (s *Service) Search(input SearchInput) SearchResult {
	entities := s.Entities()
	results := query.SortResults(query.Search(entities, input.Filter, input.Pattern), entities, input.Sort)
	return SearchResult{
		Results: results,
		Groups:  query.GroupResults(results, entities, input.Group),
	}
}
