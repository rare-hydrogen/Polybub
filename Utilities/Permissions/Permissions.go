package Permissions

import (
	"Polybub/Auth/OAuth2"
	"Polybub/Data/Models"
)

// Basic system perms allowing users to attempt to authenticate with MFA
var MFA_CODE_R = OAuth2.NewPerm("MfaCode", false, true, false, false)

// Other permissions
var MFA_CODE_CRU = OAuth2.NewPerm("MfaCode", true, true, true, false)
var DASHBOARD_R = OAuth2.NewPerm("Dashboard", false, true, false, false)
var USERS_CRUD = OAuth2.NewPerm("Users", true, true, true, true)
var USER_PERMISSIONS_CRUD = OAuth2.NewPerm("UserPermissions", true, true, true, true)
var FOOBARS_CRUD = OAuth2.NewPerm("FooBars", true, true, true, true)

// Don't forget to add your new perms to the list
var ALL_PERMS = []Models.Permission{
	MFA_CODE_R,
	MFA_CODE_CRU,
	DASHBOARD_R,
	USERS_CRUD,
	USER_PERMISSIONS_CRUD,
}
