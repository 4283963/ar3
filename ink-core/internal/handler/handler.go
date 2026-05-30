package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"ink-core/internal/repository"
	"ink-core/pkg/models"
)

type Handler struct {
	readingRepo *repository.ReadingRepository
	teaSeedRepo *repository.TeaSeedRepository
	damperRepo  *repository.DamperRepository
}

func NewHandler(
	readingRepo *repository.ReadingRepository,
	teaSeedRepo *repository.TeaSeedRepository,
	damperRepo *repository.DamperRepository,
) *Handler {
	return &Handler{
		readingRepo:  readingRepo,
		teaSeedRepo: teaSeedRepo,
		damperRepo:  damperRepo,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/readings", h.HandleReadings)
	mux.HandleFunc("GET /api/temperatures/latest", h.HandleGetLatestTemperatures)
	mux.HandleFunc("GET /api/temperatures/history", h.HandleGetTemperatureHistory)
	mux.HandleFunc("GET /api/health", h.HandleHealth)

	mux.HandleFunc("POST /api/tea-seed/batch", h.HandleTeaSeedBatch)
	mux.HandleFunc("GET /api/tea-seed/batches", h.HandleGetTeaSeedBatches)

	mux.HandleFunc("GET /api/damper/status", h.HandleGetDamperStatus)
	mux.HandleFunc("POST /api/damper/control", h.HandleDamperControl)
	mux.HandleFunc("GET /api/damper/logs", h.HandleGetDamperLogs)
}

func (h *Handler) HandleReadings(w http.ResponseWriter, r *http.Request) {
	var req models.ReadingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.NodeID == "" || len(req.Readings) == 0 {
		http.Error(w, "Missing node_id or readings", http.StatusBadRequest)
		return
	}

	if err := h.readingRepo.InsertReadings(req.NodeID, req.Readings); err != nil {
		http.Error(w, "Failed to insert readings: "+err.Error(), http.StatusInternalServerError)
		return
	}

	now := time.Now().UnixMilli()
	h.readingRepo.UpdateNodeHeartbeat(req.NodeID, now)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Readings received",
		"count":   len(req.Readings),
	})
}

func (h *Handler) HandleGetLatestTemperatures(w http.ResponseWriter, r *http.Request) {
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		nodeID = "node-001"
	}

	temperatures, err := h.readingRepo.GetLatestTemperatures(nodeID)
	if err != nil {
		http.Error(w, "Failed to get temperatures: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   temperatures,
	})
}

func (h *Handler) HandleGetTemperatureHistory(w http.ResponseWriter, r *http.Request) {
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		nodeID = "node-001"
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	readings, err := h.readingRepo.GetTemperatureHistory(nodeID, limit)
	if err != nil {
		http.Error(w, "Failed to get history: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   readings,
	})
}

func (h *Handler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"time":   time.Now().UnixMilli(),
	})
}

func (h *Handler) HandleTeaSeedBatch(w http.ResponseWriter, r *http.Request) {
	var req models.TeaSeedBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.NodeID == "" {
		http.Error(w, "Missing node_id", http.StatusBadRequest)
		return
	}

	if req.CharAreaThreshold == 0 {
		req.CharAreaThreshold = 15.0
	}

	id, err := h.teaSeedRepo.InsertBatch(req)
	if err != nil {
		http.Error(w, "Failed to insert batch: "+err.Error(), http.StatusInternalServerError)
		return
	}

	now := time.Now().UnixMilli()

	response := map[string]interface{}{
		"status":   "success",
		"message":  "Batch received",
		"batch_id": id,
	}

	isOverLimit := req.CharAreaRatio > req.CharAreaThreshold
	response["is_over_limit"] = isOverLimit

	control, err := h.damperRepo.GetControl(req.NodeID)
	if err != nil {
		log.Printf("Warning: failed to get damper control: %v", err)
	} else if control.AutoModeEnabled {
		consecutiveCount, batchIDs, err := h.teaSeedRepo.GetConsecutiveOverLimitCount(req.NodeID, control.ConsecutiveOverLimitThreshold)
		if err != nil {
			log.Printf("Warning: failed to get consecutive count: %v", err)
		} else {
			response["consecutive_over_limit_count"] = consecutiveCount
			response["consecutive_threshold"] = control.ConsecutiveOverLimitThreshold

			if !isOverLimit {
				if consecutiveCount > 0 {
					h.damperRepo.ResetConsecutiveCount(req.NodeID, now)
				}
			} else {
				h.damperRepo.UpdateConsecutiveCount(req.NodeID, consecutiveCount, now)

				if consecutiveCount >= control.ConsecutiveOverLimitThreshold {
					newOpening := control.CurrentOpening - control.StepDown
					reason := "连续 " + strconv.Itoa(consecutiveCount) + " 锅茶籽焦黑面积超标，自动减小风门"

					signalResult, err := h.damperRepo.AdjustDamper(
						req.NodeID, newOpening, reason, consecutiveCount, batchIDs, now)
					if err != nil {
						log.Printf("Failed to adjust damper: %v", err)
					}
					response["auto_action"] = map[string]interface{}{
						"action":         "close_damper",
						"from_opening":   control.CurrentOpening,
						"to_opening":    newOpening,
						"reason":        reason,
						"signal_result": signalResult,
					}
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) HandleGetTeaSeedBatches(w http.ResponseWriter, r *http.Request) {
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		nodeID = "node-001"
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	batches, err := h.teaSeedRepo.GetRecentBatches(nodeID, limit)
	if err != nil {
		http.Error(w, "Failed to get batches: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   batches,
	})
}

func (h *Handler) HandleGetDamperStatus(w http.ResponseWriter, r *http.Request) {
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		nodeID = "node-001"
	}

	control, err := h.damperRepo.GetControl(nodeID)
	if err != nil {
		http.Error(w, "Failed to get damper status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	status := models.DamperStatusResponse{
		AutoModeEnabled:               control.AutoModeEnabled,
		CurrentOpening:          control.CurrentOpening,
		TargetOpening:           control.TargetOpening,
		ConsecutiveOverLimitCount:    control.ConsecutiveOverLimitCount,
		ConsecutiveOverLimitThreshold: control.ConsecutiveOverLimitThreshold,
		LastAction:            control.LastAction,
		LastActionReason:      control.LastActionReason,
		LastActionTime:          control.LastActionTime,
		LastSignalResult:      control.LastSignalResult,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   status,
	})
}

func (h *Handler) HandleDamperControl(w http.ResponseWriter, r *http.Request) {
	var req models.DamperControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.NodeID == "" {
		req.NodeID = "node-001"
	}

	now := time.Now().UnixMilli()
	response := map[string]interface{}{
		"status": "success",
	}

	if req.AutoModeEnabled != nil {
		operator := req.Operator
		if operator == "" {
			operator = "web_user"
		}

		err := h.damperRepo.UpdateAutoMode(req.NodeID, *req.AutoModeEnabled, operator, now)
		if err != nil {
			http.Error(w, "Failed to update auto mode: "+err.Error(), http.StatusInternalServerError)
			return
		}
		response["auto_mode_updated"] = true
		response["auto_mode_enabled"] = *req.AutoModeEnabled
	}

	if req.TargetOpening != nil {
		control, err := h.damperRepo.GetControl(req.NodeID)
		if err != nil {
			http.Error(w, "Failed to get damper control: "+err.Error(), http.StatusInternalServerError)
			return
		}

		action := "hold"
		if *req.TargetOpening > control.CurrentOpening {
			action = "open"
		} else if *req.TargetOpening < control.CurrentOpening {
			action = "close"
		}
		reason := "手动调节风门: " + action
		signalResult, err := h.damperRepo.AdjustDamper(req.NodeID, *req.TargetOpening, reason, 0, nil, now)
		if err != nil {
			http.Error(w, "Failed to adjust damper: "+err.Error(), http.StatusInternalServerError)
			return
		}
		response["damper_adjusted"] = true
		response["signal_result"] = signalResult
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) HandleGetDamperLogs(w http.ResponseWriter, r *http.Request) {
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		nodeID = "node-001"
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	logs, err := h.damperRepo.GetActionLogs(nodeID, limit)
	if err != nil {
		http.Error(w, "Failed to get damper logs: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   logs,
	})
}
