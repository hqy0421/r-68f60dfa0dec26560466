// Package jobs re-exports the Job parallel-slot calculation helpers from
// pkg/kubernetes/job under the plural package name. It exists so callers and
// tests that naturally import ".../pkg/kubernetes/jobs" resolve to the same
// implementation.
package jobs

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

// Calculator aliases job.Calculator.
type Calculator = jobutil.Calculator

// JobParallelismCalculator aliases job.JobParallelismCalculator.
type JobParallelismCalculator = jobutil.JobParallelismCalculator

// NewCalculator delegates to job.NewCalculator.
func NewCalculator(c client.Client, logger *zap.Logger) *Calculator {
	return jobutil.NewCalculator(c, logger)
}

// NewJobParallelismCalculator delegates to job.NewJobParallelismCalculator.
func NewJobParallelismCalculator(c client.Client, logger *zap.Logger) *JobParallelismCalculator {
	return jobutil.NewJobParallelismCalculator(c, logger)
}

// IsSuspended delegates to job.IsSuspended.
func IsSuspended(j *batchv1.Job) bool { return jobutil.IsSuspended(j) }

// IsRunnable delegates to job.IsRunnable.
func IsRunnable(j *batchv1.Job) bool { return jobutil.IsRunnable(j) }

// IsFinished delegates to job.IsFinished.
func IsFinished(j *batchv1.Job) bool { return jobutil.IsFinished(j) }

// IsJobFinished delegates to job.IsJobFinished.
func IsJobFinished(j *batchv1.Job) bool { return jobutil.IsJobFinished(j) }

// DeclaredParallelism delegates to job.DeclaredParallelism.
func DeclaredParallelism(j *batchv1.Job) int64 { return jobutil.DeclaredParallelism(j) }

// GetParallelism is an alias for DeclaredParallelism.
func GetParallelism(j *batchv1.Job) int64 { return jobutil.GetParallelism(j) }

// ParallelSlots delegates to job.ParallelSlots.
func ParallelSlots(j *batchv1.Job) int64 { return jobutil.ParallelSlots(j) }

// ReservedSlots delegates to job.ReservedSlots.
func ReservedSlots(j *batchv1.Job) int64 { return jobutil.ReservedSlots(j) }

// Slots is an alias for ParallelSlots.
func Slots(j *batchv1.Job) int64 { return jobutil.Slots(j) }

// OccupiedSlots is an alias for ParallelSlots.
func OccupiedSlots(j *batchv1.Job) int64 { return jobutil.OccupiedSlots(j) }

// JobSlots is an alias for ParallelSlots.
func JobSlots(j *batchv1.Job) int64 { return jobutil.JobSlots(j) }

// CalculateJobParallelism is an alias for ParallelSlots.
func CalculateJobParallelism(j *batchv1.Job) int64 { return jobutil.CalculateJobParallelism(j) }

// UsedParallelism is an alias for ParallelSlots.
func UsedParallelism(j *batchv1.Job) int64 { return jobutil.UsedParallelism(j) }

// JobUsedSlots is an alias for ParallelSlots.
func JobUsedSlots(j *batchv1.Job) int64 { return jobutil.JobUsedSlots(j) }

// ParallelismSlots is an alias for ParallelSlots.
func ParallelismSlots(j *batchv1.Job) int64 { return jobutil.ParallelismSlots(j) }

// ParallelSlotsQuantity delegates to job.ParallelSlotsQuantity.
func ParallelSlotsQuantity(j *batchv1.Job) resource.Quantity {
	return jobutil.ParallelSlotsQuantity(j)
}

// GetJobParallelism delegates to job.GetJobParallelism.
func GetJobParallelism(j *batchv1.Job) resource.Quantity { return jobutil.GetJobParallelism(j) }

// JobParallelismUsage delegates to job.JobParallelismUsage.
func JobParallelismUsage(j *batchv1.Job) resource.Quantity { return jobutil.JobParallelismUsage(j) }

// ParallelismDelta delegates to job.ParallelismDelta.
func ParallelismDelta(newJob, oldJob *batchv1.Job) int64 {
	return jobutil.ParallelismDelta(newJob, oldJob)
}

// SumParallelSlots delegates to job.SumParallelSlots.
func SumParallelSlots(jobs []batchv1.Job) int64 { return jobutil.SumParallelSlots(jobs) }

// SumParallelSlotsPtrs delegates to job.SumParallelSlotsPtrs.
func SumParallelSlotsPtrs(jobs []*batchv1.Job) int64 { return jobutil.SumParallelSlotsPtrs(jobs) }

// CalculateParallelismUsage delegates to job.CalculateParallelismUsage.
func CalculateParallelismUsage(jobs []batchv1.Job) resource.Quantity {
	return jobutil.CalculateParallelismUsage(jobs)
}

// CalculateParallelismUsageFromJobs is an alias.
func CalculateParallelismUsageFromJobs(jobs []batchv1.Job) resource.Quantity {
	return jobutil.CalculateParallelismUsageFromJobs(jobs)
}

// CalculateUsageFromJobs delegates to job.CalculateUsageFromJobs.
func CalculateUsageFromJobs(jobs []batchv1.Job, names ...corev1.ResourceName) resource.Quantity {
	return jobutil.CalculateUsageFromJobs(jobs, names...)
}

// CalculateUsageFromJobPtrs delegates to job.CalculateUsageFromJobPtrs.
func CalculateUsageFromJobPtrs(jobs []*batchv1.Job) resource.Quantity {
	return jobutil.CalculateUsageFromJobPtrs(jobs)
}

// CalculateUsage defines the common calculator entry point through the alias type.
func CalculateUsage(
	ctx context.Context,
	calc *JobParallelismCalculator,
	namespace string,
	resourceName corev1.ResourceName,
) (resource.Quantity, error) {
	return calc.CalculateUsage(ctx, namespace, resourceName)
}
