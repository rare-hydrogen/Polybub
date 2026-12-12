package ComponentHandlers

import (
	"Polybub/Auth/OAuth2"
	"Polybub/Data/Models"
	"Polybub/Data/Services"
	"Polybub/Data/Validators"
	"Polybub/Routes/Jsend"
	"Polybub/Routes/Ui/Wrappers"
	"Polybub/Utilities/Permissions"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

func UserEditHandler(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case "GET":
		getUserEdit(w, req)
	case "PUT":
		putUserEdit(w, req)
	default:
		Jsend.MethodNotAllowed(w, req)
		return
	}
}

func getUserEdit(w http.ResponseWriter, req *http.Request) {
	id, _ := strconv.ParseInt(req.URL.Query().Get("id"), 10, 64)

	// New
	if id == 0 {
		errMsg := "invalid id"
		Jsend.Error(w, req, errors.New(errMsg), errMsg, http.StatusBadRequest)
		return
	}

	// Existing
	data, err := Services.ReadSingleUser(req.Context(), int32(id))
	if err != nil {
		Jsend.InternalServerError(w, req, err)
		return
	}

	Wrappers.TemplateHandler(w, req, "comp.user-edit", data)
}

func putUserEdit(w http.ResponseWriter, req *http.Request) {
	status, err := OAuth2.JwtPermitRequest(req, Permissions.USERS_CRUD, nil)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), status)
		return
	}

	hcu, err := req.URL.Parse(req.Header.Get("hx-current-url"))
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
	}

	id, _ := strconv.ParseInt(hcu.Query().Get("id"), 10, 64)

	// New
	if id == 0 {
		errMsg := "invalid id"
		Jsend.Error(w, req, errors.New(errMsg), errMsg, http.StatusBadRequest)
		return
	}

	var dto Models.User
	decoder := json.NewDecoder(req.Body)
	err = decoder.Decode(&dto)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
		return
	}

	dto.Id = int32(id)

	err = Validators.User(dto)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
		return
	}

	d, err := Services.UpdateUser(req.Context(), dto)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
		return
	}

	Jsend.Success(w, req, d)
}
