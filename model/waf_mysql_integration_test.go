package model

import (
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// This suite deliberately creates and drops a table. Refuse any non-CI
// database or a non-loopback server to keep production credentials out.
func TestWAFExternalMySQL(t *testing.T) {
	dsn := os.Getenv("NZ_TEST_WAF_MYSQL_DSN")
	if dsn == "" {
		t.Skip("NZ_TEST_WAF_MYSQL_DSN not set")
	}
	require.Contains(t, dsn, "@tcp(127.0.0.1:3306)/nezha_ci?")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	defer pool.Close()
	var database string
	require.NoError(t, db.Raw("SELECT DATABASE()").Scan(&database).Error)
	require.Equal(t, "nezha_ci", database)
	require.NoError(t, db.Migrator().DropTable(&WAF{}))
	require.NoError(t, db.AutoMigrate(&WAF{}))
	defer func() { require.NoError(t, db.Migrator().DropTable(&WAF{})) }()
	now := uint64(time.Now().Unix())
	insertWAFFailureAt(t, db, "192.0.2.1", BlockIDUnknownUser, WAFBlockReasonTypeLoginFail, now-30, 1)
	insertWAFFailureAt(t, db, "192.0.2.2", BlockIDManual, WAFBlockReasonTypeManual, now-86400, 99999)
	insertWAFFailureAt(t, db, "2001:db8:1::1", BlockIDUnknownUser, WAFBlockReasonTypeLoginFail, now-300, 2)
	insertWAFFailureAt(t, db, "2001:db8:1::2", BlockIDUnknownUser, WAFBlockReasonTypeBruteForceOauth2, now-200, 3)
	insertWAFFailureAt(t, db, "2001:db8:2::1", BlockIDUnknownUser, WAFBlockReasonTypeLoginFail, now-wafRangeBlockWindowSeconds-30, 1)
	groups, total, err := ListWAFBlockRecordGroups(db, 10, 0)
	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	require.Equal(t, WAFBlockRecordGroup{Range: netip.MustParsePrefix("2001:db8:1::/64"), BlockIdentifier: BlockIDUnknownUser, BlockReason: WAFBlockReasonTypeBruteForceOauth2, BlockTimestamp: now - 200, Count: 5}, groups[1])
	require.NoError(t, PruneExpiredBlocks(db))
	require.Zero(t, countWAFRecords(t, db, "192.0.2.1"))
	require.EqualValues(t, 1, countWAFRecords(t, db, "192.0.2.2"))
	require.EqualValues(t, 1, countWAFRecords(t, db, "2001:db8:1::1"))
	require.EqualValues(t, 1, countWAFRecords(t, db, "2001:db8:1::2"))
	require.Zero(t, countWAFRecords(t, db, "2001:db8:2::1"))
}
