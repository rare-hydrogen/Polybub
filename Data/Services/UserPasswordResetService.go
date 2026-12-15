package Services

import (
	"Polybub/Data"
	"Polybub/Data/Callbacks"
	"Polybub/Data/Models"
	"Polybub/Utilities/Smtp"
	"context"
	"crypto/rand"
)

func AddResetKeyThenDeleteOthers(ctx context.Context, userId int32, givenEmail string) error {
	var db = Data.GetConnection().WithContext(ctx)

	data := Models.UserPasswordReset{
		UserId:   userId,
		ResetKey: rand.Text(),
	}

	err := db.Model(&Models.UserPasswordReset{}).
		Save(&data).
		Error
	if err != nil {
		return err
	}

	// Get all other passwords
	invalid := []Models.UserPasswordReset{}
	err = db.Model(&Models.UserPasswordReset{}).
		Where("user_id = ?", userId).
		Where("reset_key != ?", data.ResetKey).
		Find(&invalid).
		Error
	if err != nil {
		return err
	}

	if len(invalid) != 0 {
		// Delete all other passwords
		for i := 0; i < len(invalid); i++ {
			Callbacks.AddSystemAuditFields(Callbacks.DELETE, &invalid[i].AuditFields)
		}
		err = db.Model(&Models.UserPasswordReset{}).
			Save(invalid).
			Delete(invalid). // TODO order is wrong for some reason, probably the save
			Error
		if err != nil {
			return err
		}
	}

	_, err = Smtp.SendgridEmail(data.UserId, data.ResetKey, givenEmail)
	if err != nil {
		return err
	}

	return nil
}

func GetResetKey(ctx context.Context, userId int32) (string, error) {
	var db = Data.GetConnection().WithContext(ctx)

	single := Models.UserPasswordReset{}
	err := db.Model(&Models.UserPasswordReset{}).
		Where("user_id = ?", userId).
		First(&single).
		Error
	if err != nil {
		return "", err
	}

	return single.ResetKey, nil
}

func DeleteAllResetKeys(ctx context.Context, userId int32) error {
	var db = Data.GetConnection().WithContext(ctx)

	err := db.Model(&Models.UserPasswordReset{}).
		Where("user_id = ?", userId).
		Delete(&Models.UserPasswordReset{}).
		Error
	if err != nil {
		return err
	}

	return nil
}
