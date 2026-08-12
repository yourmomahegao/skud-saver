package main

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"skud/internal/database"
	"skud/internal/models"
	"skud/internal/workers"

	"github.com/joho/godotenv"
)

const (
	colorReset       = "\x1b[0m"
	colorLightPurple = "\x1b[38;5;183m"
	colorLightPink   = "\x1b[38;5;218m"
	colorGray        = "\x1b[38;5;245m"
)

func printSkudSaverLogo() {
	fmt.Printf(
		`%s                                                                                       
 ▄▄▄▄▄▄▄ ▄▄▄   ▄▄▄ ▄▄▄  ▄▄▄ ▄▄▄▄▄▄      ▄▄▄▄▄▄▄   ▄▄▄▄   ▄▄▄▄  ▄▄▄▄  ▄▄▄▄▄▄▄ ▄▄▄▄▄▄▄   
█████▀▀▀ ███ ▄███▀ ███  ███ ███▀▀██▄   █████▀▀▀ ▄██▀▀██▄ ▀███  ███▀ ███▀▀▀▀▀ ███▀▀███▄ 
 ▀████▄  ███████   ███  ███ ███  ███    ▀████▄  ███  ███  ███  ███  ███▄▄    ███▄▄███▀ 
   ▀████ ███▀███▄  ███▄▄███ ███  ███      ▀████ ███▀▀███  ███▄▄███  ███      ███▀▀██▄  
███████▀ ███  ▀███ ▀██████▀ ██████▀    ███████▀ ███  ███   ▀████▀   ▀███████ ███  ▀███ 
                                                                                       
                                                                                       %s`+"\n\r",
		colorLightPurple, colorReset,
	)
}

func beatifulLog(tag string, format string, args ...any) {
	fmt.Printf(
		"%s[%sskud-saver%s] [%s%s%s] %s%s%s\n\r",
		colorReset, colorLightPurple, colorReset,
		colorLightPink, tag, colorReset,
		colorReset, fmt.Sprintf(format, args...), colorReset,
	)
}

func getUserId(users []models.AuthUser, surname string, name string, lastname string) *int {
	for _, user := range users {
		if user.RusFullname == nil {
			continue
		}

		userSplittedName := strings.Split(*user.RusFullname, " ")

		if len(userSplittedName) != 3 {
			continue
		}

		if userSplittedName[0] == surname && userSplittedName[1] == name && userSplittedName[2] == lastname {
			return &user.Id
		}
	}

	return nil
}

func updateSkudInformation(mesDatabase *sql.DB, skudDatabase *sql.DB) error {
	// Getting MES users
	beatifulLog("updateSkudInformation()", "Updating users from MES database...")
	authUsers, err := workers.GetMesUsers(mesDatabase)

	if err != nil {
		return err
	}

	// Getting last SKUD log datetime from MES database
	beatifulLog("updateSkudInformation()", "Getting last SKUD log datetime...")
	lastSkudLogDatetime, err := workers.GetMesLastSkudLogDatetime(mesDatabase)

	startDatetimeRaw := time.Now().AddDate(0, 0, -7)
	startDatetime := &startDatetimeRaw

	endDatetimeRaw := time.Now()
	endDatetime := &endDatetimeRaw

	if lastSkudLogDatetime != nil {
		startDatetime = lastSkudLogDatetime
	}

	// Getting SKUD access logs
	beatifulLog("updateSkudInformation()", "Getting SKUD access logs...")
	skudLogs, err := workers.GetSkudLogs(skudDatabase, startDatetime, endDatetime)

	if err != nil {
		return err
	}

	// Creating SKUD logs for MES database
	var mesSkudLogs []models.MesSkudLog

	for _, skudLog := range skudLogs {
		userId := getUserId(authUsers, skudLog.Surname, skudLog.Name, skudLog.Lastname)

		mesSkudLog := models.MesSkudLog{
			DeviceName:   skudLog.DeviceName,
			PositionName: skudLog.PositionName,
			SkudName:     &skudLog.Name,
			SkudSurname:  &skudLog.Surname,
			SkudLastname: &skudLog.Lastname,
			UserId:       userId,
			LogDatetime:  skudLog.Datetime,
		}

		mesSkudLogs = append(mesSkudLogs, mesSkudLog)
	}

	beatifulLog("updateSkudInformation()", "Inseting SKUD logs to the MES database...")
	err = workers.InsertMesSkudLogs(mesDatabase, mesSkudLogs)

	if err != nil {
		return err
	}

	return nil
}

func mainRunner() {
	printSkudSaverLogo()

	// Loading dotenv file
	err := godotenv.Load()
	if err != nil {
		beatifulLog("main()", "Error loading .env file: %e", err)
		return
	}

	// Connecting to the MES database
	mesDatabase, err := database.ConnectMes()

	if err != nil {
		beatifulLog("main()", "Error connecting to the MES database: %e", err)
		return
	}

	beatifulLog("main()", "Connected to the MES database!")

	// Connecting to the SKUD database
	skudDatabase, err := database.ConnectSkud()

	if err != nil {
		beatifulLog("main()", "Error connecting to the SKUD database: %e", err)
		return
	}

	beatifulLog("main()", "Connected to the SKUD database!")

	// Getting update interval
	updateInterval, err := strconv.Atoi(os.Getenv("UPDATE_INTERVAL_SECONDS"))

	// Creating new ticker
	ticker := time.NewTicker(time.Duration(updateInterval) * time.Second)
	defer ticker.Stop()

	err = updateSkudInformation(mesDatabase, skudDatabase)

	if err != nil {
		beatifulLog("main()", "Error in updateSkudInformation(): %e", err)
		return
	}

	beatifulLog("main()", "Done updating SKUD information!")
	beatifulLog("main()", "Sleeping for %ds...", updateInterval)

	// Updating skud information
	for range ticker.C {
		err = updateSkudInformation(mesDatabase, skudDatabase)

		if err != nil {
			beatifulLog("main()", "Error in updateSkudInformation(): %e", err)
			return
		}

		beatifulLog("main()", "Done updating SKUD information!")
		beatifulLog("main()", "Sleeping for %ds...", updateInterval)
	}
}

func runSafely() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[main] Recovered from panic: %v\n\r", r)
		}
	}()

	mainRunner()
}

func main() {
	for {
		runSafely()
		time.Sleep(time.Second)
	}
}
