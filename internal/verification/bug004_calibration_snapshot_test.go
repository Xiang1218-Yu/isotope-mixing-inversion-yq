package verification

import (
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
	"testing"
)

func TestBug004CalibrationSnapshotRemainsStable(t *testing.T) {
	store := repository.NewStore()
	cal := domain.CalibrationVersion{ID: "cal", Instrument: "mass-spec", Version: "v1", Bias: map[string]float64{"N15": .12, "C13": -.03}}
	run := domain.NewRun("run", "sample", "mass-spec", cal)
	if err := store.SaveRun(run, 0); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetRun("run")
	if err != nil {
		t.Fatal(err)
	}
	got.Calibration.Bias["N15"] = 9
	reread, err := store.GetRun("run")
	if err != nil {
		t.Fatal(err)
	}
	if reread.Calibration.Bias["N15"] != .12 {
		t.Fatalf("stored calibration changed to %v", reread.Calibration.Bias["N15"])
	}
}

func TestBug004CalibrationValuesAreReadable(t *testing.T) {
	cal := domain.CalibrationVersion{ID: "cal", Instrument: "mass-spec", Version: "v1", Bias: map[string]float64{"N15": .12}}
	cloned := domain.CloneCalibration(cal)
	if cloned.Bias["N15"] != .12 {
		t.Fatal("calibration value unavailable")
	}
}
