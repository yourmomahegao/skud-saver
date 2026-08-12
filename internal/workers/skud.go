package workers

import (
	"database/sql"
	"time"

	"skud/internal/models"
)

func GetSkudLogs(skudDatabase *sql.DB, startDatetime *time.Time, endDatetime *time.Time) ([]models.SkudLog, error) {
	rows, err := skudDatabase.Query(`select
										di.Name as "device_name",
										ap.Name as "position_name",
										pl.Name as "surname",
										pl.FirstName as "name",
										pl.MidName as "lastname",
										pld.TimeVal as "datetime"
									from pLogData pld
									left join pList pl on pl.ID = pld.HozOrgan
									left join DevItems di on di.GIndex = pld.ReaderIndex
									left join AcessPoint ap on ap.GIndex = pld.DoorIndex
									where pl.ID is not null 
										and (pld.TimeVal > @p1 and pld.TimeVal < @p2)
									order by pld.TimeVal asc;`,
		startDatetime.Add(3*time.Hour).Format("2006-02-01 15:04:05"),
		endDatetime.Add(3*time.Hour).Format("2006-02-01 15:04:05"))

	if err != nil {
		return nil, err
	}

	var skudLogs []models.SkudLog

	for rows.Next() {
		var skudLog models.SkudLog

		if err = rows.Scan(&skudLog.DeviceName, &skudLog.PositionName, &skudLog.Surname, &skudLog.Name, &skudLog.Lastname, &skudLog.Datetime); err != nil {
			return nil, err
		}

		if skudLog.DeviceName == nil || skudLog.PositionName == nil {
			continue
		}

		skudLog.Datetime = skudLog.Datetime.Add(-3 * time.Hour)

		skudLogs = append(skudLogs, skudLog)
	}

	return skudLogs, nil
}
