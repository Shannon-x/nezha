package singleton

import (
	"context"
	"errors"
	"log"
	"time"

	"gorm.io/gorm"

	"github.com/nezhahq/nezha/model"
	"github.com/nezhahq/nezha/pkg/tsdb"
)

// TSDBShared 全局 TSDB 存储实例（Store 接口）
var TSDBShared tsdb.Store

var openTSDB = tsdb.Open

// InitTSDB 初始化 TSDB
// 策略：
//   - tsdb.type = "sqlite" → 原生 SQLite 服务历史
//   - tsdb.type = "vm" 且 data_path 非空 → VictoriaMetrics 模式
//   - tsdb.type = "sql" 或未配置（默认） → SQL 模式（自动使用已连接的数据库）
//   - 这意味着只要配置了 NZ_DATABASE_TYPE=mysql，TSDB 会自动存储到 MySQL
func InitTSDB() error {
	tsdbType := Conf.TSDB.Type
	if tsdbType == model.TSDBTypeSQLite {
		if !usesSQLite() {
			return errors.New("tsdb.type sqlite requires a SQLite dashboard database")
		}
		// The native service-history writer and chart queries run when there is
		// no separate metrics store.
		TSDBShared = nil
		log.Println("NEZHA>> Using native SQLite service history")
		return migrateServiceHistory()
	}

	// 构建通用配置
	config := &tsdb.Config{
		RetentionDays:      30,
		MinFreeDiskSpaceGB: 1,
		MaxMemoryMB:        256,
	}
	if Conf.TSDB.RetentionDays > 0 {
		config.RetentionDays = Conf.TSDB.RetentionDays
	}
	if Conf.TSDB.WriteBufferSize > 0 {
		config.WriteBufferSize = Conf.TSDB.WriteBufferSize
	}
	if Conf.TSDB.WriteBufferFlushInterval > 0 {
		config.WriteBufferFlushInterval = time.Duration(Conf.TSDB.WriteBufferFlushInterval) * time.Second
	}

	// VictoriaMetrics 模式：仅当明确配置 type=vm 且 data_path 非空时
	if tsdbType == model.TSDBTypeVM && Conf.TSDB.DataPath != "" {
		return initVMStore(config)
	}

	// SQL 模式（默认）：自动使用已连接的数据库
	if DB != nil {
		return initSQLStore(config)
	}

	// 数据库都没连接，禁用 TSDB
	log.Println("NEZHA>> TSDB is disabled (no database connection)")
	return nil
}

// initSQLStore 初始化 SQL 模式的 TSDB
func initSQLStore(config *tsdb.Config) error {
	var err error
	TSDBShared, err = tsdb.OpenSQL(DB, config)
	if err != nil {
		return err
	}
	log.Println("NEZHA>> TSDB initialized in SQL mode (data stored in your database)")
	return nil
}

// initVMStore 初始化 VictoriaMetrics 模式的 TSDB
func initVMStore(config *tsdb.Config) error {
	config.DataPath = Conf.TSDB.DataPath
	if Conf.TSDB.MinFreeDiskSpaceGB > 0 {
		config.MinFreeDiskSpaceGB = Conf.TSDB.MinFreeDiskSpaceGB
	}
	if Conf.TSDB.MaxMemoryMB > 0 {
		config.MaxMemoryMB = Conf.TSDB.MaxMemoryMB
	}

	TSDBShared = nil
	db, err := openTSDB(config)
	if err != nil {
		if errors.Is(err, tsdb.ErrDiskFull) {
			log.Printf("NEZHA>> Warning: TSDB is unavailable because its disk is full; dashboard and alerts will continue without TSDB writes: %v", err)
			if DB != nil {
				if err := migrateServiceHistory(); err != nil {
					log.Printf("NEZHA>> Warning: failed to prepare service history fallback: %v", err)
				}
			}
			return nil
		}
		return err
	}
	TSDBShared = db
	log.Println("NEZHA>> TSDB initialized in VictoriaMetrics mode")
	return nil
}

// migrateServiceHistory replaces the old composite index used by native or
// fallback history queries. On SQLite a single transaction lets the two
// replacement indexes reuse freed pages and restores the old index on error.
func migrateServiceHistory() error {
	// Network databases may commit DDL implicitly. Install the replacements
	// before dropping the old index so a failed migration remains usable.
	if !usesSQLite() {
		if err := DB.AutoMigrate(&model.ServiceHistory{}); err != nil {
			return err
		}
		m := DB.Migrator()
		if m.HasIndex(&model.ServiceHistory{}, model.LegacyServiceHistoryCompositeIndex) {
			return m.DropIndex(&model.ServiceHistory{}, model.LegacyServiceHistoryCompositeIndex)
		}
		return nil
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		m := tx.Migrator()
		if m.HasTable(&model.ServiceHistory{}) && m.HasIndex(&model.ServiceHistory{}, model.LegacyServiceHistoryCompositeIndex) {
			if err := m.DropIndex(&model.ServiceHistory{}, model.LegacyServiceHistoryCompositeIndex); err != nil {
				return err
			}
		}
		return tx.AutoMigrate(model.ServiceHistory{})
	})
}

func TSDBEnabled() bool {
	if TSDBShared == nil {
		return false
	}
	// 检查 VM 模式的 TSDB 是否已关闭
	if vmDB, ok := TSDBShared.(*tsdb.TSDB); ok {
		return !vmDB.IsClosed()
	}
	return true
}

// CloseTSDB 关闭 TSDB
func CloseTSDB() {
	if TSDBShared != nil {
		TSDBShared.Close()
	}
}

// PerformMaintenance 执行系统维护：按数据库方言收缩存储 + 触发 TSDB retention
//
// 关于不同数据库的压缩策略：
//   - SQLite: 按空闲页与回收耗时选择增量或整库回收
//   - MySQL InnoDB: DELETE 不会归还 .ibd 文件空间，需要 OPTIMIZE TABLE（等价于
//     ALTER TABLE ... FORCE）来重建表回收磁盘。Online DDL 5.6+ 允许并发 DML，
//     但首次跑大表会持有 MDL 较长时间，请放在维护窗口。
//   - PostgreSQL: VACUUM (ANALYZE) 不重写 relation，仅回收死元组到 freespace map；
//     如需把磁盘归还 OS，需要人工跑 VACUUM FULL（持表锁），不在自动化范围。
//   - SQLServer: DBCC SHRINKFILE 风险较高，留给 DBA 手工评估。
func maintenanceTables() []string {
	if _, ok := TSDBShared.(*tsdb.SQLStore); ok {
		return []string{"tsdb_service_metrics", "tsdb_server_metrics", "transfers"}
	}
	return []string{"transfers"}
}

// StartMaintenance starts user-requested maintenance after acquiring the same
// lock as scheduled maintenance, cleanup, compaction and restore.
func StartMaintenance() error {
	if !dbMaintenanceMu.TryLock() {
		return ErrDatabaseBusy
	}
	go performMaintenanceLocked()
	return nil
}

func PerformMaintenance() error {
	if !dbMaintenanceMu.TryLock() {
		return ErrDatabaseBusy
	}
	performMaintenanceLocked()
	return nil
}

func performMaintenanceLocked() {
	defer dbMaintenanceMu.Unlock()
	log.Println("NEZHA>> Starting system maintenance...")

	// Expire metrics first so this maintenance can reclaim the freed pages.
	if TSDBEnabled() {
		TSDBShared.Maintenance()
	}
	if DB != nil {
		switch DB.Dialector.Name() {
		case model.DBTypeSQLite:
			maintainSQLite(context.Background())
		case model.DBTypeMySQL:
			for _, t := range maintenanceTables() {
				runMaintenanceSQL("MySQL OPTIMIZE "+t, "OPTIMIZE TABLE `"+t+"`")
			}
		case model.DBTypePostgres:
			for _, t := range maintenanceTables() {
				runMaintenanceSQL("PG VACUUM "+t, "VACUUM (ANALYZE) "+t)
			}
		}
	}

	log.Println("NEZHA>> System maintenance completed")
}

func runMaintenanceSQL(label, sql string) {
	log.Printf("NEZHA>> %s: starting...", label)
	if err := DB.Exec(sql).Error; err != nil {
		log.Printf("NEZHA>> %s: failed: %v", label, err)
		return
	}
	log.Printf("NEZHA>> %s: completed", label)
}
