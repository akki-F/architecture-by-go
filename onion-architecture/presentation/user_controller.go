package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go-architecture/onion-architecture/application"
)

type UserController struct {
	userService *application.UserApplicationService
}

func NewUserController(userService *application.UserApplicationService) *UserController {
	return &UserController{
		userService: userService,
	}
}

func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "id parameter is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id parameter", http.StatusBadRequest)
		return
	}

	user, err := c.userService.GetUser(id)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// エンティティをJSONに変換して返す
	response := map[string]interface{}{
		"id":    user.ID(),
		"name":  user.Name(),
		"email": user.Email().Value(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
