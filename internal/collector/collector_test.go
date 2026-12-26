package collector

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/cosanet/cosanet/internal/controller_resolver"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
	"github.com/vishvananda/netns"
	corev1 "k8s.io/api/core/v1"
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

func TestHostMetricsComeFromInitNETNS(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs CAP_SYS_ADMIN")
	}
	// /proc/net follows the main thread, so only conntrack can be checked here.
	runtime.LockOSThread()
	host, err := netns.GetFromPid(hostInitPID)
	require.NoError(t, err)
	defer host.Close()
	own, err := netns.New()
	require.NoError(t, err)
	defer own.Close()
	require.False(t, own.Equal(host))

	var during netns.NsHandle
	c := &CosanetCollector{controller_resolver: resolverFunc(func() { during, err = netns.Get() })}
	c.options.Conntrack.Enabled = true
	ch := make(chan prometheus.Metric, 2)
	c.collectStatsInNETNSOfPID(own, PodInfo{PID: hostInitPID, netNSName: "HOST"}, ch)
	require.NoError(t, err)
	defer during.Close()
	require.True(t, during.Equal(host), "collected outside the host namespace")
	require.Len(t, ch, 2)

	after, err := netns.Get()
	require.NoError(t, err)
	defer after.Close()
	require.True(t, after.Equal(own), "did not return to the original namespace")
}

// resolverFunc runs a probe when the collector looks up a controller.
type resolverFunc func()

func (f resolverFunc) GetControllerForUid(string) (*controller_resolver.PodControllerRef, bool) {
	f()
	return nil, false
}
func (resolverFunc) ResolvePodControllerRef(*corev1.Pod) (*controller_resolver.PodControllerRef, error) {
	return nil, nil
}
func (resolverFunc) RemovePodControllerRef(*corev1.Pod) {}
