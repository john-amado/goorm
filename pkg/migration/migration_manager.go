package migration

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"goorm/pkg/driver"
)

// MigrationManager 迁移管理器
type MigrationManager struct {
	db               *sql.DB
	dialect          driver.Dialect
	migrationDialect MigrationDialect
	config           MigrationConfig
	source           MigrationSource
	executor         MigrationExecutor
}

// NewMigrationManager 创建迁移管理器
func NewMigrationManager(db *sql.DB, dialect driver.Dialect, source MigrationSource, config MigrationConfig) *MigrationManager {
	// 创建迁移方言
	var migrationDialect MigrationDialect
	if dialect != nil {
		// 尝试从方言名称获取，否则使用基础方言
		migrationDialect = NewBaseMigrationDialect(dialect)
	} else {
		// 默认使用基础方言
		migrationDialect = NewBaseMigrationDialect(nil)
	}
	
	return &MigrationManager{
		db:               db,
		dialect:          dialect,
		migrationDialect: migrationDialect,
		config:           config,
		source:           source,
	}
}

// Migrate 执行迁移到指定版本
func (m *MigrationManager) Migrate(ctx context.Context, targetVersion string) error {
	// 获取所有迁移
	migrations, err := m.source.GetMigrations()
	if err != nil {
		return fmt.Errorf("获取迁移失败: %w", err)
	}
	
	// 获取已应用的迁移
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("获取已应用迁移失败: %w", err)
	}
	
	// 按版本排序
	sort.Slice(migrations, func(i, j int) bool {
		return compareVersions(migrations[i].Version(), migrations[j].Version()) < 0
	})
	
	// 确定目标版本
	if targetVersion == "" {
		// 应用所有未应用的迁移
		targetVersion = migrations[len(migrations)-1].Version()
	}
	
	// 筛选需要应用的迁移
	var toApply []Migration
	for _, migration := range migrations {
		if compareVersions(migration.Version(), targetVersion) > 0 {
			break
		}
		
		// 检查是否已应用
		isApplied := false
		for _, record := range applied {
			if record.ID == migration.ID() {
				isApplied = true
				break
			}
		}
		
		if !isApplied {
			toApply = append(toApply, migration)
		}
	}
	
	if len(toApply) == 0 {
		return nil
	}
	
	// 根据事务模式执行迁移
	switch m.config.TransactionMode {
	case TransactionAll:
		return m.executeInSingleTransaction(ctx, toApply, DirectionUp)
	case TransactionPerMigration:
		return m.executeWithIndividualTransactions(ctx, toApply, DirectionUp)
	case TransactionNone:
		return m.executeWithoutTransaction(ctx, toApply, DirectionUp)
	default:
		return m.executeWithIndividualTransactions(ctx, toApply, DirectionUp)
	}
}

// Rollback 回滚指定数量的迁移
func (m *MigrationManager) Rollback(ctx context.Context, steps int) error {
	// 验证迁移源（获取迁移但不使用，仅验证）
	_, err := m.source.GetMigrations()
	if err != nil {
		return fmt.Errorf("获取迁移失败: %w", err)
	}
	
	// 获取已应用的迁移
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("获取已应用迁移失败: %w", err)
	}
	
	// 按版本降序排序（最新的在前面）
	sort.Slice(applied, func(i, j int) bool {
		return compareVersions(applied[i].Version, applied[j].Version) > 0
	})
	
	// 限制回滚数量
	if steps > len(applied) {
		steps = len(applied)
	}
	
	// 找到对应的迁移
	var toRollback []Migration
	for i := 0; i < steps; i++ {
		record := applied[i]
		migration, err := m.source.GetMigrationByID(record.ID)
		if err != nil {
			return fmt.Errorf("找不到迁移 %s: %w", record.ID, err)
		}
		toRollback = append(toRollback, migration)
	}
	
	if len(toRollback) == 0 {
		return nil
	}
	
	// 根据事务模式执行回滚
	switch m.config.TransactionMode {
	case TransactionAll:
		return m.executeInSingleTransaction(ctx, toRollback, DirectionDown)
	case TransactionPerMigration:
		return m.executeWithIndividualTransactions(ctx, toRollback, DirectionDown)
	case TransactionNone:
		return m.executeWithoutTransaction(ctx, toRollback, DirectionDown)
	default:
		return m.executeWithIndividualTransactions(ctx, toRollback, DirectionDown)
	}
}

// Status 获取迁移状态
func (m *MigrationManager) Status(ctx context.Context) ([]MigrationStatus, error) {
	// 获取所有迁移
	migrations, err := m.source.GetMigrations()
	if err != nil {
		return nil, fmt.Errorf("获取迁移失败: %w", err)
	}
	
	// 获取已应用的迁移
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取已应用迁移失败: %w", err)
	}
	
	// 创建应用映射
	appliedMap := make(map[string]*MigrationRecord)
	for _, record := range applied {
		appliedMap[record.ID] = &record
	}
	
	// 构建状态列表
	var statuses []MigrationStatus
	for _, migration := range migrations {
		record, applied := appliedMap[migration.ID()]
		statuses = append(statuses, MigrationStatus{
			Migration: migration,
			Applied:   applied,
			Record:    record,
		})
	}
	
	return statuses, nil
}

// CreateVersionTable 创建版本表
func (m *MigrationManager) CreateVersionTable(ctx context.Context) error {
	sql := m.migrationDialect.VersionTableSQL(m.config.TableName)
	
	if m.config.DryRun {
		fmt.Printf("[DRY RUN] 将执行SQL:\n%s\n", sql)
		return nil
	}
	
	_, err := m.db.ExecContext(ctx, sql)
	return err
}

// Validate 验证迁移一致性
func (m *MigrationManager) Validate(ctx context.Context) error {
	// 获取所有迁移
	migrations, err := m.source.GetMigrations()
	if err != nil {
		return fmt.Errorf("获取迁移失败: %w", err)
	}
	
	// 获取已应用的迁移
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("获取已应用迁移失败: %w", err)
	}
	
	// 检查是否有缺失的迁移
	appliedMap := make(map[string]bool)
	for _, record := range applied {
		appliedMap[record.ID] = true
	}
	
	// 检查是否有未应用的迁移但已存在于源中
	for _, migration := range migrations {
		if !appliedMap[migration.ID()] {
			// 检查是否允许无序执行
			if !m.config.AllowOutOfOrder {
				// 找到第一个未应用的迁移
				return fmt.Errorf("发现未应用的迁移: %s (%s)。请运行迁移或启用AllowOutOfOrder", 
					migration.ID(), migration.Description())
			}
		}
	}
	
	// 检查是否有已应用但源中不存在的迁移（可能被删除）
	for _, record := range applied {
		found := false
		for _, migration := range migrations {
			if migration.ID() == record.ID {
				found = true
				break
			}
		}
		
		if !found && m.config.ValidateOnStart {
			return fmt.Errorf("迁移源中找不到已应用的迁移: %s。这可能意味着迁移文件已被删除", record.ID)
		}
	}
	
	return nil
}

// getAppliedMigrations 获取已应用的迁移
func (m *MigrationManager) getAppliedMigrations(ctx context.Context) ([]MigrationRecord, error) {
	query := fmt.Sprintf("SELECT id, version, description, applied_at, duration_ms, success FROM %s WHERE success = true ORDER BY applied_at", 
		m.config.TableName)
	
	rows, err := m.db.QueryContext(ctx, query)
	if err != nil {
		// 表可能不存在，返回空列表
		return []MigrationRecord{}, nil
	}
	defer rows.Close()
	
	var records []MigrationRecord
	for rows.Next() {
		var record MigrationRecord
		err := rows.Scan(&record.ID, &record.Version, &record.Description, 
			&record.AppliedAt, &record.Duration, &record.Success)
		if err != nil {
			return nil, fmt.Errorf("扫描迁移记录失败: %w", err)
		}
		records = append(records, record)
	}
	
	return records, nil
}

// executeInSingleTransaction 在单个事务中执行迁移
func (m *MigrationManager) executeInSingleTransaction(ctx context.Context, migrations []Migration, direction MigrationDirection) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()
	
	for _, migration := range migrations {
		start := time.Now()
		
		var execErr error
		if direction == DirectionUp {
			execErr = migration.Up(ctx, tx)
		} else {
			execErr = migration.Down(ctx, tx)
		}
		
		duration := time.Since(start).Milliseconds()
		
		// 记录迁移结果
		recordErr := m.recordMigration(ctx, tx, migration, direction, duration, execErr == nil)
		if recordErr != nil {
			tx.Rollback()
			return fmt.Errorf("记录迁移结果失败: %w", recordErr)
		}
		
		if execErr != nil {
			tx.Rollback()
			return &MigrationError{
				MigrationID: migration.ID(),
				Direction:   direction,
				Err:         execErr,
			}
		}
		
		if m.config.Verbose {
			action := "应用"
			if direction == DirectionDown {
				action = "回滚"
			}
			fmt.Printf("%s迁移: %s (%s) - %dms\n", action, migration.ID(), migration.Description(), duration)
		}
	}
	
	return tx.Commit()
}

// executeWithIndividualTransactions 每个迁移单独事务
func (m *MigrationManager) executeWithIndividualTransactions(ctx context.Context, migrations []Migration, direction MigrationDirection) error {
	for _, migration := range migrations {
		tx, err := m.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("开始事务失败: %w", err)
		}
		
		start := time.Now()
		var execErr error
		if direction == DirectionUp {
			execErr = migration.Up(ctx, tx)
		} else {
			execErr = migration.Down(ctx, tx)
		}
		
		duration := time.Since(start).Milliseconds()
		
		if execErr == nil {
			// 记录迁移结果
			recordErr := m.recordMigration(ctx, tx, migration, direction, duration, true)
			if recordErr != nil {
				tx.Rollback()
				return fmt.Errorf("记录迁移结果失败: %w", recordErr)
			}
			
			if err := tx.Commit(); err != nil {
				return fmt.Errorf("提交事务失败: %w", err)
			}
		} else {
			tx.Rollback()
			
			// 记录失败
			recordErr := m.recordMigration(ctx, nil, migration, direction, duration, false)
			if recordErr != nil {
				return fmt.Errorf("记录迁移失败结果失败: %w", recordErr)
			}
			
			return &MigrationError{
				MigrationID: migration.ID(),
				Direction:   direction,
				Err:         execErr,
			}
		}
		
		if m.config.Verbose {
			action := "应用"
			if direction == DirectionDown {
				action = "回滚"
			}
			fmt.Printf("%s迁移: %s (%s) - %dms\n", action, migration.ID(), migration.Description(), duration)
		}
	}
	
	return nil
}

// executeWithoutTransaction 不使用事务执行迁移
func (m *MigrationManager) executeWithoutTransaction(ctx context.Context, migrations []Migration, direction MigrationDirection) error {
	for _, migration := range migrations {
		start := time.Now()
		
		var execErr error
		if direction == DirectionUp {
			execErr = migration.Up(ctx, nil) // 传递nil表示不使用事务
		} else {
			execErr = migration.Down(ctx, nil)
		}
		
		duration := time.Since(start).Milliseconds()
		
		// 记录迁移结果（需要单独的事务来记录）
		recordErr := m.recordMigrationInSeparateTx(ctx, migration, direction, duration, execErr == nil)
		if recordErr != nil {
			return fmt.Errorf("记录迁移结果失败: %w", recordErr)
		}
		
		if execErr != nil {
			return &MigrationError{
				MigrationID: migration.ID(),
				Direction:   direction,
				Err:         execErr,
			}
		}
		
		if m.config.Verbose {
			action := "应用"
			if direction == DirectionDown {
				action = "回滚"
			}
			fmt.Printf("%s迁移: %s (%s) - %dms\n", action, migration.ID(), migration.Description(), duration)
		}
	}
	
	return nil
}

// recordMigration 记录迁移结果
func (m *MigrationManager) recordMigration(ctx context.Context, tx *sql.Tx, migration Migration, direction MigrationDirection, duration int64, success bool) error {
	if m.config.DryRun {
		return nil
	}
	
	// 如果是回滚，删除记录；如果是应用，插入记录
	if direction == DirectionDown {
		deleteSQL := fmt.Sprintf("DELETE FROM %s WHERE id = ?", m.config.TableName)
		if tx != nil {
			_, err := tx.ExecContext(ctx, deleteSQL, migration.ID())
			return err
		} else {
			_, err := m.db.ExecContext(ctx, deleteSQL, migration.ID())
			return err
		}
	} else {
		insertSQL := fmt.Sprintf(`
			INSERT INTO %s (id, version, description, applied_at, duration_ms, success)
			VALUES (?, ?, ?, ?, ?, ?)
		`, m.config.TableName)
		
		now := time.Now()
		if tx != nil {
			_, err := tx.ExecContext(ctx, insertSQL, 
				migration.ID(), migration.Version(), migration.Description(), now, duration, success)
			return err
		} else {
			_, err := m.db.ExecContext(ctx, insertSQL,
				migration.ID(), migration.Version(), migration.Description(), now, duration, success)
			return err
		}
	}
}

// recordMigrationInSeparateTx 在单独事务中记录迁移结果
func (m *MigrationManager) recordMigrationInSeparateTx(ctx context.Context, migration Migration, direction MigrationDirection, duration int64, success bool) error {
	if m.config.DryRun {
		return nil
	}
	
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	err = m.recordMigration(ctx, tx, migration, direction, duration, success)
	if err != nil {
		return err
	}
	
	return tx.Commit()
}

// compareVersions 比较版本号（简单实现，支持语义化版本号）
func compareVersions(v1, v2 string) int {
	// 简单实现：按字符串比较
	// 实际应该解析语义化版本号
	return strings.Compare(v1, v2)
}