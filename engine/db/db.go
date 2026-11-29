package db

import (
	"fmt"

	"github.com/z46-dev/gosqlite"
	"github.com/z46-dev/tallyscore/engine/config"
)

var (
	Driver       *gosqlite.Driver
	CheckResults *gosqlite.RegisteredStruct[CheckResult]
	opts         gosqlite.MigrationOptions = gosqlite.MigrationOptions{
		AllowDestructive: false,
	}
)

func Init() (err error) {
	if Driver, err = gosqlite.Begin(config.Conf.Database.FilePath); err != nil {
		return
	}

	if CheckResults, err = registerAndMigrate[CheckResult](opts); err != nil {
		return
	}

	return
}

// registerAndMigrate registers a database type and applies its migrations.
func registerAndMigrate[T any](opts gosqlite.MigrationOptions) (registered *gosqlite.RegisteredStruct[T], err error) {
	if registered, err = gosqlite.Register(Driver, *new(T)); err != nil {
		err = fmt.Errorf("failed to register struct: %w", err)
		return
	}

	var migrationReport *gosqlite.MigrationReport
	if migrationReport, err = registered.Migrate(opts); err != nil {
		err = fmt.Errorf("failed to migrate struct: %w", err)
		return
	}

	if migrationReport != nil && migrationReport.Rebuilt {
		fmt.Printf("Migration report indicates that the struct was rebuilt: %+v\n", migrationReport)
	}

	return
}
