package api

import (
	"29-09-2025-download_service/internal/job"
	"encoding/json"
	"net/http"
	"strings"
)

type Dependencies interface {
	EnqueueJob(urls []string) *job.Job
	GetJobStatus(id string) (job.JobStatusResponse, bool)
}

type Handler struct {
	deps Dependencies
}

func NewHandler(deps Dependencies) *Handler {
	return &Handler{deps: deps}
}

type newJobRequest struct {
	URLs []string `json:"urls"`
}

func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req newJobRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || len(req.URLs) == 0 {
		http.Error(w, "invalid request body expected json array of urls", http.StatusBadRequest)
		return
	}

	j := h.deps.EnqueueJob(req.URLs)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"job_id": j.ID})
}

func (h *Handler) GetJobStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 || parts[2] == "" {
		http.Error(w, "invalid job id", http.StatusBadRequest)
		return
	}
	jobID := parts[2]

	status, ok := h.deps.GetJobStatus(jobID)
	if !ok {
		http.Error(w, "job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
