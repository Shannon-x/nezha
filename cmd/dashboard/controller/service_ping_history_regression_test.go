package controller

import (
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nezhahq/nezha/model"
	"github.com/nezhahq/nezha/pkg/tsdb"
	"github.com/nezhahq/nezha/service/singleton"
	"github.com/stretchr/testify/require"
)

func TestServerServiceHistoryIncludesOnlyPingMonitors(t *testing.T) {
	old := singleton.TSDBShared
	singleton.TSDBShared = nil
	t.Cleanup(func() { singleton.TSDBShared = old })
	setupCoverPATFixture(t)
	db, err := tsdb.Open(&tsdb.Config{
		DataPath: filepath.Join(t.TempDir(), "tsdb"), RetentionDays: 35, DedupInterval: time.Second,
	})
	require.NoError(t, err)
	defer db.Close()
	now := time.Now().UTC().Add(-time.Hour)
	var pingIDs []uint64
	var httpID uint64
	for _, m := range []struct {
		typ          uint8
		name, target string
	}{
		{model.TaskTypeHTTPGet, "http-get", "https://example.com"},
		{model.TaskTypeICMPPing, "icmp-ping", "example.com"},
		{model.TaskTypeTCPPing, "tcp-ping", "example.com:443"},
	} {
		svc := &model.Service{Common: model.Common{UserID: 100}, Name: m.name, Type: m.typ, Target: m.target, Cover: model.ServiceCoverAll, Duration: 3600}
		require.NoError(t, singleton.DB.Create(svc).Error)
		require.NoError(t, singleton.ServiceSentinelShared.Update(svc))
		require.NoError(t, db.WriteServiceMetrics(&tsdb.ServiceMetrics{ServiceID: svc.ID, ServerID: 1, Timestamp: now, Delay: 10, Successful: true}))
		require.NoError(t, singleton.DB.Create(&model.ServiceHistory{ServiceID: svc.ID, ServerID: 1, CreatedAt: now, AvgDelay: 10, Up: 1}).Error)
		if m.typ == model.TaskTypeHTTPGet {
			httpID = svc.ID
		} else {
			pingIDs = append(pingIDs, svc.ID)
		}
	}
	singleton.ServiceSentinelShared.UpdateServiceList()
	db.Flush()
	member := &model.User{Common: model.Common{ID: 100}, Role: model.RoleMember}
	ctx := func(id string) *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/?period=1d", nil)
		c.Params = gin.Params{{Key: "id", Value: id}}
		c.Set(model.CtxKeyAuthorizedUser, member)
		return c
	}
	for _, name := range []string{"SQLite", "TSDB"} {
		t.Run(name, func(t *testing.T) {
			if name == "TSDB" {
				singleton.TSDBShared = db
			}
			history, err := listServerServices(ctx("1"))
			require.NoError(t, err)
			var ids []uint64
			for _, h := range history {
				ids = append(ids, h.ServiceID)
			}
			require.ElementsMatch(t, pingIDs, ids)
		})
	}
	httpHistory, err := getServiceHistory(ctx(strconv.FormatUint(httpID, 10)))
	require.NoError(t, err)
	require.Len(t, httpHistory.Servers, 1)
	require.NotEmpty(t, httpHistory.Servers[0].Stats.DataPoints)
}
