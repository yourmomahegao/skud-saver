package workers

import (
	"database/sql"
	"time"

	"skud/internal/models"
)

func GetMesLastSkudLogDatetime(mesDatabase *sql.DB) (*time.Time, error) {
	rows, err := mesDatabase.Query(`select max(sl.log_datetime) from public.skud_logs sl limit 1;`)

	if err != nil {
		return nil, err
	}

	var logDatetime *time.Time

	for rows.Next() {
		if err = rows.Scan(&logDatetime); err != nil {
			return nil, err
		}
	}

	return logDatetime, nil
}

func GetMesUsers(mesDatabase *sql.DB) ([]models.AuthUser, error) {
	rows, err := mesDatabase.Query(`select * from public.auth_users au;`)

	if err != nil {
		return nil, err
	}

	var authUsers []models.AuthUser

	for rows.Next() {
		var authUser models.AuthUser
		if err = rows.Scan(&authUser.Id, &authUser.Rfid, &authUser.EngLastname, &authUser.RusLastname, &authUser.Active, &authUser.Email, &authUser.GroupId, &authUser.AvatarPath, &authUser.RusFullname, &authUser.EngFullname, &authUser.InsertionDatetime, &authUser.Height, &authUser.ClothingSize, &authUser.ShoeSize, &authUser.GlovesSize, &authUser.FrameId, &authUser.ShiftId); err != nil {
			return nil, err
		}

		authUsers = append(authUsers, authUser)
	}

	return authUsers, nil
}

func InsertMesSkudLogs(db *sql.DB, logs []models.MesSkudLog) error {
	if len(logs) == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("copy skud_logs (device_name, position_name, skud_name, skud_surname, skud_lastname, user_id, log_datetime) from stdin")
	if err != nil {
		return err
	}

	for _, l := range logs {
		if _, err := stmt.Exec(l.DeviceName, l.PositionName, l.SkudName, l.SkudSurname, l.SkudLastname, l.UserId, l.LogDatetime); err != nil {
			return err
		}
	}

	if _, err := stmt.Exec(); err != nil {
		return err
	}

	if err := stmt.Close(); err != nil {
		return err
	}

	return tx.Commit()
}
