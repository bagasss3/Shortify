package command

import (
	"log"

	"github.com/bagasss3/Shortify/internal/infrastructure/database"
	"github.com/pressly/goose"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:     "migrate",
	Aliases: []string{"m"},
	Short:   "run migrate db server",
	Long:    "Start running migrate db server",
	Run:     migrate,
}

func init() {
	migrateCmd.PersistentFlags().String("direction", "up", "migration direction up / down")
	RootCmd.AddCommand(migrateCmd)
}

func migrate(cmd *cobra.Command, args []string) {
	direction := cmd.Flag("direction").Value.String()

	// Set Goose dialect to PostgreSQL
	err := goose.SetDialect("postgres")
	if err != nil {
		log.Fatalf("Failed to set Goose dialect: %v", err)
	}

	goose.SetTableName("schema_migrations")
	database.InitDB()
	defer database.CloseDB()

	sqlDB, err := database.PostgresDB.DB()
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}

	migrationDir := "./db/migration"
	switch direction {
	case "up":
		err = goose.Up(sqlDB, migrationDir)
	case "down":
		err = goose.Down(sqlDB, migrationDir)
	default:
		log.Fatalf("Unknown migration direction: %s", direction)
	}

	if err != nil {
		log.Fatalf("Failed to apply migrations in direction '%s': %v", direction, err)
	}

	log.Printf("Migrations applied successfully in direction: %s", direction)
}
