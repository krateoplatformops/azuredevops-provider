package run

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/krateoplatformops/provider-runtime/pkg/helpers"

	runsv1alpha1 "github.com/krateoplatformops/azuredevops-provider/apis/runs/v1alpha1"
	"github.com/krateoplatformops/azuredevops-provider/internal/clients/azuredevops"
	"github.com/krateoplatformops/azuredevops-provider/internal/clients/azuredevops/runs"
)

func TestSetRunStatus(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	finished := created.Add(10 * time.Minute)

	cr := &runsv1alpha1.Run{}
	setRunStatus(cr, &runs.RunInfo{
		Id:           helpers.IntPtr(42),
		State:        helpers.StringPtr("completed"),
		Result:       helpers.StringPtr("failed"),
		Url:          helpers.StringPtr("https://example/run/42"),
		CreatedDate:  &azuredevops.Time{Time: created},
		FinishedDate: &azuredevops.Time{Time: finished},
	}, 7)

	if helpers.Int(cr.Status.Id) != 42 || helpers.Int(cr.Status.PipelineId) != 7 {
		t.Errorf("unexpected ids: %v %v", cr.Status.Id, cr.Status.PipelineId)
	}
	if helpers.String(cr.Status.State) != "completed" || helpers.String(cr.Status.Result) != "failed" {
		t.Errorf("unexpected state/result: %v %v", cr.Status.State, cr.Status.Result)
	}
	if cr.Status.CreatedDate == nil || !cr.Status.CreatedDate.Equal(&metav1.Time{Time: created}) {
		t.Errorf("unexpected createdDate: %v", cr.Status.CreatedDate)
	}
	if cr.Status.FinishedDate == nil || !cr.Status.FinishedDate.Equal(&metav1.Time{Time: finished}) {
		t.Errorf("unexpected finishedDate: %v", cr.Status.FinishedDate)
	}

	// A run still in progress has no result nor finish date, and nil fields must not panic.
	setRunStatus(cr, &runs.RunInfo{State: helpers.StringPtr("inProgress")}, 7)
	if cr.Status.Result != nil || cr.Status.FinishedDate != nil || cr.Status.Url != nil {
		t.Errorf("expected result, finishedDate and url to be cleared")
	}
}
