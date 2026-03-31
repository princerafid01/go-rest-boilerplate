package example

import (
	"boilerplate/domain"
	middleware "boilerplate/rest/middlewares"
	"boilerplate/utils"
	"encoding/json"
	"net/http"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	result, err := h.svc.Create(domain.Example{
		UserID: userID,
		Name:   req.Name,
	})
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	utils.SendData(w, http.StatusCreated, result)
}
