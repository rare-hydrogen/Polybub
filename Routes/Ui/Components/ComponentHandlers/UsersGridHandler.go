package ComponentHandlers

import (
	"Polybub/Data/Pagination"
	"Polybub/Data/Services"
	"Polybub/Routes/Jsend"
	"Polybub/Routes/Ui/Wrappers"
	"net/http"
)

func UsersGridHandler(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case "GET":
		getUsersGrid(w, req)
	default:
		Jsend.MethodNotAllowed(w, req)
		return
	}
}

func getUsersGrid(w http.ResponseWriter, req *http.Request) {
	_, err := Pagination.GetPaginationFromRequest(req) // Pagination
	if err != nil {
		Jsend.Error(w, req, err, "invalid pagination values", http.StatusBadRequest)
		return
	}

	data, err := Services.ReadManyUser(req.Context())
	if err != nil {
		Jsend.InternalServerError(w, req, err)
		return
	}

	Wrappers.TemplateHandler(w, req, "comp.users-grid", data)
}
