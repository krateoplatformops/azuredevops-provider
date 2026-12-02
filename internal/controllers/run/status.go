package run

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/krateoplatformops/provider-runtime/pkg/helpers"

	runsv1alpha1 "github.com/krateoplatformops/azuredevops-provider/apis/runs/v1alpha1"
	"github.com/krateoplatformops/azuredevops-provider/internal/clients/azuredevops"
	"github.com/krateoplatformops/azuredevops-provider/internal/clients/azuredevops/runs"
)

// setRunStatus copies the run information returned by Azure DevOps
// into the Run custom resource status.
func setRunStatus(cr *runsv1alpha1.Run, run *runs.RunInfo, pipelineId int) {
	if run.Id != nil {
		cr.Status.Id = helpers.IntPtr(*run.Id)
	}
	cr.Status.PipelineId = helpers.IntPtr(pipelineId)
	cr.Status.State = copyString(run.State)
	cr.Status.Result = copyString(run.Result)
	cr.Status.Url = copyString(run.Url)
	cr.Status.CreatedDate = toMetaTime(run.CreatedDate)
	cr.Status.FinishedDate = toMetaTime(run.FinishedDate)
}

func copyString(s *string) *string {
	if s == nil {
		return nil
	}
	return helpers.StringPtr(*s)
}

func toMetaTime(t *azuredevops.Time) *metav1.Time {
	if t == nil || t.Time.IsZero() {
		return nil
	}
	mt := metav1.NewTime(t.Time)
	return &mt
}
