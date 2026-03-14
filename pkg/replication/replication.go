package replication

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"
)

// ReplicationMode 读写分离模式
type ReplicationMode int

const (
	// AutoMode 自动模式：读操作使用从库，写操作使用主库
	AutoMode ReplicationMode = iota
	
	// MasterOnly 只使用主库
	MasterOnly
	
	// SlaveOnly 只使用从库（只读）
	SlaveOnly
	
	// CustomMode 自定义模式：通过标签或配置指定
	CustomMode
)

// OperationType 操作类型
type OperationType int

const (
	// ReadOperation 读操作
	ReadOperation OperationType = iota
	
	// WriteOperation 写操作
	WriteOperation
	
	// TransactionOperation 事务操作
	TransactionOperation
)

// DatabaseRole 数据库角色
type DatabaseRole string

const (
	// MasterRole 主库角色
	MasterRole DatabaseRole = "master"
	
	// SlaveRole 从库角色
	SlaveRole DatabaseRole = "slave"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	// DSN 数据库连接字符串
	DSN string
	
	// Role 数据库角色（master/slave）
	Role DatabaseRole
	
	// Weight 权重（用于负载均衡）
	Weight int
	
	// HealthCheckInterval 健康检查间隔
	HealthCheckInterval time.Duration
	
	// MaxRetries 最大重试次数
	MaxRetries int
	
	// RetryDelay 重试延迟
	RetryDelay time.Duration
}

// ReplicationConfig 读写分离配置
type ReplicationConfig struct {
	// Mode 读写分离模式
	Mode ReplicationMode
	
	// Master 主库配置
	Master DatabaseConfig
	
	// Slaves 从库配置列表
	Slaves []DatabaseConfig
	
	// LoadBalancingStrategy 负载均衡策略
	LoadBalancingStrategy string // "round-robin", "weighted", "random"
	
	// HealthCheckEnabled 是否启用健康检查
	HealthCheckEnabled bool
	
	// FailoverEnabled 是否启用故障转移
	FailoverEnabled bool
	
	// ReadFromMasterWhenNoSlave 当没有可用从库时是否从主库读取
	ReadFromMasterWhenNoSlave bool
	
	// DefaultTimeout 默认超时时间
	DefaultTimeout time.Duration
}

// DatabaseNode 数据库节点
type DatabaseNode struct {
	Config DatabaseConfig
	DB     *sql.DB
	mu     sync.RWMutex
	healthy bool
	lastHealthCheck time.Time
	failures int
}

// ReplicationManager 读写分离管理器
type ReplicationManager struct {
	config ReplicationConfig
	master *DatabaseNode
	slaves []*DatabaseNode
	slaveIndex int
	mu       sync.RWMutex
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// NewReplicationManager 创建读写分离管理器
func NewReplicationManager(config ReplicationConfig) (*ReplicationManager, error) {
	ctx, cancel := context.WithCancel(context.Background())
	
	manager := &ReplicationManager{
		config: config,
		ctx:    ctx,
		cancel: cancel,
	}
	
	// 初始化主库
	masterNode, err := manager.initDatabaseNode(config.Master)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("初始化主库失败: %w", err)
	}
	manager.master = masterNode
	
	// 初始化从库
	for _, slaveConfig := range config.Slaves {
		slaveNode, err := manager.initDatabaseNode(slaveConfig)
		if err != nil {
			// 记录错误但不中断初始化
			fmt.Printf("初始化从库失败 (DSN: %s): %v\n", slaveConfig.DSN, err)
			continue
		}
		manager.slaves = append(manager.slaves, slaveNode)
	}
	
	// 启动健康检查
	if config.HealthCheckEnabled {
		manager.startHealthCheck()
	}
	
	return manager, nil
}

// initDatabaseNode 初始化数据库节点
func (m *ReplicationManager) initDatabaseNode(config DatabaseConfig) (*DatabaseNode, error) {
	db, err := sql.Open("mysql", config.DSN)
	if err != nil {
		return nil, fmt.Errorf("打开数据库连接失败: %w", err)
	}
	
	// 配置连接池
	if config.HealthCheckInterval > 0 {
		db.SetConnMaxLifetime(config.HealthCheckInterval * 2)
	}
	
	// 测试连接
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	defer cancel()
	
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("数据库连接测试失败: %w", err)
	}
	
	return &DatabaseNode{
		Config: config,
		DB:     db,
		healthy: true,
		lastHealthCheck: time.Now(),
	}, nil
}

// GetReadDB 获取用于读操作的数据库连接
func (m *ReplicationManager) GetReadDB() (*sql.DB, error) {
	return m.GetDB(ReadOperation, "")
}

// GetWriteDB 获取用于写操作的数据库连接
func (m *ReplicationManager) GetWriteDB() (*sql.DB, error) {
	return m.GetDB(WriteOperation, "")
}

// GetDB 获取数据库连接
// operation: 操作类型
// hint: 提示信息（如标签、表名等）
func (m *ReplicationManager) GetDB(operation OperationType, hint string) (*sql.DB, error) {
	switch m.config.Mode {
	case MasterOnly:
		return m.getMasterDB()
	case SlaveOnly:
		if operation == WriteOperation || operation == TransactionOperation {
			return nil, fmt.Errorf("只读模式不支持写操作")
		}
		return m.getSlaveDB(hint)
	case AutoMode:
		if operation == ReadOperation {
			return m.getSlaveDB(hint)
		}
		return m.getMasterDB()
	case CustomMode:
		// 根据hint决定使用哪个数据库
		if hint == "master" {
			return m.getMasterDB()
		}
		if hint == "slave" {
			return m.getSlaveDB(hint)
		}
		// 默认行为
		if operation == ReadOperation {
			return m.getSlaveDB(hint)
		}
		return m.getMasterDB()
	default:
		return m.getMasterDB()
	}
}

// getMasterDB 获取主库连接
func (m *ReplicationManager) getMasterDB() (*sql.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	if m.master == nil {
		return nil, fmt.Errorf("主库未配置")
	}
	
	m.master.mu.RLock()
	defer m.master.mu.RUnlock()
	
	if !m.master.healthy {
		return nil, fmt.Errorf("主库不可用")
	}
	
	return m.master.DB, nil
}

// getSlaveDB 获取从库连接（负载均衡）
func (m *ReplicationManager) getSlaveDB(hint string) (*sql.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	if len(m.slaves) == 0 {
		if m.config.ReadFromMasterWhenNoSlave {
			return m.getMasterDB()
		}
		return nil, fmt.Errorf("没有可用的从库")
	}
	
	// 选择从库策略
	var selectedSlave *DatabaseNode
	
	switch m.config.LoadBalancingStrategy {
	case "weighted":
		selectedSlave = m.selectSlaveByWeight()
	case "random":
		selectedSlave = m.selectSlaveRandom()
	default: // "round-robin"
		selectedSlave = m.selectSlaveRoundRobin()
	}
	
	if selectedSlave == nil {
		if m.config.ReadFromMasterWhenNoSlave {
			return m.getMasterDB()
		}
		return nil, fmt.Errorf("没有可用的从库")
	}
	
	selectedSlave.mu.RLock()
	defer selectedSlave.mu.RUnlock()
	
	if !selectedSlave.healthy {
		// 尝试其他从库
		return m.getSlaveDB(hint)
	}
	
	return selectedSlave.DB, nil
}

// selectSlaveRoundRobin 轮询选择从库
func (m *ReplicationManager) selectSlaveRoundRobin() *DatabaseNode {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 查找健康从库
	var healthySlaves []*DatabaseNode
	for _, slave := range m.slaves {
		slave.mu.RLock()
		healthy := slave.healthy
		slave.mu.RUnlock()
		
		if healthy {
			healthySlaves = append(healthySlaves, slave)
		}
	}
	
	if len(healthySlaves) == 0 {
		return nil
	}
	
	// 轮询选择
	selected := healthySlaves[m.slaveIndex%len(healthySlaves)]
	m.slaveIndex = (m.slaveIndex + 1) % len(healthySlaves)
	
	return selected
}

// selectSlaveByWeight 按权重选择从库
func (m *ReplicationManager) selectSlaveByWeight() *DatabaseNode {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var totalWeight int
	var candidates []*DatabaseNode
	
	for _, slave := range m.slaves {
		slave.mu.RLock()
		healthy := slave.healthy
		slave.mu.RUnlock()
		
		if healthy {
			totalWeight += slave.Config.Weight
			candidates = append(candidates, slave)
		}
	}
	
	if len(candidates) == 0 {
		return nil
	}
	
	// 简单的权重选择算法
	selectedWeight := m.slaveIndex % totalWeight
	m.slaveIndex = (m.slaveIndex + 1) % totalWeight
	
	var currentWeight int
	for _, slave := range candidates {
		currentWeight += slave.Config.Weight
		if selectedWeight < currentWeight {
			return slave
		}
	}
	
	return candidates[0]
}

// selectSlaveRandom 随机选择从库
func (m *ReplicationManager) selectSlaveRandom() *DatabaseNode {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var healthySlaves []*DatabaseNode
	for _, slave := range m.slaves {
		slave.mu.RLock()
		healthy := slave.healthy
		slave.mu.RUnlock()
		
		if healthy {
			healthySlaves = append(healthySlaves, slave)
		}
	}
	
	if len(healthySlaves) == 0 {
		return nil
	}
	
	// 使用当前时间作为随机种子
	index := time.Now().UnixNano() % int64(len(healthySlaves))
	return healthySlaves[index]
}

// startHealthCheck 启动健康检查
func (m *ReplicationManager) startHealthCheck() {
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		
		ticker := time.NewTicker(30 * time.Second) // 默认30秒检查一次
		defer ticker.Stop()
		
		for {
			select {
			case <-m.ctx.Done():
				return
			case <-ticker.C:
				m.checkHealth()
			}
		}
	}()
}

// checkHealth 检查数据库健康状态
func (m *ReplicationManager) checkHealth() {
	// 检查主库
	m.checkNodeHealth(m.master)
	
	// 检查从库
	for _, slave := range m.slaves {
		m.checkNodeHealth(slave)
	}
}

// checkNodeHealth 检查单个节点健康状态
func (m *ReplicationManager) checkNodeHealth(node *DatabaseNode) {
	if node == nil {
		return
	}
	
	node.mu.Lock()
	defer node.mu.Unlock()
	
	// 避免频繁检查
	if time.Since(node.lastHealthCheck) < 10*time.Second {
		return
	}
	
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	defer cancel()
	
	err := node.DB.PingContext(ctx)
	if err != nil {
		node.failures++
		node.healthy = false
		
		// 尝试重连
		if node.failures > node.Config.MaxRetries && node.Config.MaxRetries > 0 {
			m.attemptReconnect(node)
		}
	} else {
		node.failures = 0
		node.healthy = true
	}
	
	node.lastHealthCheck = time.Now()
}

// attemptReconnect 尝试重新连接
func (m *ReplicationManager) attemptReconnect(node *DatabaseNode) {
	go func() {
		for i := 0; i < node.Config.MaxRetries; i++ {
			time.Sleep(node.Config.RetryDelay)
			
			// 关闭旧连接
			node.DB.Close()
			
			// 创建新连接
			db, err := sql.Open("mysql", node.Config.DSN)
			if err != nil {
				continue
			}
			
			ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
			err = db.PingContext(ctx)
			cancel()
			
			if err != nil {
				db.Close()
				continue
			}
			
			node.mu.Lock()
			node.DB = db
			node.healthy = true
			node.failures = 0
			node.mu.Unlock()
			
			return
		}
	}()
}

// Close 关闭所有数据库连接
func (m *ReplicationManager) Close() error {
	m.cancel()
	m.wg.Wait()
	
	var errs []error
	
	// 关闭主库
	if m.master != nil && m.master.DB != nil {
		if err := m.master.DB.Close(); err != nil {
			errs = append(errs, fmt.Errorf("关闭主库失败: %w", err))
		}
	}
	
	// 关闭从库
	for _, slave := range m.slaves {
		if slave != nil && slave.DB != nil {
			if err := slave.DB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("关闭从库失败: %w", err))
			}
		}
	}
	
	if len(errs) > 0 {
		return fmt.Errorf("关闭数据库连接时发生错误: %v", errs)
	}
	
	return nil
}

// Stats 获取统计信息
func (m *ReplicationManager) Stats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	stats := make(map[string]interface{})
	
	// 主库状态
	if m.master != nil {
		m.master.mu.RLock()
		stats["master"] = map[string]interface{}{
			"healthy": m.master.healthy,
			"failures": m.master.failures,
			"last_health_check": m.master.lastHealthCheck,
		}
		m.master.mu.RUnlock()
	}
	
	// 从库状态
	slaveStats := make([]map[string]interface{}, 0, len(m.slaves))
	for i, slave := range m.slaves {
		slave.mu.RLock()
		slaveStats = append(slaveStats, map[string]interface{}{
			"index": i,
			"healthy": slave.healthy,
			"failures": slave.failures,
			"weight": slave.Config.Weight,
			"last_health_check": slave.lastHealthCheck,
		})
		slave.mu.RUnlock()
	}
	stats["slaves"] = slaveStats
	
	return stats
}