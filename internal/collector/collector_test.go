package collector

import (
	"os"
	"runtime"
	"testing"

	"github.com/cosanet/cosanet/internal/controller_resolver"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
	"github.com/vishvananda/netns"
	corev1 "k8s.io/api/core/v1"
)

func TestConntrackStatsFollowTheNETNS(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs CAP_SYS_ADMIN")
	}
	runtime.LockOSThread()
	own, err := netns.New()
	require.NoError(t, err)
	defer own.Close()

	c := &CosanetCollector{controller_resolver: resolverFunc(func() {})}
	ch := make(chan prometheus.Metric, 2)
	require.NoError(t, c.collectAndEmitConntrackStats(PodInfo{}, ch))
	require.Zero(t, metricValue(t, <-ch), "a new namespace has no entry")
	require.Positive(t, metricValue(t, <-ch), "the table has a maximum size")
}

func metricValue(t *testing.T, m prometheus.Metric) float64 {
	t.Helper()
	var out dto.Metric
	require.NoError(t, m.Write(&out))
	return out.GetUntyped().GetValue()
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
