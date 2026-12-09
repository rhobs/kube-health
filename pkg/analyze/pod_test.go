package analyze_test

import (
	"testing"

	"github.com/rhobs/kube-health/pkg/status"
	"github.com/stretchr/testify/assert"

	"github.com/rhobs/kube-health/internal/test"
)

func TestPodAnalyzer(t *testing.T) {
	var os status.ObjectStatus
	e, l, objs := test.TestEvaluator("pods.yaml")

	os = e.Eval(t.Context(), objs[0])
	assert.False(t, os.Status().Progressing)
	assert.Equal(t, os.Status().Result, status.Ok)

	l.RegisterPodLogs("default", "p2", "p2c", "Line 1\nLine 2\nLine 3\n")
	os = e.Eval(t.Context(), objs[1])
	assert.False(t, os.Status().Progressing)
	assert.Equal(t, os.Status().Result, status.Error)

	test.AssertConditions(t, `PodReadyToStartContainers   (Unknown)
Initialized   (Unknown)
Ready ContainersNotReady containers with unready status: [p2c] (Error)
ContainersReady ContainersNotReady containers with unready status: [p2c] (Unknown)
PodScheduled   (Unknown)`, os.Conditions)

	test.AssertConditions(t, `Ready NotReady Logs:
Line 1
Line 2
Line 3
 (Error)`, os.SubStatuses[0].Conditions)
}

// Issue #2: a successfully completed pod must not be reported as Error.
func TestPodAnalyzerSucceeded(t *testing.T) {
	e, _, objs := test.TestEvaluator("pods.yaml")
	os := e.Eval(t.Context(), objs[5])
	assert.Equal(t, "p6", os.Object.Name)
	assert.False(t, os.Status().Progressing)
	assert.Equal(t, status.Ok, os.Status().Result)
	for _, c := range os.Conditions {
		assert.LessOrEqual(t, c.Status().Result, status.Ok, "condition %v", c.Type)
	}
	if assert.Len(t, os.SubStatuses, 1) {
		assert.Equal(t, status.Ok, os.SubStatuses[0].Status().Result)
	}
}
