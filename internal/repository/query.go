package repository

import (
	"sort"
	"strings"

	"isotope-mixing-inversion-yq/internal/domain"
)

type QueryFilter struct {
	Status   string
	PanelID  string
	SampleID string
	Search   string
}

type DashboardCounts struct {
	Panels           int `json:"panels"`
	Samples          int `json:"samples"`
	Runs             int `json:"runs"`
	FailedRuns       int `json:"failed_runs"`
	Scenarios        int `json:"scenarios"`
	Results          int `json:"results"`
	ReviewResults    int `json:"review_results"`
	PublishedResults int `json:"published_results"`
}

func (s *Store) ListPanels(search string) []domain.TracerPanel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []domain.TracerPanel{}
	for _, panel := range s.panels {
		if search == "" || strings.Contains(strings.ToLower(panel.Name), strings.ToLower(search)) {
			result = append(result, domain.ClonePanel(panel))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func (s *Store) ListSamples(filter QueryFilter) []domain.MixtureSample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []domain.MixtureSample{}
	for _, sample := range s.samples {
		if filter.Status != "" && string(sample.Status) != filter.Status || filter.PanelID != "" && sample.PanelID != filter.PanelID {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(sample.Name), strings.ToLower(filter.Search)) {
			continue
		}
		result = append(result, domain.CloneSample(sample))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt > result[j].CreatedAt })
	return result
}

func (s *Store) ListResults(filter QueryFilter) []domain.InversionResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []domain.InversionResult{}
	for _, item := range s.results {
		if filter.Status != "" && string(item.Status) != filter.Status || filter.SampleID != "" && item.SampleID != filter.SampleID {
			continue
		}
		item.Contributions = append([]domain.Contribution(nil), item.Contributions...)
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt > result[j].CreatedAt })
	return result
}

func (s *Store) Counts() DashboardCounts {
	s.mu.RLock()
	defer s.mu.RUnlock()
	counts := DashboardCounts{Panels: len(s.panels), Samples: len(s.samples), Runs: len(s.runs), Scenarios: len(s.scenarios), Results: len(s.results)}
	for _, run := range s.runs {
		if run.Status == domain.RunFailed {
			counts.FailedRuns++
		}
	}
	for _, result := range s.results {
		if result.Status == domain.ResultNeedsReview {
			counts.ReviewResults++
		}
		if result.Status == domain.ResultPublished {
			counts.PublishedResults++
		}
	}
	return counts
}

func (s *Store) ScenarioResults(scenarioID string) []domain.InversionResult {
	items := s.ListResults(QueryFilter{})
	result := make([]domain.InversionResult, 0, len(items))
	for _, item := range items {
		scenario, err := s.GetScenario(scenarioID)
		if err == nil && item.ScenarioID == scenario.ID {
			result = append(result, item)
		}
	}
	return result
}
