package singleton

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"

	"github.com/nezhahq/nezha/model"
	"github.com/nezhahq/nezha/pkg/tsdb"
)

func TestSQLiteMaintenanceUsesTheSelectedHistoryStore(t *testing.T) {
	newHistoryCleanupTestDB(t)
	oldConf := Conf
	t.Cleanup(func() { Conf = oldConf })
	Conf = &ConfigClass{Config: &model.Config{}}
	require.NoError(t, InitTSDB())
	store := TSDBShared
	t.Cleanup(func() { _ = store.Close() })
	require.IsType(t, (*tsdb.SQLStore)(nil), store)
	old := time.Now().AddDate(0, 0, -40)
	require.NoError(t, DB.Create(&tsdb.TSDBServiceMetric{ServiceID: 1, ServerID: 1, CreatedAt: old}).Error)
	require.NoError(t, DB.Create(&model.ServiceHistory{ServiceID: 1, ServerID: 1, CreatedAt: old}).Error)

	usage, err := GetDatabaseUsage(context.Background(), 7)
	require.NoError(t, err)
	require.True(t, usage.CompactAvailable)
	require.False(t, usage.HistoryAvailable)
	_, err = StartHistoryCleanup(7, model.HistoryVacuumModeNone)
	require.ErrorIs(t, err, ErrServiceHistoryUnavailable)

	require.NoError(t, store.Close())
	Conf.TSDB.Type = model.TSDBTypeSQLite
	require.NoError(t, InitTSDB())
	require.False(t, TSDBEnabled())
	usage, err = GetDatabaseUsage(context.Background(), 7)
	require.NoError(t, err)
	require.True(t, usage.HistoryAvailable)
	require.EqualValues(t, 1, usage.HistoryRows)
	require.EqualValues(t, 1, usage.Estimate.DeletableRows)
	require.True(t, usage.Estimate.Approximate)
	require.Equal(t, usage.FreePagesSize, usage.Estimate.EstimatedFreeSize)
	_, err = StartHistoryCleanup(7, model.HistoryVacuumModeNone)
	require.NoError(t, err)
	require.EqualValues(t, 1, waitHistoryCleanup(t).DeletedRows)
	var count int64
	require.NoError(t, DB.Model(&tsdb.TSDBServiceMetric{}).Count(&count).Error)
	require.EqualValues(t, 1, count)
}

func TestSQLiteMaintenanceRejectsExternalDatabases(t *testing.T) {
	oldDB, oldConf := DB, Conf
	t.Cleanup(func() { DB, Conf = oldDB, oldConf })
	Conf = &ConfigClass{Config: &model.Config{TSDB: model.TSDBConf{Type: model.TSDBTypeSQLite}}}
	for _, d := range []gorm.Dialector{mysql.Open(""), postgres.Open(""), sqlserver.Open("")} {
		t.Run(d.Name(), func(t *testing.T) {
			// No connection: issuing any SQL here would fail the test.
			DB = &gorm.DB{Config: &gorm.Config{Dialector: d}}
			require.ErrorContains(t, InitTSDB(), "requires a SQLite")
			RunPendingVacuum()
			_, err := GetDatabaseUsage(context.Background(), 7)
			require.ErrorIs(t, err, ErrSQLiteMaintenanceUnavailable)
			_, err = StartDatabaseCompaction(model.HistoryVacuumModeOnline)
			require.ErrorIs(t, err, ErrSQLiteMaintenanceUnavailable)
			_, err = StartHistoryCleanup(7, model.HistoryVacuumModeNone)
			require.ErrorIs(t, err, ErrServiceHistoryUnavailable)
		})
	}
}
