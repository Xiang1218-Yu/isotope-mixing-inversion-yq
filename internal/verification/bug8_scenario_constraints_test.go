package verification

import (
	"testing"
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
)

func TestBug8ScenarioConstraintsStayPrivate(t *testing.T) {
	store := repository.NewStore()
	if err := store.SaveScenario(domain.MixingScenario{ID:"scenario-1", Constraints:[]domain.SourceConstraint{{SourceID:"source-a", Minimum:0.1, Maximum:0.8}}},0); err != nil { t.Fatal(err) }
	loaded, err := store.GetScenario("scenario-1"); if err != nil { t.Fatal(err) }
	loaded.Constraints[0].Maximum = 0.2
	again, err := store.GetScenario("scenario-1"); if err != nil { t.Fatal(err) }
	if again.Constraints[0].Maximum != 0.8 { t.Fatalf("stored constraint changed through a returned scenario: %v", again.Constraints[0].Maximum) }
}

func TestBug8ScenarioSave(t *testing.T) {
	store := repository.NewStore(); if err := store.SaveScenario(domain.MixingScenario{ID:"scenario-1", Constraints:[]domain.SourceConstraint{{SourceID:"source-a", Maximum:0.8}}},0); err != nil { t.Fatal(err) }
	got, err := store.GetScenario("scenario-1"); if err != nil || len(got.Constraints) != 1 { t.Fatalf("scenario was not readable: %#v %v", got, err) }
}
