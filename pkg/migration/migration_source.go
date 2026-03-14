package migration

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileSource 文件系统迁移源
type FileSource struct {
	directory string
	pattern   string
	migrations map[string]Migration
}

// NewFileSource 创建文件系统迁移源
func NewFileSource(directory string) *FileSource {
	return &FileSource{
		directory:  directory,
		pattern:    "*.sql", // 默认匹配SQL文件
		migrations: make(map[string]Migration),
	}
}

// WithPattern 设置文件匹配模式
func (fs *FileSource) WithPattern(pattern string) *FileSource {
	fs.pattern = pattern
	return fs
}

// GetMigrations 获取所有迁移
func (fs *FileSource) GetMigrations() ([]Migration, error) {
	if len(fs.migrations) == 0 {
		if err := fs.scanDirectory(); err != nil {
			return nil, err
		}
	}
	
	// 转换为切片
	migrations := make([]Migration, 0, len(fs.migrations))
	for _, migration := range fs.migrations {
		migrations = append(migrations, migration)
	}
	
	// 按版本排序
	sort.Slice(migrations, func(i, j int) bool {
		return compareVersions(migrations[i].Version(), migrations[j].Version()) < 0
	})
	
	return migrations, nil
}

// GetMigrationByID 根据ID获取迁移
func (fs *FileSource) GetMigrationByID(id string) (Migration, error) {
	if len(fs.migrations) == 0 {
		if err := fs.scanDirectory(); err != nil {
			return nil, err
		}
	}
	
	migration, exists := fs.migrations[id]
	if !exists {
		return nil, fmt.Errorf("迁移 %s 不存在", id)
	}
	
	return migration, nil
}

// scanDirectory 扫描目录加载迁移文件
func (fs *FileSource) scanDirectory() error {
	entries, err := os.ReadDir(fs.directory)
	if err != nil {
		return fmt.Errorf("读取迁移目录失败: %w", err)
	}
	
	// 第一步：收集所有迁移文件
	migrationFiles := make(map[string]*migrationFileInfo)
	
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		filename := entry.Name()
		matched, err := filepath.Match(fs.pattern, filename)
		if err != nil {
			return fmt.Errorf("文件模式匹配失败: %w", err)
		}
		
		if !matched {
			continue
		}
		
		// 解析文件名
		info, err := parseMigrationFilename(filename)
		if err != nil {
			// 不是有效的迁移文件名，跳过
			continue
		}
		
		if existing, exists := migrationFiles[info.baseName]; exists {
			// 合并up/down文件
			if info.isUp {
				existing.upFile = filename
			} else if info.isDown {
				existing.downFile = filename
			}
		} else {
			migrationFiles[info.baseName] = &migrationFileInfo{
				version:    info.version,
				name:       info.name,
				baseName:   info.baseName,
				upFile:     "",
				downFile:   "",
			}
			if info.isUp {
				migrationFiles[info.baseName].upFile = filename
			} else if info.isDown {
				migrationFiles[info.baseName].downFile = filename
			}
		}
	}
	
	// 第二步：创建迁移对象
	for _, fileInfo := range migrationFiles {
		// 读取SQL内容
		var upSQL, downSQL string
		
		if fileInfo.upFile != "" {
			upContent, err := os.ReadFile(filepath.Join(fs.directory, fileInfo.upFile))
			if err != nil {
				return fmt.Errorf("读取迁移文件 %s 失败: %w", fileInfo.upFile, err)
			}
			upSQL = string(upContent)
		}
		
		if fileInfo.downFile != "" {
			downContent, err := os.ReadFile(filepath.Join(fs.directory, fileInfo.downFile))
			if err != nil {
				return fmt.Errorf("读取迁移文件 %s 失败: %w", fileInfo.downFile, err)
			}
			downSQL = string(downContent)
		}
		
		// 创建迁移
		migration := NewSQLMigration(
			fileInfo.version,
			fileInfo.name,
			fmt.Sprintf("Migration %s", fileInfo.name),
			upSQL,
			downSQL,
		)
		
		fs.migrations[migration.ID()] = migration
	}
	
	return nil
}

// migrationFileInfo 迁移文件信息
type migrationFileInfo struct {
	version  string
	name     string
	baseName string // version_name
	upFile   string
	downFile string
}

// filenameInfo 文件名解析结果
type filenameInfo struct {
	version  string
	name     string
	baseName string
	isUp     bool
	isDown   bool
}

// parseMigrationFilename 解析迁移文件名
// 支持的格式：
// 1. 001_initial.up.sql -> version="001", name="initial", direction="up"
// 2. 001_initial.down.sql -> version="001", name="initial", direction="down"
// 3. 001_initial.sql -> version="001", name="initial" (包含up和down)
func parseMigrationFilename(filename string) (*filenameInfo, error) {
	// 移除扩展名
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	
	// 分割为版本和名称部分
	parts := strings.SplitN(base, "_", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("无效的迁移文件名格式: %s", filename)
	}
	
	version := parts[0]
	namePart := parts[1]
	
	// 检查是否有方向后缀 (.up 或 .down)
	var isUp, isDown bool
	name := namePart
	
	if strings.HasSuffix(namePart, ".up") {
		isUp = true
		name = strings.TrimSuffix(namePart, ".up")
	} else if strings.HasSuffix(namePart, ".down") {
		isDown = true
		name = strings.TrimSuffix(namePart, ".down")
	}
	
	return &filenameInfo{
		version:  version,
		name:     name,
		baseName: fmt.Sprintf("%s_%s", version, name),
		isUp:     isUp,
		isDown:   isDown,
	}, nil
}

// EmbedSource 嵌入文件系统迁移源（用于go:embed）
type EmbedSource struct {
	fs       fs.FS
	pattern  string
	migrations map[string]Migration
}

// NewEmbedSource 创建嵌入文件系统迁移源
func NewEmbedSource(fs fs.FS) *EmbedSource {
	return &EmbedSource{
		fs:        fs,
		pattern:   "*.sql",
		migrations: make(map[string]Migration),
	}
}

// WithPattern 设置文件匹配模式
func (es *EmbedSource) WithPattern(pattern string) *EmbedSource {
	es.pattern = pattern
	return es
}

// GetMigrations 获取所有迁移
func (es *EmbedSource) GetMigrations() ([]Migration, error) {
	if len(es.migrations) == 0 {
		if err := es.scanFS(); err != nil {
			return nil, err
		}
	}
	
	migrations := make([]Migration, 0, len(es.migrations))
	for _, migration := range es.migrations {
		migrations = append(migrations, migration)
	}
	
	sort.Slice(migrations, func(i, j int) bool {
		return compareVersions(migrations[i].Version(), migrations[j].Version()) < 0
	})
	
	return migrations, nil
}

// GetMigrationByID 根据ID获取迁移
func (es *EmbedSource) GetMigrationByID(id string) (Migration, error) {
	if len(es.migrations) == 0 {
		if err := es.scanFS(); err != nil {
			return nil, err
		}
	}
	
	migration, exists := es.migrations[id]
	if !exists {
		return nil, fmt.Errorf("迁移 %s 不存在", id)
	}
	
	return migration, nil
}

// scanFS 扫描嵌入文件系统
func (es *EmbedSource) scanFS() error {
	entries, err := fs.ReadDir(es.fs, ".")
	if err != nil {
		return fmt.Errorf("读取嵌入文件系统失败: %w", err)
	}
	
	migrationFiles := make(map[string]*migrationFileInfo)
	
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		filename := entry.Name()
		matched, err := filepath.Match(es.pattern, filename)
		if err != nil {
			return fmt.Errorf("文件模式匹配失败: %w", err)
		}
		
		if !matched {
			continue
		}
		
		info, err := parseMigrationFilename(filename)
		if err != nil {
			continue
		}
		
		if existing, exists := migrationFiles[info.baseName]; exists {
			if info.isUp {
				existing.upFile = filename
			} else if info.isDown {
				existing.downFile = filename
			}
		} else {
			migrationFiles[info.baseName] = &migrationFileInfo{
				version:    info.version,
				name:       info.name,
				baseName:   info.baseName,
				upFile:     "",
				downFile:   "",
			}
			if info.isUp {
				migrationFiles[info.baseName].upFile = filename
			} else if info.isDown {
				migrationFiles[info.baseName].downFile = filename
			}
		}
	}
	
	for _, fileInfo := range migrationFiles {
		var upSQL, downSQL string
		
		if fileInfo.upFile != "" {
			upContent, err := fs.ReadFile(es.fs, fileInfo.upFile)
			if err != nil {
				return fmt.Errorf("读取嵌入迁移文件 %s 失败: %w", fileInfo.upFile, err)
			}
			upSQL = string(upContent)
		}
		
		if fileInfo.downFile != "" {
			downContent, err := fs.ReadFile(es.fs, fileInfo.downFile)
			if err != nil {
				return fmt.Errorf("读取嵌入迁移文件 %s 失败: %w", fileInfo.downFile, err)
			}
			downSQL = string(downContent)
		}
		
		migration := NewSQLMigration(
			fileInfo.version,
			fileInfo.name,
			fmt.Sprintf("Migration %s", fileInfo.name),
			upSQL,
			downSQL,
		)
		
		es.migrations[migration.ID()] = migration
	}
	
	return nil
}

// GoFileSource Go文件迁移源
type GoFileSource struct {
	directory string
	migrations map[string]Migration
}

// NewGoFileSource 创建Go文件迁移源
func NewGoFileSource(directory string) *GoFileSource {
	return &GoFileSource{
		directory:  directory,
		migrations: make(map[string]Migration),
	}
}

// GetMigrations 获取所有迁移
func (gfs *GoFileSource) GetMigrations() ([]Migration, error) {
	// 实现需要解析Go文件，提取迁移函数
	// 这是一个简化实现，实际需要完整的Go解析
	return nil, fmt.Errorf("Go文件迁移源尚未实现")
}

// GetMigrationByID 根据ID获取迁移
func (gfs *GoFileSource) GetMigrationByID(id string) (Migration, error) {
	return nil, fmt.Errorf("Go文件迁移源尚未实现")
}

// InMemorySource 内存迁移源
type InMemorySource struct {
	migrations []Migration
}

// NewInMemorySource 创建内存迁移源
func NewInMemorySource(migrations []Migration) *InMemorySource {
	return &InMemorySource{
		migrations: migrations,
	}
}

// GetMigrations 获取所有迁移
func (ims *InMemorySource) GetMigrations() ([]Migration, error) {
	// 返回副本
	result := make([]Migration, len(ims.migrations))
	copy(result, ims.migrations)
	
	sort.Slice(result, func(i, j int) bool {
		return compareVersions(result[i].Version(), result[j].Version()) < 0
	})
	
	return result, nil
}

// GetMigrationByID 根据ID获取迁移
func (ims *InMemorySource) GetMigrationByID(id string) (Migration, error) {
	for _, migration := range ims.migrations {
		if migration.ID() == id {
			return migration, nil
		}
	}
	return nil, fmt.Errorf("迁移 %s 不存在", id)
}

// AddMigration 添加迁移
func (ims *InMemorySource) AddMigration(migration Migration) {
	ims.migrations = append(ims.migrations, migration)
}

// SimpleSQLMigrationSource 简单SQL迁移源（单文件包含up和down）
type SimpleSQLMigrationSource struct {
	migrations []Migration
}

// NewSimpleSQLMigrationSource 创建简单SQL迁移源
func NewSimpleSQLMigrationSource() *SimpleSQLMigrationSource {
	return &SimpleSQLMigrationSource{
		migrations: []Migration{},
	}
}

// AddMigration 添加迁移
func (ssms *SimpleSQLMigrationSource) AddMigration(version, name, upSQL, downSQL string) {
	migration := NewSQLMigration(version, name, fmt.Sprintf("Migration %s", name), upSQL, downSQL)
	ssms.migrations = append(ssms.migrations, migration)
}

// GetMigrations 获取所有迁移
func (ssms *SimpleSQLMigrationSource) GetMigrations() ([]Migration, error) {
	result := make([]Migration, len(ssms.migrations))
	copy(result, ssms.migrations)
	
	sort.Slice(result, func(i, j int) bool {
		return compareVersions(result[i].Version(), result[j].Version()) < 0
	})
	
	return result, nil
}

// GetMigrationByID 根据ID获取迁移
func (ssms *SimpleSQLMigrationSource) GetMigrationByID(id string) (Migration, error) {
	for _, migration := range ssms.migrations {
		if migration.ID() == id {
			return migration, nil
		}
	}
	return nil, fmt.Errorf("迁移 %s 不存在", id)
}