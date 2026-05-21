package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"org-structure-api/internal/service"

	"gorm.io/gorm"
)

type Handler struct {
	service *service.Service
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{service: service.New(db)}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/departments/", h.departments)
	return logging(mux)
}

func (h *Handler) departments(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/departments/")
	parts := splitPath(path)

	if r.Method == http.MethodPost && len(parts) == 0 {
		h.createDepartment(w, r)
		return
	}

	if len(parts) == 1 {
		id, ok := parseID(parts[0])
		if !ok {
			writeError(w, http.StatusNotFound, "department not found")
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.getDepartment(w, r, id)
		case http.MethodPatch:
			h.updateDepartment(w, r, id)
		case http.MethodDelete:
			h.deleteDepartment(w, r, id)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return
	}

	if r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "employees" {
		id, ok := parseID(parts[0])
		if !ok {
			writeError(w, http.StatusNotFound, "department not found")
			return
		}
		h.createEmployee(w, r, id)
		return
	}

	writeError(w, http.StatusNotFound, "not found")
}

func (h *Handler) createDepartment(w http.ResponseWriter, r *http.Request) {
	var input service.DepartmentCreate
	if !decodeJSON(w, r, &input) {
		return
	}

	response, err := h.service.CreateDepartment(input)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *Handler) createEmployee(w http.ResponseWriter, r *http.Request, departmentID uint) {
	var body struct {
		FullName string  `json:"full_name"`
		Position string  `json:"position"`
		HiredAt  *string `json:"hired_at"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	var hiredAt *time.Time
	if body.HiredAt != nil {
		parsed, err := time.Parse("2006-01-02", *body.HiredAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "hired_at must be a date in YYYY-MM-DD format")
			return
		}
		hiredAt = &parsed
	}

	response, err := h.service.CreateEmployee(departmentID, service.EmployeeCreate{
		FullName: body.FullName,
		Position: body.Position,
		HiredAt:  hiredAt,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *Handler) getDepartment(w http.ResponseWriter, r *http.Request, id uint) {
	depth := 1
	if raw := r.URL.Query().Get("depth"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 || parsed > 5 {
			writeError(w, http.StatusBadRequest, "depth must be an integer from 0 to 5")
			return
		}
		depth = parsed
	}

	includeEmployees := true
	if raw := r.URL.Query().Get("include_employees"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "include_employees must be true or false")
			return
		}
		includeEmployees = parsed
	}

	response, err := h.service.GetDepartment(id, depth, includeEmployees)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) updateDepartment(w http.ResponseWriter, r *http.Request, id uint) {
	var raw map[string]json.RawMessage
	if !decodeJSON(w, r, &raw) {
		return
	}

	var input service.DepartmentUpdate
	if value, ok := raw["name"]; ok {
		var name string
		if err := json.Unmarshal(value, &name); err != nil {
			writeError(w, http.StatusBadRequest, "name must be a string")
			return
		}
		input.Name = &name
	}

	if value, ok := raw["parent_id"]; ok {
		input.ParentIDSet = true
		if string(value) != "null" {
			var parentID uint
			if err := json.Unmarshal(value, &parentID); err != nil {
				writeError(w, http.StatusBadRequest, "parent_id must be an integer or null")
				return
			}
			input.ParentID = &parentID
		}
	}

	response, err := h.service.UpdateDepartment(id, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) deleteDepartment(w http.ResponseWriter, r *http.Request, id uint) {
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "cascade"
	}

	var reassignTo *uint
	if raw := r.URL.Query().Get("reassign_to_department_id"); raw != "" {
		parsed, ok := parseID(raw)
		if !ok {
			writeError(w, http.StatusBadRequest, "reassign_to_department_id must be a positive integer")
			return
		}
		reassignTo = &parsed
	}

	if err := h.service.DeleteDepartment(id, mode, reassignTo); err != nil {
		writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func splitPath(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return []string{}
	}
	return strings.Split(path, "/")
}

func parseID(raw string) (uint, bool) {
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || value == 0 {
		return 0, false
	}
	return uint(value), true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return false
	}
	return true
}

func writeServiceError(w http.ResponseWriter, err error) {
	var validation service.ValidationError
	switch {
	case errors.As(err, &validation):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "validation failed", "fields": validation.Fields})
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, service.ErrConflict):
		writeError(w, http.StatusConflict, "conflict")
	case errors.Is(err, service.ErrReassignRequired):
		writeError(w, http.StatusBadRequest, "reassign_to_department_id is required")
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
