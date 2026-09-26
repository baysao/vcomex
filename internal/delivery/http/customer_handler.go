package http

import (
	"encoding/json"
	"net/http"

	"fcom-trading-platform/internal/infrastructure/security"
	appsec "fcom-trading-platform/internal/security"
	"fcom-trading-platform/internal/usecase/customer"
)

type CustomerHandler struct {
	service *customer.CustomerService
}

func NewCustomerHandler(service *customer.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: service}
}

func (h *CustomerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req customer.CreateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	actor := security.ActorFromContext(r.Context())
	if actor.UserID == "" {
		actor = security.Actor{
			UserID:   r.Header.Get("X-User-ID"),
			Role:     r.Header.Get("X-User-Role"),
			Username: r.Header.Get("X-User-Name"),
		}
	}
	req.Actor = actor

	cust, err := h.service.CreateCustomer(r.Context(), req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    cust,
	})
}

func (h *CustomerHandler) SubmitToMXV(w http.ResponseWriter, r *http.Request, id string) {
	appsec.SetSecurityHeaders(w)
	if err := appsec.ValidateID(id); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "invalid id",
		})
		return
	}

	actor := security.ActorFromContext(r.Context())
	if actor.UserID == "" {
		actor = security.Actor{
			UserID:   r.Header.Get("X-User-ID"),
			Role:     r.Header.Get("X-User-Role"),
			Username: r.Header.Get("X-User-Name"),
		}
	}

	err := h.service.SubmitToMXV(r.Context(), id, actor)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Submitted to MXV successfully",
	})
}

func (h *CustomerHandler) ApproveCustomer(w http.ResponseWriter, r *http.Request, id string) {
	appsec.SetSecurityHeaders(w)
	if err := appsec.ValidateID(id); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "invalid id",
		})
		return
	}

	var body struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	body.Note = appsec.SanitizeText(body.Note, appsec.MaxFreeTextLen)

	actor := security.ActorFromContext(r.Context())
	if actor.UserID == "" {
		actor = security.Actor{
			UserID:   r.Header.Get("X-User-ID"),
			Role:     r.Header.Get("X-User-Role"),
			Username: r.Header.Get("X-User-Name"),
		}
	}

	err := h.service.ApproveCustomer(r.Context(), id, actor, body.Note)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Customer approved successfully",
	})
}

func (h *CustomerHandler) RejectCustomer(w http.ResponseWriter, r *http.Request, id string) {
	appsec.SetSecurityHeaders(w)
	if err := appsec.ValidateID(id); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "invalid id",
		})
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	body.Reason = appsec.SanitizeText(body.Reason, appsec.MaxFreeTextLen)

	actor := security.ActorFromContext(r.Context())
	if actor.UserID == "" {
		actor = security.Actor{
			UserID:   r.Header.Get("X-User-ID"),
			Role:     r.Header.Get("X-User-Role"),
			Username: r.Header.Get("X-User-Name"),
		}
	}

	err := h.service.RejectCustomer(r.Context(), id, actor, body.Reason)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Customer rejected successfully",
	})
}

func (h *CustomerHandler) GetCustomerDetail(w http.ResponseWriter, r *http.Request, id string) {
	appsec.SetSecurityHeaders(w)
	if err := appsec.ValidateID(id); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "invalid id",
		})
		return
	}

	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "Customer not found",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    detail,
	})
}
