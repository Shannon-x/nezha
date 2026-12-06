package model

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestWAFAndNotificationColumnTypes(t *testing.T) {
	for _, tc := range []struct {
		dialect  gorm.Dialector
		ipType   string
		textType string
	}{
		{postgres.Open("host=localhost"), "bytea", "text"},
		{mysql.New(mysql.Config{SkipInitializeWithVersion: true}), "binary(16)", "longtext"},
	} {
		t.Run(tc.dialect.Name(), func(t *testing.T) {
			db, err := gorm.Open(tc.dialect, &gorm.Config{DisableAutomaticPing: true})
			require.NoError(t, err)
			pool, err := db.DB()
			require.NoError(t, err)
			t.Cleanup(func() { _ = pool.Close() })

			stmt := &gorm.Statement{DB: db}
			require.NoError(t, stmt.Parse(&WAF{}))
			require.Equal(t, tc.ipType, db.Migrator().FullDataTypeOf(stmt.Schema.LookUpField("IP")).SQL)
			require.NoError(t, stmt.Parse(&Notification{}))
			for _, name := range []string{"RequestHeader", "RequestBody"} {
				require.Equal(t, tc.textType, db.Migrator().FullDataTypeOf(stmt.Schema.LookUpField(name)).SQL, name)
			}
		})
	}
}
