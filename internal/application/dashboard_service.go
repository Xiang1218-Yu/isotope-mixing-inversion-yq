package application

import (
	"fmt"
	"sort"
	"time"

	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
	"isotope-mixing-inversion-yq/internal/solver"
)

type DashboardService struct {
	store *repository.Store
}

type Dashboard struct {
	GeneratedAt     string                     `json:"generated_at"`
	Counts          repository.DashboardCounts `json:"counts"`
	RecentResults   []domain.InversionResult   `json:"recent_results"`
	BlockedSamples  []domain.MixtureSample     `json:"blocked_samples"`
	PendingRuns     []domain.InstrumentRun     `json:"pending_runs"`
	ReviewQueue     []domain.InversionResult   `json:"review_queue"`
	Interpretation  map[string]string          `json:"interpretation"`
	ModelComparison map[string]float64         `json:"model_comparison"`
	AuditTrail      []domain.AuditEvent        `json:"audit_trail"`
	ResultSignals   map[string]string          `json:"result_signals"`
}

func NewDashboardService(store *repository.Store) *DashboardService {
	return &DashboardService{store: store}
}

func (s *DashboardService) Snapshot() Dashboard {
	counts := s.store.Counts()
	results := s.store.ListResults(repository.QueryFilter{})
	results = sortResultsByResidual(results)
	blocked := s.store.ListSamples(repository.QueryFilter{Status: string(domain.SampleBlocked)})
	pending := make([]domain.InstrumentRun, 0)
	for _, sample := range s.store.ListSamples(repository.QueryFilter{}) {
		if sample.RunID == "" {
			continue
		}
		if run, err := s.store.GetRun(sample.RunID); err == nil && (run.Status == domain.RunQC || run.Status == domain.RunCreated) {
			pending = append(pending, run)
		}
	}
	review := make([]domain.InversionResult, 0)
	resultSignals := map[string]string{}
	for _, result := range results {
		resultSignals[result.ID] = fmt.Sprintf("band=%s information=%.4f", solver.ResidualBand(result), solver.InformationScore(result))
		if result.Status == domain.ResultNeedsReview {
			review = append(review, result)
		}
	}
	limit := func(items int) int {
		if items > 8 {
			return 8
		}
		return items
	}
	return Dashboard{GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano), Counts: counts, RecentResults: results[:limit(len(results))], BlockedSamples: blocked[:limit(len(blocked))], PendingRuns: pending[:limit(len(pending))], ReviewQueue: review[:limit(len(review))], Interpretation: interpretCounts(counts), ModelComparison: solver.CompareModels(results), AuditTrail: s.store.ListAudits(""), ResultSignals: resultSignals}
}

func interpretCounts(counts repository.DashboardCounts) map[string]string {
	interpretation := map[string]string{}
	if counts.FailedRuns > 0 {
		interpretation["quality_gate"] = "存在质控失败的仪器运行，反演入口会被阻断"
	} else {
		interpretation["quality_gate"] = "当前没有被记录为质控失败的仪器运行"
	}
	if counts.ReviewResults > 0 {
		interpretation["review"] = "存在置信区间跨阈值或不可识别结果，需要人工复核"
	} else {
		interpretation["review"] = "当前复核队列为空"
	}
	if counts.PublishedResults > 0 {
		interpretation["publication"] = "已有不可变证据包随发布结果封存"
	} else {
		interpretation["publication"] = "尚无发布结果"
	}
	return interpretation
}

func sortResultsByResidual(results []domain.InversionResult) []domain.InversionResult {
	copyResults := append([]domain.InversionResult(nil), results...)
	sort.Slice(copyResults, func(i, j int) bool { return copyResults[i].Diagnostics.Residual < copyResults[j].Diagnostics.Residual })
	return copyResults
}
