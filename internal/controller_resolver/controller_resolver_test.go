package controller_resolver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	kubecache "k8s.io/client-go/tools/cache"
)

func TestIsOnWatchedNode(t *testing.T) {
	for _, tc := range []struct {
		name, nodename, podNode string
		want                    bool
	}{
		{"same node", "node-a", "node-a", true},
		{"other node", "node-a", "node-b", false},
		{"unscheduled pod", "node-a", "", false},
		{"unknown nodename watches all nodes", "", "node-b", true},
		{"unknown nodename, unscheduled pod", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, isOnWatchedNode(tc.nodename, tc.podNode))
		})
	}
}

func TestPodFromDeleteEvent(t *testing.T) {
	pod := &corev1.Pod{}
	assert.Same(t, pod, podFromDeleteEvent(pod))
	assert.Same(t, pod, podFromDeleteEvent(kubecache.DeletedFinalStateUnknown{Obj: pod}))
	assert.Nil(t, podFromDeleteEvent(kubecache.DeletedFinalStateUnknown{}))
	assert.Nil(t, podFromDeleteEvent("unexpected"))
}
