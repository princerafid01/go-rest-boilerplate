package example

import (
	middleware "boilerplate/rest/middlewares"
	"boilerplate/utils"
	"net/http"
	"strconv"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	result, err := h.svc.Get(id, userID)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if result == nil {
		utils.SendError(w, http.StatusNotFound, "Not found")
		return
	}

	utils.SendData(w, http.StatusOK, result)
}
