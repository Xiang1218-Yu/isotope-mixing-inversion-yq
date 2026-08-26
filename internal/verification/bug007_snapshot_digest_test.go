package verification

import (
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
	"testing"
)

func TestBug007SnapshotDigestIsSelfConsistent(t *testing.T) {
	snapshot := repository.InputSnapshot{Panel: domain.TracerPanel{ID: "panel", Version: 1}, Sample: domain.MixtureSample{ID: "sample", Version: 1}, Run: domain.InstrumentRun{ID: "run", Calibration: domain.CalibrationVersion{ID: "cal"}}, Report: domain.QCReport{ID: "report"}, Model: domain.FractionationModel{ID: "model"}, Scenario: domain.MixingScenario{ID: "scenario", Version: 1}}
	snapshot.Digest = repository.SnapshotDigest(snapshot)
	if snapshot.Digest != repository.SnapshotDigest(snapshot) {
		t.Fatalf("snapshot digest changed after being embedded: %s vs %s", snapshot.Digest, repository.SnapshotDigest(snapshot))
	}
}

func TestBug007SnapshotReferencesCarryDigest(t *testing.T) {
	snapshot := repository.InputSnapshot{Panel: domain.TracerPanel{ID: "panel"}, Sample: domain.MixtureSample{ID: "sample"}, Run: domain.InstrumentRun{ID: "run"}, Report: domain.QCReport{ID: "report"}, Model: domain.FractionationModel{ID: "model"}, Scenario: domain.MixingScenario{ID: "scenario"}, Digest: "digest"}
	refs := repository.SnapshotReferences(snapshot)
	if refs[len(refs)-1] != "digest" {
		t.Fatal("snapshot reference digest missing")
	}
}
