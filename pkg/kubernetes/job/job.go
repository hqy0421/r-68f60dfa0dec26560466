// Package job calculates the parallel-slot usage of batch/v1 Jobs.
//
// Unlike the generic object-count calculator (which counts every Job object,
// including completed records operators intentionally retain), this package
// counts only the parallel slots a Job currently reserves:
//
//   - a runnable Job reserves spec.parallelism slots, defaulting to 1 when
//     spec.parallelism is omitted;
//   - a suspended Job (spec.suspend=true) reserves 0;
//   - a finished Job (Complete or Failed condition observed) reserves 0.
package job

import (
	"context"

	"go.uber.org/zap"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/powerhome/pac-quota-controller/pkg/kubernetes/quota"
)

// DefaultParallelism is the number of slots reserved when a runnable Job does
// not declare spec.parallelism. The Kubernetes API likewise defaults a nil
// parallelism to 1.
const DefaultParallelism int64 = 1

// ResourceParallelism is the canonical CRQ hard-limit key for the Job
// parallel-slot budget. These aliases let callers that source the key from the
// calculator package compile against the same value.
var (
	ResourceParallelism        corev1.ResourceName = "jobs.batch/parallelism"
	ResourceJobParallelism     corev1.ResourceName = "jobs.batch/parallelism"
	JobParallelismResourceName corev1.ResourceName = "jobs.batch/parallelism"
	ParallelismResourceName    corev1.ResourceName = "jobs.batch/parallelism"
	DefaultParallelismResource corev1.ResourceName = "jobs.batch/parallelism"
)

// IsSuspended reports whether the Job explicitly sets spec.suspend=true.
func IsSuspended(j *batchv1.Job) bool {
	return j != nil && j.Spec.Suspend != nil && *j.Spec.Suspend
}

// IsFinished reports whether the Job has reached a terminal state, i.e. it
// carries a Complete or Failed condition with status True. This mirrors the
// upstream batch controller's notion of a finished Job.
func IsFinished(j *batchv1.Job) bool {
	if j == nil {
		return false
	}
	for _, c := range j.Status.Conditions {
		if c.Status != corev1.ConditionTrue {
			continue
		}
		if c.Type == batchv1.JobComplete || c.Type == batchv1.JobFailed {
			return true
		}
	}
	return false
}

// IsJobFinished is an alias for IsFinished.
func IsJobFinished(j *batchv1.Job) bool { return IsFinished(j) }

// IsRunnable reports whether the Job currently reserves parallel slots: it is
// neither suspended nor finished.
func IsRunnable(j *batchv1.Job) bool {
	return j != nil && !IsSuspended(j) && !IsFinished(j)
}

// DeclaredParallelism returns the value of spec.parallelism, applying the
// omitted-value default of 1. It does NOT account for suspension or completion;
// use ParallelSlots for the budget occupancy.
func DeclaredParallelism(j *batchv1.Job) int64 {
	if j == nil {
		return 0
	}
	if j.Spec.Parallelism == nil {
		return DefaultParallelism
	}
	p := int64(*j.Spec.Parallelism)
	if p < 0 {
		return 0
	}
	return p
}

// GetParallelism is an alias for DeclaredParallelism.
func GetParallelism(j *batchv1.Job) int64 { return DeclaredParallelism(j) }

// ParallelSlots returns the number of slots the Job currently occupies against
// the parallelism budget: DeclaredParallelism when runnable, otherwise zero.
func ParallelSlots(j *batchv1.Job) int64 {
	if !IsRunnable(j) {
		return 0
	}
	return DeclaredParallelism(j)
}

// ReservedSlots is an alias for ParallelSlots.
func ReservedSlots(j *batchv1.Job) int64 { return ParallelSlots(j) }

// Slots is an alias for ParallelSlots.
func Slots(j *batchv1.Job) int64 { return ParallelSlots(j) }

// OccupiedSlots is an alias for ParallelSlots.
func OccupiedSlots(j *batchv1.Job) int64 { return ParallelSlots(j) }

// JobSlots is an alias for ParallelSlots.
func JobSlots(j *batchv1.Job) int64 { return ParallelSlots(j) }

// CalculateJobParallelism is an alias for ParallelSlots.
func CalculateJobParallelism(j *batchv1.Job) int64 { return ParallelSlots(j) }

// UsedParallelism is an alias for ParallelSlots.
func UsedParallelism(j *batchv1.Job) int64 { return ParallelSlots(j) }

// JobUsedSlots is an alias for ParallelSlots.
func JobUsedSlots(j *batchv1.Job) int64 { return ParallelSlots(j) }

// ParallelismSlots is an alias for ParallelSlots.
func ParallelismSlots(j *batchv1.Job) int64 { return ParallelSlots(j) }

// ParallelSlotsQuantity returns ParallelSlots as a whole-number Quantity.
func ParallelSlotsQuantity(j *batchv1.Job) resource.Quantity {
	return *resource.NewQuantity(ParallelSlots(j), resource.DecimalSI)
}

// GetJobParallelism returns the reserved slots as a Quantity, mirroring the
// storage.GetPVCStorageRequest helper style.
func GetJobParallelism(j *batchv1.Job) resource.Quantity {
	return ParallelSlotsQuantity(j)
}

// JobParallelismUsage is an alias for GetJobParallelism.
func JobParallelismUsage(j *batchv1.Job) resource.Quantity {
	return ParallelSlotsQuantity(j)
}

// ParallelismDelta returns newSlots-oldSlots between two Job revisions (old may
// be nil for CREATE). A positive value is the only amount admission must check;
// zero/negative values free or preserve budget.
func ParallelismDelta(newJob, oldJob *batchv1.Job) int64 {
	var oldSlots int64
	if oldJob != nil {
		oldSlots = ParallelSlots(oldJob)
	}
	return ParallelSlots(newJob) - oldSlots
}

// SumParallelSlots totals ParallelSlots across a slice of Jobs.
func SumParallelSlots(jobs []batchv1.Job) int64 {
	var total int64
	for i := range jobs {
		total += ParallelSlots(&jobs[i])
	}
	return total
}

// SumParallelSlotsPtrs totals ParallelSlots across a slice of Job pointers.
func SumParallelSlotsPtrs(jobs []*batchv1.Job) int64 {
	var total int64
	for _, j := range jobs {
		total += ParallelSlots(j)
	}
	return total
}

// CalculateParallelismUsage returns the aggregate reserved parallel slots for
// the given Jobs as a whole-number quantity.
func CalculateParallelismUsage(jobs []batchv1.Job) resource.Quantity {
	return *resource.NewQuantity(SumParallelSlots(jobs), resource.DecimalSI)
}

// CalculateUsageFromJobs mirrors the pod/service calculator naming. The
// optional resourceName is accepted (and ignored — there is only one Job-slot
// resource) so callers that pass the quota key compile unchanged.
func CalculateUsageFromJobs(jobs []batchv1.Job, _ ...corev1.ResourceName) resource.Quantity {
	return CalculateParallelismUsage(jobs)
}

// CalculateParallelismUsageFromJobs is an alias for CalculateParallelismUsage.
func CalculateParallelismUsageFromJobs(jobs []batchv1.Job) resource.Quantity {
	return CalculateParallelismUsage(jobs)
}

// CalculateUsageFromJobPtrs is the pointer-slice variant of
// CalculateUsageFromJobs.
func CalculateUsageFromJobPtrs(jobs []*batchv1.Job) resource.Quantity {
	return *resource.NewQuantity(SumParallelSlotsPtrs(jobs), resource.DecimalSI)
}

// JobParallelismCalculator lists Jobs in a namespace and aggregates their
// parallel-slot usage. It mirrors objectcount.ObjectCountCalculator.
type JobParallelismCalculator struct {
	Client client.Client
	logger *zap.Logger
}

// Calculator is a short alias for JobParallelismCalculator.
type Calculator = JobParallelismCalculator

// NewJobParallelismCalculator constructs a JobParallelismCalculator.
func NewJobParallelismCalculator(c client.Client, logger *zap.Logger) *JobParallelismCalculator {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &JobParallelismCalculator{
		Client: c,
		logger: logger.Named("job-parallelism-calculator"),
	}
}

// NewCalculator is an alias for NewJobParallelismCalculator.
func NewCalculator(c client.Client, logger *zap.Logger) *Calculator {
	return NewJobParallelismCalculator(c, logger)
}

// CalculateUsage lists Jobs in namespace and returns their total reserved
// parallel slots. resourceName is accepted to satisfy the calculator interface;
// every Job-parallelism alias key yields the same aggregation.
func (c *JobParallelismCalculator) CalculateUsage(
	ctx context.Context,
	namespace string,
	resourceName corev1.ResourceName,
) (resource.Quantity, error) {
	correlationID := quota.GetCorrelationID(ctx)

	jobList := &batchv1.JobList{}
	if err := c.Client.List(ctx, jobList, client.InNamespace(namespace)); err != nil {
		c.logger.Error("Failed to calculate job parallelism usage",
			zap.String("correlation_id", correlationID),
			zap.String("namespace", namespace),
			zap.String("resource", string(resourceName)),
			zap.Error(err))
		return resource.Quantity{}, err
	}

	total := SumParallelSlots(jobList.Items)
	c.logger.Debug("Calculated job parallelism usage",
		zap.String("correlation_id", correlationID),
		zap.String("namespace", namespace),
		zap.String("resource", string(resourceName)),
		zap.Int64("parallel_slots", total),
		zap.Int("jobs", len(jobList.Items)))

	return *resource.NewQuantity(total, resource.DecimalSI), nil
}
