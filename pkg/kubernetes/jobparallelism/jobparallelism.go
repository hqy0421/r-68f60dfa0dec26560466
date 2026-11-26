// Package jobparallelism is an import-path alias for
// pkg/kubernetes/job. It re-exports the Job parallel-slot calculation so
// callers/tests that name the package after the budget resolve to the same
// implementation.
package jobparallelism

import (
	"context"

	"go.uber.org/zap"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"sigs.k8s.io/controller-runtime/pkg/client"

	jobutil "github.com/powerhome/pac-quota-controller/pkg/kubernetes/job"
)

// DefaultParallelism mirrors job.DefaultParallelism.
const DefaultParallelism = jobutil.DefaultParallelism

// Canonical resource key aliases.
var (
	ResourceParallelism        = jobutil.ResourceParallelism
	ResourceJobParallelism     = jobutil.ResourceJobParallelism
	JobParallelismResourceName = jobutil.JobParallelismResourceName
)

// Calculator aliases the Job calculator type.
type Calculator = jobutil.JobParallelismCalculator

// JobParallelismCalculator aliases the Job calculator type.
type JobParallelismCalculator = jobutil.JobParallelismCalculator

// NewCalculator delegates to job.NewCalculator.
func NewCalculator(c client.Client, logger *zap.Logger) *Calculator {
	return jobutil.NewCalculator(c, logger)
}

// NewJobParallelismCalculator delegates to job.NewJobParallelismCalculator.
func NewJobParallelismCalculator(c client.Client, logger *zap.Logger) *JobParallelismCalculator {
	return jobutil.NewJobParallelismCalculator(c, logger)
}

// CalculateUsage lists Jobs in namespace and aggregates their slots.
func CalculateUsage(ctx context.Context, c client.Client, logger *zap.Logger, namespace string, name corev1.ResourceName) (resource.Quantity, error) {
	return jobutil.NewJobParallelismCalculator(c, logger).CalculateUsage(ctx, namespace, name)
}

// IsSuspended / IsFinished / IsRunnable delegate to job helpers.
func IsSuspended(j *batchv1.Job) bool   { return jobutil.IsSuspended(j) }
func IsFinished(j *batchv1.Job) bool    { return jobutil.IsFinished(j) }
func IsJobFinished(j *batchv1.Job) bool { return jobutil.IsJobFinished(j) }
func IsRunnable(j *batchv1.Job) bool    { return jobutil.IsRunnable(j) }

// DeclaredParallelism / GetParallelism delegate.
func DeclaredParallelism(j *batchv1.Job) int64 { return jobutil.DeclaredParallelism(j) }
func GetParallelism(j *batchv1.Job) int64      { return jobutil.GetParallelism(j) }

// Slot occupancy aliases.
func ParallelSlots(j *batchv1.Job) int64           { return jobutil.ParallelSlots(j) }
func ReservedSlots(j *batchv1.Job) int64           { return jobutil.ReservedSlots(j) }
func Slots(j *batchv1.Job) int64                   { return jobutil.Slots(j) }
func OccupiedSlots(j *batchv1.Job) int64           { return jobutil.OccupiedSlots(j) }
func JobSlots(j *batchv1.Job) int64                { return jobutil.JobSlots(j) }
func CalculateJobParallelism(j *batchv1.Job) int64 { return jobutil.CalculateJobParallelism(j) }
func UsedParallelism(j *batchv1.Job) int64         { return jobutil.UsedParallelism(j) }
func JobUsedSlots(j *batchv1.Job) int64            { return jobutil.JobUsedSlots(j) }
func ParallelismSlots(j *batchv1.Job) int64        { return jobutil.ParallelismSlots(j) }

// Quantity aliases.
func ParallelSlotsQuantity(j *batchv1.Job) resource.Quantity {
	return jobutil.ParallelSlotsQuantity(j)
}
func GetJobParallelism(j *batchv1.Job) resource.Quantity { return jobutil.GetJobParallelism(j) }
func JobParallelismUsage(j *batchv1.Job) resource.Quantity {
	return jobutil.JobParallelismUsage(j)
}

// Delta and aggregation aliases.
func ParallelismDelta(newJob, oldJob *batchv1.Job) int64 {
	return jobutil.ParallelismDelta(newJob, oldJob)
}
func SumParallelSlots(jobs []batchv1.Job) int64 { return jobutil.SumParallelSlots(jobs) }
func SumParallelSlotsPtrs(jobs []*batchv1.Job) int64 {
	return jobutil.SumParallelSlotsPtrs(jobs)
}
func CalculateParallelismUsage(jobs []batchv1.Job) resource.Quantity {
	return jobutil.CalculateParallelismUsage(jobs)
}
func CalculateUsageFromJobs(jobs []batchv1.Job, names ...corev1.ResourceName) resource.Quantity {
	return jobutil.CalculateUsageFromJobs(jobs, names...)
}
