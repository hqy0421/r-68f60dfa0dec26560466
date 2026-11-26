package objectcount

import (
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	jobutil "github.com/powerhome/pac-quota-controller/pkg/kubernetes/job"
)

// This file re-exports the Job parallel-slot helpers from the dedicated
// pkg/kubernetes/job package under the objectcount package. The parallel budget
// is dispatched through ObjectCountCalculator.CalculateUsage, and these
// wrappers let callers/tests that naturally reach for the objectcount package
// compute slot occupancy directly.

// JobParallelSlots returns the slots a single Job currently reserves.
func JobParallelSlots(j *batchv1.Job) int64 { return jobutil.ParallelSlots(j) }

// CalculateJobParallelism returns the reserved slots of one Job as a Quantity.
func CalculateJobParallelism(j *batchv1.Job) resource.Quantity {
	return jobutil.GetJobParallelism(j)
}

// JobParallelismForJobs totals reserved slots across Jobs as a Quantity.
func JobParallelismForJobs(jobs []batchv1.Job) resource.Quantity {
	return jobutil.CalculateParallelismUsage(jobs)
}

// CalculateJobParallelismUsage totals reserved slots across Jobs. The variadic
// resource name is accepted (and ignored) to match CalculateUsageFromJobs.
func CalculateJobParallelismUsage(jobs []batchv1.Job, _ ...corev1.ResourceName) resource.Quantity {
	return jobutil.CalculateUsageFromJobs(jobs)
}

// SumJobParallelSlots totals reserved slots across Jobs as an int64.
func SumJobParallelSlots(jobs []batchv1.Job) int64 { return jobutil.SumParallelSlots(jobs) }

// JobParallelismDelta returns newSlots-oldSlots for two Job revisions.
func JobParallelismDelta(newJob, oldJob *batchv1.Job) int64 {
	return jobutil.ParallelismDelta(newJob, oldJob)
}
