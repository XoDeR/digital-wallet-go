package migration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/XoDeR/digital-wallet-go/pkg/logger"
	"github.com/jmoiron/sqlx"
)

const DefaultNamespace = "app"

type Manager struct {
	db            *sqlx.DB
	migrationsDir string
}

func NewManager(db *sqlx.DB, migrationsDir string) *Manager {
	return &Manager{db: db, migrationsDir: migrationsDir}
}

type MigrationFile struct {
	Version     int
	Description string
	Namespace   string
	UpSQL       string
	DownSQL     string
}

func (m *Manager) ensureMigrationsTable(ctx context.Context) error {
	_, err := m.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version     BIGINT       NOT NULL,
			namespace   VARCHAR(50)  NOT NULL,
			dirty       BOOLEAN      NOT NULL DEFAULT FALSE,
			applied_at  TIMESTAMPTZ  DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (namespace, version)
		);
	`)
	return err
}

func (m *Manager) getCurrentVersion(ctx context.Context, namespace string) (int, bool, error) {
	var version int
	var dirty bool
	err := m.db.QueryRowContext(ctx, `
		SELECT version, dirty FROM schema_migrations
		WHERE namespace = $1 ORDER BY version DESC LIMIT 1
	`, namespace).Scan(&version, &dirty)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return version, dirty, nil
}

func (m *Manager) setVersion(ctx context.Context, namespace string, version int, dirty bool) error {
	_, err := m.db.ExecContext(ctx, `
		INSERT INTO schema_migrations (namespace, version, dirty, applied_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (namespace, version)
		DO UPDATE SET dirty = $3, applied_at = $4
	`, namespace, version, dirty, time.Now().UTC())
	return err
}

func (m *Manager) loadMigrationFiles(namespace string) ([]MigrationFile, error) {
	namespacePath := filepath.Join(m.migrationsDir, namespace)
	if _, err := os.Stat(namespacePath); os.IsNotExist(err) {
		return []MigrationFile{}, nil
	}
	files, err := os.ReadDir(namespacePath)
	if err != nil {
		return nil, fmt.Errorf("read migration directory: %w", err)
	}

	migrations := map[int]*MigrationFile{}
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		filename := file.Name()
		parts := strings.Split(filename, "_")
		if len(parts) < 2 {
			continue
		}
		version, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		content, err := os.ReadFile(filepath.Join(namespacePath, filename))
		if err != nil {
			return nil, fmt.Errorf("read migration file %s: %w", filename, err)
		}
		if migrations[version] == nil {
			migrations[version] = &MigrationFile{Version: version, Namespace: namespace}
		}
		if strings.HasSuffix(filename, ".up.sql") {
			migrations[version].UpSQL = string(content)
			desc := strings.Join(parts[1:], "_")
			migrations[version].Description = strings.TrimSuffix(desc, ".up.sql")
		} else if strings.HasSuffix(filename, ".down.sql") {
			migrations[version].DownSQL = string(content)
		}
	}

	result := make([]MigrationFile, 0, len(migrations))
	for _, mig := range migrations {
		result = append(result, *mig)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Version < result[j].Version })
	return result, nil
}

func (m *Manager) Migrate(ctx context.Context) error {
	return m.MigrateNamespace(ctx, DefaultNamespace)
}

func (m *Manager) MigrateNamespace(ctx context.Context, namespace string) error {
	log := logger.FromContext(ctx)
	if err := m.ensureMigrationsTable(ctx); err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}
	currentVersion, dirty, err := m.getCurrentVersion(ctx, namespace)
	if err != nil {
		return fmt.Errorf("get current version: %w", err)
	}
	if dirty {
		return fmt.Errorf("namespace %s is dirty at version %d", namespace, currentVersion)
	}
	migrations, err := m.loadMigrationFiles(namespace)
	if err != nil {
		return err
	}
	pending := make([]MigrationFile, 0)
	for _, mig := range migrations {
		if mig.Version > currentVersion {
			pending = append(pending, mig)
		}
	}
	if len(pending) == 0 {
		log.Info("No pending migrations", "namespace", namespace, "current_version", currentVersion)
		return nil
	}
	for _, mig := range pending {
		if err := m.applyMigration(ctx, mig); err != nil {
			return fmt.Errorf("apply migration %d: %w", mig.Version, err)
		}
		log.Info("Applied migration", "namespace", namespace, "version", mig.Version, "description", mig.Description)
	}
	return nil
}

func (m *Manager) applyMigration(ctx context.Context, mig MigrationFile) error {
	tx, err := m.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = m.setVersion(ctx, mig.Namespace, mig.Version, true); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, mig.UpSQL); err != nil {
		return fmt.Errorf("execute up sql: %w", err)
	}
	if err = m.setVersion(ctx, mig.Namespace, mig.Version, false); err != nil {
		return err
	}
	return tx.Commit()
}
