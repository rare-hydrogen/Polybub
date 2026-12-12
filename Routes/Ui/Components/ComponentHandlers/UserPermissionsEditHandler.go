package ComponentHandlers

import (
	"Polybub/Auth/OAuth2"
	"Polybub/Data/Models"
	"Polybub/Data/Services"
	"Polybub/Routes/Jsend"
	"Polybub/Routes/Ui/Wrappers"
	"Polybub/Utilities/Permissions"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

func UserPermissionsEditHandler(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case "GET":
		getUserPermissionsEdit(w, req)
	case "POST":
		postUserPermissionsEdit(w, req)
	default:
		Jsend.MethodNotAllowed(w, req)
		return
	}
}

func getUserPermissionsEdit(w http.ResponseWriter, req *http.Request) {
	userId, err := Jsend.GetQueryParamId(w, req, "user-id")
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
	}

	userPerms, err := Services.ReadUsersPermissionsIncludeMissing(req.Context(), userId)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusInternalServerError)
	}

	data := userPerms
	Wrappers.TemplateHandler(w, req, "comp.user-permissions-edit", data)
}

func postUserPermissionsEdit(w http.ResponseWriter, req *http.Request) {
	status, err := OAuth2.JwtPermitRequest(req, Permissions.USER_PERMISSIONS_CRUD, nil)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), status)
		return
	}

	hcu, err := url.Parse(req.Header.Get("hx-current-url"))
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
	}

	userId, err := strconv.ParseInt(hcu.Query().Get("user-id"), 10, 64)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
	}

	if userId != 1 {
	}

	var dto map[string]interface{}
	decoder := json.NewDecoder(req.Body)
	err = decoder.Decode(&dto)
	if err != nil {
		Jsend.Error(w, req, err, err.Error(), http.StatusBadRequest)
		return
	}

	// Restructure JSON into useable map
	restructure := make(map[string]Models.Permission)
	for d := range dto {
		// Split the returned json into useable parts
		parts := strings.Split(d, ".")

		// Ensure the perm is real
		pos := slices.IndexFunc(Permissions.ALL_PERMS, func(p Models.Permission) bool {
			return p.Name == parts[0]
		})
		if pos == -1 {
			Jsend.Error(w, req, err, "invalid permission name found", http.StatusBadRequest)
			return
		}

		// Target
		target := restructure[parts[0]]

		if parts[1] == "IsCreate" {
			target.IsCreate = true
		} else if parts[1] == "IsRead" {
			target.IsRead = true
		} else if parts[1] == "IsUpdate" {
			target.IsUpdate = true
		} else if parts[1] == "IsDelete" {
			target.IsDelete = true
		} else {
			Jsend.Error(w, req, err, "invalid CRUD operation requested", http.StatusBadRequest)
			return
		}

		// Add other data
		target.Name = parts[0]
		target.UserId = int32(userId)

		restructure[parts[0]] = target
	}

	// Get Perms list from map
	perms := []Models.Permission{}
	for r := range restructure {
		// TODO: right here, if you enter 1, 1, 1, 1 create perms, they gen messed up during append
		perms = append(perms, restructure[r])
	}

	// Delete existing and add new
	err = Services.BulkSoftDeletePermissions(req.Context(), int32(userId))
	data, err := Services.BulkUpdateAllPermissions(req.Context(), perms)

	Jsend.Success(w, req, data)
}
