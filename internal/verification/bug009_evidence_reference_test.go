package verification

import (
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
	"testing"
	"time"
)

func TestBug009EvidenceReferencesRemainImmutable(t *testing.T) {
	store := repository.NewStore()
	bundle := domain.EvidenceBundle{ID: "evidence", ResultID: "result", Digest: "digest", SealedAt: time.Now(), References: []string{"panel", "sample", "run", "report", "model", "scenario", "digest"}}
	store.SaveEvidence(bundle)
	got, err := store.GetEvidence("evidence")
	if err != nil {
		t.Fatal(err)
	}
	got.References[0] = "tampered"
	reread, err := store.GetEvidence("evidence")
	if err != nil {
		t.Fatal(err)
	}
	if reread.References[0] != "panel" {
		t.Fatalf("stored reference changed to %s", reread.References[0])
	}
}

func TestBug009SealedEvidenceHasLineage(t *testing.T) {
	bundle := domain.EvidenceBundle{ID: "evidence", Digest: "digest", SealedAt: time.Now(), References: []string{"a", "b", "c", "d"}}
	if !bundle.IsSealed() {
		t.Fatal("valid evidence should be sealed")
	}
}

var _ = repository.NewStore
