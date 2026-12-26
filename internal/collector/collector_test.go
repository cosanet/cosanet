package collector

import (
	"os"
	"testing"
	"time"

	"github.com/cosanet/cosanet/internal/controller_resolver"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

type unresolved struct {
	controller_resolver.PodControllerResolver
}

func (unresolved) GetControllerForUid(string) (*controller_resolver.PodControllerRef, bool) {
	return nil, false
}

// mdlayher/netlink v1.10.0 to v1.11.2 never return from this query.
func TestConntrackStatsReturn(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs CAP_NET_ADMIN")
	}
	c := &CosanetCollector{controller_resolver: unresolved{}}
	ch := make(chan prometheus.Metric, 2)
	errCh := make(chan error, 1)
	go func() { errCh <- c.collectAndEmitConntrackStats(PodInfo{}, ch) }()
	select {
	case err := <-errCh:
		require.NoError(t, err)
		require.Len(t, ch, 2)
	case <-time.After(5 * time.Second):
		t.Fatal("conntrack stats query did not return")
	}
}
