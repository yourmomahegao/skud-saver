package main

import (
	"context"
	"database/sql"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"skud/internal/database"
	"skud/internal/models"
	"skud/internal/utils"
	"skud/internal/workers"

	"github.com/joho/godotenv"
)

const defaultUpdateInterval = 60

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
	utils.BeatifulLog("updateSkudInformation()", "Updating users from MES database...")
	authUsers, err := workers.GetMesUsers(mesDatabase)

	if err != nil {
		return err
	}

	// Getting last SKUD log datetime from MES database
	utils.BeatifulLog("updateSkudInformation()", "Getting last SKUD log datetime...")
	lastSkudLogDatetime, err := workers.GetMesLastSkudLogDatetime(mesDatabase)

	if err != nil {
		return err
	}

	startDatetimeRaw := time.Now().UTC().AddDate(0, 0, -7)
	startDatetime := &startDatetimeRaw

	endDatetimeRaw := time.Now().UTC()
	endDatetime := &endDatetimeRaw

	if lastSkudLogDatetime != nil {
		startDatetime = lastSkudLogDatetime
	}

	// Getting SKUD access logs
	utils.BeatifulLog("updateSkudInformation()", "Getting SKUD access logs...")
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

	utils.BeatifulLog("updateSkudInformation()", "Inseting SKUD logs to the MES database...")
	err = workers.InsertMesSkudLogs(mesDatabase, mesSkudLogs)

	if err != nil {
		return err
	}

	return nil
}

// runSafely runs updateSkudInformation, converting a panic into a logged error
// so that a single bad iteration never tears the whole process down.
func runSafely(mesDatabase *sql.DB, skudDatabase *sql.DB) {
	defer func() {
		if r := recover(); r != nil {
			utils.BeatifulLog("main()", "Recovered from panic in updateSkudInformation(): %v", r)
		}
	}()

	if err := updateSkudInformation(mesDatabase, skudDatabase); err != nil {
		utils.BeatifulLog("main()", "Error in updateSkudInformation(): %e", err)
		return
	}

	utils.BeatifulLog("main()", "Done updating SKUD information!")
}

// connectWithRetry keeps trying to open a database connection until it succeeds
// or the context is cancelled.
func connectWithRetry(ctx context.Context, name string, connect func() (*sql.DB, error)) (*sql.DB, error) {
	for {
		db, err := connect()
		if err == nil {
			utils.BeatifulLog("main()", "Connected to the %s database!", name)
			return db, nil
		}

		utils.BeatifulLog("main()", "Error connecting to the %s database: %e", name, err)

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}

func main() {
	utils.PrintSkudSaverLogo()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Loading dotenv file
	if err := godotenv.Load(); err != nil {
		utils.BeatifulLog("main()", "Error loading .env file: %e", err)
		return
	}

	// Getting update interval
	updateInterval, err := strconv.Atoi(os.Getenv("UPDATE_INTERVAL_SECONDS"))
	if err != nil || updateInterval <= 0 {
		utils.BeatifulLog("main()", "Invalid UPDATE_INTERVAL_SECONDS, falling back to %ds", defaultUpdateInterval)
		updateInterval = defaultUpdateInterval
	}

	// Connecting to the MES database
	mesDatabase, err := connectWithRetry(ctx, "MES", database.ConnectMes)
	if err != nil {
		return
	}
	defer mesDatabase.Close()

	// Connecting to the SKUD database
	skudDatabase, err := connectWithRetry(ctx, "SKUD", database.ConnectSkud)
	if err != nil {
		return
	}
	defer skudDatabase.Close()

	ticker := time.NewTicker(time.Duration(updateInterval) * time.Second)
	defer ticker.Stop()

	runSafely(mesDatabase, skudDatabase)
	utils.BeatifulLog("main()", "Sleeping for %ds...", updateInterval)

	for {
		select {
		case <-ctx.Done():
			utils.BeatifulLog("main()", "Shutdown signal received, closing database connections...")
			return
		case <-ticker.C:
			runSafely(mesDatabase, skudDatabase)
			utils.BeatifulLog("main()", "Sleeping for %ds...", updateInterval)
		}
	}
}
