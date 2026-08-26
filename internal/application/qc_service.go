package application

import (
	"fmt"
	"math"
	"strings"

	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
)

type QCService struct {
	store   *repository.Store
	qcLimit float64
}

type CreateRunRequest struct {
	ID          string                    `json:"id"`
	SampleID    string                    `json:"sample_id"`
	Instrument  string                    `json:"instrument"`
	Calibration domain.CalibrationVersion `json:"calibration"`
}

type CreateQCRequest struct {
	ID           string                 `json:"id"`
	RunID        string                 `json:"run_id"`
	Observations []domain.QCObservation `json:"observations"`
	ControlLimit float64                `json:"control_limit"`
}

func NewQCService(store *repository.Store, qcLimit float64) *QCService {
	if qcLimit <= 0 {
		qcLimit = 0.08
	}
	return &QCService{store: store, qcLimit: qcLimit}
}

func (s *QCService) CreateRun(request CreateRunRequest, actor string) (domain.InstrumentRun, error) {
	sample, err := s.store.GetSample(request.SampleID)
	if err != nil {
		return domain.InstrumentRun{}, err
	}
	panel, err := s.store.GetPanel(sample.PanelID)
	if err != nil {
		return domain.InstrumentRun{}, err
	}
	calibration := request.Calibration
	if calibration.Instrument == "" {
		calibration.Instrument = request.Instrument
	}
	if err := domain.ValidateCalibration(calibration, panel.Elements); err != nil {
		return domain.InstrumentRun{}, err
	}
	calibration = domain.CloneCalibration(calibration)
	run := domain.NewRun(request.ID, sample.ID, strings.TrimSpace(request.Instrument), calibration)
	if run.ID == "" {
		run.ID = newID("run")
	}
	run.CreatedAt = nowString()
	if err := run.MarkQCPending(); err != nil {
		return domain.InstrumentRun{}, err
	}
	if _, err := s.store.GetRun(run.ID); err == nil {
		return domain.InstrumentRun{}, domain.JoinRule(domain.ErrConflict, "instrument run already exists")
	}
	if err := s.store.SaveRun(run, 0); err != nil {
		return domain.InstrumentRun{}, err
	}
	if err := sample.BindRun(run.ID); err != nil {
		return domain.InstrumentRun{}, err
	}
	if err := s.store.SaveSample(sample, sample.Version-1); err != nil {
		return domain.InstrumentRun{}, err
	}
	if err := s.record(run.ID, "run_created", actor, map[string]string{"sample_id": sample.ID, "instrument": run.Instrument, "calibration_id": calibration.ID}); err != nil {
		return domain.InstrumentRun{}, err
	}
	return run, nil
}

func (s *QCService) CreateReport(request CreateQCRequest, actor string) (domain.QCReport, error) {
	run, err := s.store.GetRun(request.RunID)
	if err != nil {
		return domain.QCReport{}, err
	}
	if run.Status != domain.RunQC && run.Status != domain.RunFailed {
		return domain.QCReport{}, domain.JoinRule(domain.ErrQualityGate, "instrument run is not waiting for quality control")
	}
	observations := make([]domain.QCObservation, len(request.Observations))
	copy(observations, request.Observations)
	limit := request.ControlLimit
	if limit <= 0 {
		limit = s.qcLimit
	}
	for index := range observations {
		if observations[index].Tolerance <= 0 || observations[index].Tolerance > limit {
			observations[index].Tolerance = limit
		}
		observations[index].Tolerance = math.Min(observations[index].Tolerance, limit)
		observations[index].RunID = run.ID
	}
	reportID := request.ID
	if reportID == "" {
		reportID = newID("qc")
	}
	report, err := domain.BuildQCReport(reportID, run.ID, observations)
	if err != nil {
		return domain.QCReport{}, err
	}
	s.store.SaveReport(report)
	if err := run.SetQC(report.ID, report.Passed); err != nil {
		return domain.QCReport{}, err
	}
	if err := s.store.SaveRun(run, run.Version-1); err != nil {
		return domain.QCReport{}, err
	}
	sample, err := s.store.GetSample(run.SampleID)
	if err != nil {
		return domain.QCReport{}, err
	}
	if err := sample.SetEligibility(report.Passed); err != nil {
		return domain.QCReport{}, err
	}
	if err := s.store.SaveSample(sample, sample.Version-1); err != nil {
		return domain.QCReport{}, err
	}
	action := "qc_passed"
	if !report.Passed {
		action = "qc_failed"
	}
	if err := s.record(run.ID, action, actor, map[string]string{"report_id": report.ID, "score": fmt.Sprintf("%.3f", report.Score)}); err != nil {
		return domain.QCReport{}, err
	}
	return report, nil
}

func (s *QCService) GetRun(id string) (domain.InstrumentRun, error) {
	return s.store.GetRun(id)
}

func (s *QCService) GetReport(id string) (domain.QCReport, error) {
	return s.store.GetReport(id)
}

func (s *QCService) record(entityID, action, actor string, details map[string]string) error {
	if strings.TrimSpace(actor) == "" {
		actor = "system"
	}
	return s.store.AddAudit(domain.NewAudit(newID("audit"), "instrument_run", entityID, action, actor, details))
}

func calibrationReadyForQC(run domain.InstrumentRun) bool {
	return run.Calibration.ID != "" && len(run.Calibration.Bias) > 0
}
