package database

import (
	"fmt"
	"sync"

	"GOST-Manager/backend/models"
	"GOST-Manager/backend/utils"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	dbInstance *gorm.DB
	dbMu       sync.RWMutex
)

// InitDatabase opens the SQLite database in WAL mode and runs schema migrations.
func InitDatabase() (*gorm.DB, error) {
	dbMu.Lock()
	defer dbMu.Unlock()

	if dbInstance != nil {
		return dbInstance, nil
	}

	paths, err := utils.GetAppPaths()
	if err != nil {
		return nil, fmt.Errorf("resolve app paths failed: %w", err)
	}

	dsn := fmt.Sprintf("%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", paths.DatabaseFile)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite database failed: %w", err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.SetMaxOpenConns(1) // SQLite single-writer safety
		sqlDB.SetMaxIdleConns(1)
	}

	if err := db.AutoMigrate(
		&models.Node{},
		&models.ProxyChain{},
		&models.ProxyChainNode{},
		&models.GostServiceItem{},
		&models.GovernanceResource{},
		&models.TLSCertificate{},
		&models.SettingItem{},
		&models.TestHistory{},
	); err != nil {
		return nil, fmt.Errorf("database auto-migrate failed: %w", err)
	}

	dbInstance = db
	return dbInstance, nil
}

// GetDB returns the active GORM database handle.
func GetDB() *gorm.DB {
	dbMu.RLock()
	defer dbMu.RUnlock()
	return dbInstance
}

// CloseDatabase cleanly closes the SQLite connection (useful on app shutdown and test teardown).
func CloseDatabase() error {
	dbMu.Lock()
	defer dbMu.Unlock()
	if dbInstance == nil {
		return nil
	}
	sqlDB, err := dbInstance.DB()
	dbInstance = nil
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
