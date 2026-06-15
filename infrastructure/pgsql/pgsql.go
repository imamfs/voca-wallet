package pgsql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type PostgresConfig struct {
	Host, Port, User, Password, Name, SSLMode string
	MaxIdleConns, MaxOpenConns                int
	MaxConnLifetime                           time.Duration
}

type Postgres struct {
	DB *gorm.DB
}

func NewPostgresDb(cfg PostgresConfig) (*Postgres, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
	)

	postgresCfg := postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: false,
	}

	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	}

	db, err := gorm.Open(postgres.New(postgresCfg), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("Open postgres connection failed, error: %w\n", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("Failed to get sql.DB, error: %w\n", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := ping(ctx, sqlDB, 10*time.Second); err != nil {
		return nil, err
	}

	dbPoolConfig(sqlDB, cfg)

	return &Postgres{DB: db}, nil
}

func ping(ctx context.Context, db *sql.DB, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("Ping Postgres failed, error: %w\n", err)
	}
	return nil
}

func dbPoolConfig(db *sql.DB, cfg PostgresConfig) {
	if cfg.MaxConnLifetime > 0 {
		db.SetConnMaxLifetime(cfg.MaxConnLifetime)
	}

	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}

	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
}

func (p *Postgres) Close() error {
	sqlDB, err := p.DB.DB()

	if err != nil {
		return err
	}

	return sqlDB.Close()
}
