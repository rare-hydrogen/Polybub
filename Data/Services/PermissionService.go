package Services

import (
	"Polybub/Auth/OAuth2"
	"Polybub/Data"
	"Polybub/Data/Callbacks"
	"Polybub/Data/Models"
	"Polybub/Utilities/Permissions"
	"context"
)

func CreatePermission(ctx context.Context, data Models.Permission) (Models.Permission, error) {
	var db = Data.GetConnection().WithContext(ctx)

	err := db.Model(&Models.Permission{}).
		Save(&data).
		Error
	if err != nil {
		return Models.Permission{}, err
	}

	return data, nil
}

func CreateDefaultPermissions(ctx context.Context, userId int32) error {
	defaultPermissions := []Models.Permission{
		OAuth2.NewPerm("MfaCode", true, true, true, false),
		OAuth2.NewPerm("Dashboard", true, false, false, false),
	}

	for i := 0; i < len(defaultPermissions); i++ {
		defaultPermissions[i].UserId = userId
	}

	var db = Data.GetConnection().WithContext(ctx)

	err := db.Model(&[]Models.Permission{}).
		Save(defaultPermissions).
		Error
	if err != nil {
		return err
	}

	return nil
}

func CreateMinimalPermissions(ctx context.Context, userId int32) error {
	defaultPermissions := []Models.Permission{
		OAuth2.NewPerm("MfaCode", true, true, true, false),
		OAuth2.NewPerm("Dashboard", true, false, false, false),
	}

	for i := 0; i < len(defaultPermissions); i++ {
		defaultPermissions[i].UserId = userId
	}

	var db = Data.GetConnection().WithContext(ctx)

	err := db.Model(&[]Models.Permission{}).
		Save(defaultPermissions).
		Error
	if err != nil {
		return err
	}

	return nil
}

func ReadSinglePermission(ctx context.Context, id int32) (Models.Permission, error) {
	var db = Data.GetConnection().WithContext(ctx)

	single := Models.Permission{}
	err := db.Model(&Models.Permission{}).
		Where("id = ?", id).
		First(&single).
		Error
	if err != nil {
		return Models.Permission{}, err
	}

	return single, nil
}

func ReadUsersPermissions(ctx context.Context, userId int32) ([]Models.Permission, error) {
	var db = Data.GetConnection().WithContext(ctx)

	many := []Models.Permission{}
	err := db.
		Where("user_id = ?", userId).
		Find(&many).Error
	if err != nil {
		return []Models.Permission{}, err
	}

	return many, nil
}

func ReadUsersPermissionsIncludeMissing(ctx context.Context, userId int32) ([]Models.Permission, error) {
	var db = Data.GetConnection().WithContext(ctx)

	many := []Models.Permission{}
	err := db.
		Where("user_id = ?", userId).
		Find(&many).Error
	if err != nil {
		return []Models.Permission{}, err
	}

	// Make a map of all the existing perms
	existing := make(map[string]bool)
	for m := range many {
		existing[many[m].Name] = true
	}

	// Lookup each perm against the list, and add if it doesn't have it
	allPerms := Permissions.ALL_PERMS
	for i := range allPerms {
		if !existing[allPerms[i].Name] {
			missing := OAuth2.NewPerm(allPerms[i].Name, false, false, false, false)
			many = append(many, missing)
		}
	}

	return many, nil
}

func BulkUpdateAllPermissions(ctx context.Context, data []Models.Permission) ([]Models.Permission, error) {
	var db = Data.GetConnection().WithContext(ctx)

	// Bulk add the given perms
	for i := 0; i < len(data); i++ {
		Callbacks.AddAuditFields(ctx, Callbacks.CREATE, &data[i].AuditFields)
	}
	err := db.Model(&Models.Permission{}).
		Save(&data).
		Error
	if err != nil {
		return []Models.Permission{}, err
	}

	return data, nil
}

func SoftDeletePermission(ctx context.Context, id int32) error {
	var db = Data.GetConnection().WithContext(ctx)

	var data = &Models.Permission{
		Id: id,
	}

	err := db.Model(&Models.Permission{}).
		Where("id = ?", data.Id).
		Delete(&data).Error
	if err != nil {
		return err
	}

	return nil
}

func BulkSoftDeletePermissions(ctx context.Context, userId int32) error {
	var db = Data.GetConnection().WithContext(ctx)

	var data = &Models.Permission{}

	// Soft delete all perms
	err := db.Model(&Models.Permission{}).
		Where("user_id = ?", userId).
		Delete(&data).Error
	if err != nil {
		return err
	}

	return nil
}
