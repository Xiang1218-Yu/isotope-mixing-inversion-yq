package domain

import (
	"fmt"
	"time"
)

type AuditEvent struct {
	ID        string            `json:"id"`
	Entity    string            `json:"entity"`
	EntityID  string            `json:"entity_id"`
	Action    string            `json:"action"`
	Actor     string            `json:"actor"`
	Details   map[string]string `json:"details"`
	CreatedAt time.Time         `json:"created_at"`
}

type EvidenceBundle struct {
	ID              string    `json:"id"`
	ResultID        string    `json:"result_id"`
	PanelVersion    int       `json:"panel_version"`
	SampleVersion   int       `json:"sample_version"`
	ScenarioVersion int       `json:"scenario_version"`
	CalibrationID   string    `json:"calibration_id"`
	Digest          string    `json:"digest"`
	SealedAt        time.Time `json:"sealed_at"`
	References      []string  `json:"references"`
}

func NewAudit(id, entity, entityID, action, actor string, details map[string]string) AuditEvent {
	return AuditEvent{ID: id, Entity: entity, EntityID: entityID, Action: action, Actor: actor, Details: copyStrings(details), CreatedAt: time.Now().UTC()}
}

func ValidateAudit(event AuditEvent) error {
	if event.ID == "" || event.Entity == "" || event.EntityID == "" || event.Action == "" || event.Actor == "" {
		return fmt.Errorf("audit event identity is incomplete")
	}
	return nil
}

func copyStrings(values map[string]string) map[string]string {
	result := map[string]string{}
	for key, value := range values {
		result[key] = value
	}
	return result
}

func (bundle EvidenceBundle) IsSealed() bool {
	if bundle.ID == "" || bundle.Digest == "" || bundle.SealedAt.IsZero() {
		return false
	}
	return len(bundle.References) >= 4
}

func EvidenceReferenceCount(bundle EvidenceBundle) int {
	return len(bundle.References)
}
