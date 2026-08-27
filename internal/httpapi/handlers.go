package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"isotope-mixing-inversion-yq/internal/application"
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
)

type Handlers struct {
	catalog          *application.CatalogService
	sampleService    *application.SampleService
	qc               *application.QCService
	scenarioService  *application.ScenarioService
	inversionService *application.InversionService
	reviewService    *application.ReviewService
	evidence         *application.EvidenceService
	dashboardService *application.DashboardService
}

func NewHandlers(catalog *application.CatalogService, samples *application.SampleService, qc *application.QCService, scenarios *application.ScenarioService, inversions *application.InversionService, reviews *application.ReviewService, evidence *application.EvidenceService, dashboard *application.DashboardService) *Handlers {
	return &Handlers{catalog: catalog, sampleService: samples, qc: qc, scenarioService: scenarios, inversionService: inversions, reviewService: reviews, evidence: evidence, dashboardService: dashboard}
}

func (h *Handlers) health(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok", "service": "isotope-mixing-inversion"})
}

func (h *Handlers) panels(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, http.StatusOK, map[string]any{"items": h.catalog.ListPanels(request.URL.Query().Get("search"))})
	case http.MethodPost:
		var input application.CreatePanelRequest
		if !decodeJSON(writer, request, &input) {
			return
		}
		panel, err := h.catalog.CreatePanel(input, actor(request))
		if err != nil {
			writeError(writer, err)
			return
		}
		writeJSON(writer, http.StatusCreated, panel)
	default:
		methodNotAllowed(writer)
	}
}

func (h *Handlers) panelSubresource(writer http.ResponseWriter, request *http.Request) {
	parts := trimPath(request.URL.Path, "/v1/panels/")
	if len(parts) != 2 || parts[1] != "sources" {
		writeErrorStatus(writer, http.StatusNotFound, "panel subresource not found")
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.AddSourceRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	panel, err := h.catalog.AddSource(parts[0], input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, panel)
}

func (h *Handlers) samples(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		filter := repository.QueryFilter{Status: request.URL.Query().Get("status"), PanelID: request.URL.Query().Get("panel_id"), Search: request.URL.Query().Get("search")}
		writeJSON(writer, http.StatusOK, map[string]any{"items": h.sampleService.List(filter)})
	case http.MethodPost:
		var input application.CreateSampleRequest
		if !decodeJSON(writer, request, &input) {
			return
		}
		sample, err := h.sampleService.Create(input, actor(request))
		if err != nil {
			writeError(writer, err)
			return
		}
		writeJSON(writer, http.StatusCreated, sample)
	default:
		methodNotAllowed(writer)
	}
}

func (h *Handlers) runs(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.CreateRunRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	run, err := h.qc.CreateRun(input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, run)
}

func (h *Handlers) qualityControl(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.CreateQCRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	report, err := h.qc.CreateReport(input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, report)
}

func (h *Handlers) models(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.CreateModelRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	model, err := h.scenarioService.CreateModel(input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, model)
}

func (h *Handlers) scenarios(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.CreateScenarioRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	scenario, err := h.scenarioService.Create(input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, scenario)
}

func (h *Handlers) inversions(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.SubmitInversionRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	result, err := h.inversionService.Submit(input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, result)
}

func (h *Handlers) results(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	filter := repository.QueryFilter{Status: request.URL.Query().Get("status"), SampleID: request.URL.Query().Get("sample_id"), Search: request.URL.Query().Get("search")}
	writeJSON(writer, http.StatusOK, map[string]any{"items": h.inversionService.ListResults(filter)})
}

func (h *Handlers) resultSubresource(writer http.ResponseWriter, request *http.Request) {
	parts := trimPath(request.URL.Path, "/v1/results/")
	if len(parts) != 1 || request.Method != http.MethodGet {
		writeErrorStatus(writer, http.StatusNotFound, "result not found")
		return
	}
	result, err := h.inversionService.GetResult(parts[0])
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, result)
}

func (h *Handlers) reviews(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.ReviewRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	result, bundle, err := h.reviewService.Review(input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"result": result, "evidence": bundle})
}

func (h *Handlers) recompute(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	var input application.RecomputeRequest
	if !decodeJSON(writer, request, &input) {
		return
	}
	job, err := h.reviewService.EnqueueRecompute(input, actor(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, job)
}

func (h *Handlers) dashboard(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	writeJSON(writer, http.StatusOK, h.dashboardService.Snapshot())
}

func (h *Handlers) job(writer http.ResponseWriter, request *http.Request) {
	parts := trimPath(request.URL.Path, "/v1/jobs/")
	if len(parts) != 1 || request.Method != http.MethodGet {
		writeErrorStatus(writer, http.StatusNotFound, "job not found")
		return
	}
	job, ok := h.reviewService.GetJob(parts[0])
	if !ok {
		writeError(writer, domain.ErrNotFound)
		return
	}
	writeJSON(writer, http.StatusOK, job)
}

func (h *Handlers) jobCollection(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"items": h.reviewService.ListJobs()})
}

func (h *Handlers) evidenceBundle(writer http.ResponseWriter, request *http.Request) {
	parts := trimPath(request.URL.Path, "/v1/evidence/")
	if len(parts) != 1 || request.Method != http.MethodGet {
		writeErrorStatus(writer, http.StatusNotFound, "evidence bundle not found")
		return
	}
	bundle, err := h.evidence.Get(parts[0])
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, bundle)
}

func decodeJSON(writer http.ResponseWriter, request *http.Request, destination any) bool {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeErrorStatus(writer, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return false
	}
	return true
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		return
	}
}

func writeError(writer http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrDuplicate):
		status = http.StatusConflict
	case domain.IsRule(err, domain.ErrQualityGate), domain.IsRule(err, domain.ErrUnidentifiable):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrInvalidState):
		status = http.StatusConflict
	}
	writeErrorStatus(writer, status, err.Error())
}

func writeErrorStatus(writer http.ResponseWriter, status int, message string) {
	writeJSON(writer, status, map[string]any{"error": message, "status": status})
}

func methodNotAllowed(writer http.ResponseWriter) {
	writeErrorStatus(writer, http.StatusMethodNotAllowed, "method not allowed")
}

func actor(request *http.Request) string {
	value := strings.TrimSpace(request.Header.Get("X-Actor"))
	if value == "" {
		return "api-client"
	}
	return value
}

func trimPath(path, prefix string) []string {
	value := strings.Trim(strings.TrimPrefix(path, prefix), "/")
	if value == "" {
		return nil
	}
	parts := strings.Split(value, "/")
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}
	return parts
}
