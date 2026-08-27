package verification

import (
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
	"testing"
)

func TestBug5ModelFactorsStayPrivate(t *testing.T) {
	store := repository.NewStore()
	if err := store.SaveModel(domain.FractionationModel{ID: "model-1", Version: 1, Factors: map[string]float64{"N": 0.25}}, 0); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.GetModel("model-1")
	if err != nil {
		t.Fatal(err)
	}
	loaded.Factors["N"] = 9
	again, err := store.GetModel("model-1")
	if err != nil {
		t.Fatal(err)
	}
	if again.Factors["N"] != 0.25 {
		t.Fatalf("stored factor changed through a returned model: %v", again.Factors["N"])
	}
}

func TestBug5ModelFactorsSave(t *testing.T) {
	store := repository.NewStore()
	if err := store.SaveModel(domain.FractionationModel{ID: "model-1", Version: 1, Factors: map[string]float64{"N": 0.25}}, 0); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveModel(domain.FractionationModel{ID: "model-1", Factors: map[string]float64{"N": 0.5}}, 1); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetModel("model-1")
	if err != nil || got.Factors["N"] != 0.5 {
		t.Fatalf("updated model was not stored: %#v %v", got, err)
	}
}
