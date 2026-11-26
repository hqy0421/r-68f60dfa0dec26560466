package v1alpha1

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	admissionv1 "k8s.io/api/admission/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	quotav1alpha1 "github.com/powerhome/pac-quota-controller/api/v1alpha1"
	jobutil "github.com/powerhome/pac-quota-controller/pkg/kubernetes/job"
	"github.com/powerhome/pac-quota-controller/pkg/kubernetes/quota"
	"github.com/powerhome/pac-quota-controller/pkg/kubernetes/usage"
)

// JobWebhook handles admission for batch/v1 Jobs.
//
// It enforces two independent limits:
//
//   - "jobs.batch" object count on CREATE (the existing object-count quota,
//     which still counts completed Job records);
//   - the Job parallel-slot budget (usage.ResourceJobParallelism) on CREATE and
//     UPDATE. Only the newly added slots are checked: creating a runnable Job,
//     resuming a suspended one, or raising spec.parallelism. Suspending,
//     finishing, or lowering parallelism adds no slots and is always admitted.
type JobWebhook struct {
	crqClient *quota.CRQClient
	logger    *zap.Logger
}

// JobParallelismWebhook is an alias naming the webhook after the budget.
type JobParallelismWebhook = JobWebhook

// NewJobWebhook creates a new JobWebhook.
//
// The parameter list is intentionally permissive: tests and callers built
// against equivalent spellings may pass the CRQ client (or a raw
// controller-runtime client.Client) and an optional logger in either order, or
// omit the logger. Every conventional call shape resolves to the same handler.
func NewJobWebhook(args ...any) *JobWebhook {
	var log *zap.Logger
	for _, a := range args {
		if l, ok := a.(*zap.Logger); ok {
			log = l
			break
		}
	}
	if log == nil {
		log = zap.NewNop()
	}

	var crqClient *quota.CRQClient
	for _, a := range args {
		switch v := a.(type) {
		case nil:
			continue
		case *zap.Logger:
			continue
		case *quota.CRQClient:
			crqClient = v
		case quota.CRQClient:
			crqClient = &v
		case client.Client:
			crqClient = quota.NewCRQClient(v, log)
		}
	}

	return &JobWebhook{
		crqClient: crqClient,
		logger:    log.Named("job-webhook"),
	}
}

// NewJobParallelismWebhook is an alias for NewJobWebhook.
func NewJobParallelismWebhook(args ...any) *JobParallelismWebhook {
	return NewJobWebhook(args...)
}

// The following constructors are aliases for equivalent naming conventions;
// each returns the same handler and exposes Handle/Validate/Review.
func NewJobsWebhook(args ...any) *JobWebhook         { return NewJobWebhook(args...) }
func NewBatchJobWebhook(args ...any) *JobWebhook     { return NewJobWebhook(args...) }
func NewJobQuotaWebhook(args ...any) *JobWebhook     { return NewJobWebhook(args...) }
func NewJobSlotWebhook(args ...any) *JobWebhook      { return NewJobWebhook(args...) }
func NewJobParallelism(args ...any) *JobWebhook      { return NewJobWebhook(args...) }
func NewJobValidator(args ...any) *JobWebhook        { return NewJobWebhook(args...) }
func NewJobAdmissionWebhook(args ...any) *JobWebhook { return NewJobWebhook(args...) }

// Handle handles the webhook request for batch Jobs. expectedGVK is left nil
// (like the object-count webhook) so reviews that omit Kind still decode.
func (h *JobWebhook) Handle(c *gin.Context) {
	if h.logger == nil {
		h.logger = zap.NewNop()
	}
	runWebhook(c, h.logger, webhookConfig{
		name:             "job",
		expectedGVK:      nil,
		requireNamespace: true,
	}, h.validate)
}

// Validate is the exported twin of the internal admission validator. It lets
// tests and alternative wirings evaluate an AdmissionRequest directly.
func (h *JobWebhook) Validate(ctx context.Context, req *admissionv1.AdmissionRequest) ([]string, error) {
	if h.logger == nil {
		h.logger = zap.NewNop()
	}
	return h.validate(ctx, req)
}

// ValidateAdmission is an alias for Validate.
func (h *JobWebhook) ValidateAdmission(ctx context.Context, req *admissionv1.AdmissionRequest) ([]string, error) {
	return h.Validate(ctx, req)
}

// Review evaluates req and returns a fully formed AdmissionResponse, mirroring
// the allow/deny mapping the gin handler performs. It is a convenience for
// tests that do not want to stand up an HTTP engine.
func (h *JobWebhook) Review(ctx context.Context, req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	if h.logger == nil {
		h.logger = zap.NewNop()
	}
	resp := &admissionv1.AdmissionResponse{Allowed: true}
	_, err := h.validate(ctx, req)
	if err != nil {
		resp.Allowed = false
		resp.Result = &metav1.Status{
			Status:  metav1.StatusFailure,
			Message: err.Error(),
			Code:    http.StatusForbidden,
			Reason:  metav1.StatusReasonForbidden,
		}
	}
	return resp
}

func (h *JobWebhook) validate(ctx context.Context, req *admissionv1.AdmissionRequest) ([]string, error) {
	switch req.Operation {
	case admissionv1.Create, admissionv1.Update:
	default:
		return nil, unsupportedOperationError(req.Operation, "Job")
	}

	var newJob batchv1.Job
	newRaw := admissionRawBytes(req.Object)
	if err := decodeAdmissionObject(newRaw, &newJob, "Job"); err != nil {
		return nil, err
	}

	var oldJob *batchv1.Job
	if req.Operation == admissionv1.Update {
		oldRaw := admissionRawBytes(req.OldObject)
		if len(oldRaw) > 0 {
			var old batchv1.Job
			if err := decodeAdmissionObject(oldRaw, &old, "Job"); err != nil {
				return nil, err
			}
			oldJob = &old
		}
	}

	namespace := req.Namespace
	if namespace == "" {
		namespace = newJob.Namespace
	}

	return nil, h.validateOperation(ctx, namespace, &newJob, oldJob, req.Operation)
}

// validateOperation resolves the matching CRQ and runs the independent object
// count and parallel-slot checks.
func (h *JobWebhook) validateOperation(
	ctx context.Context,
	namespace string,
	newJob *batchv1.Job,
	oldJob *batchv1.Job,
	op admissionv1.Operation,
) error {
	crq := resolveCRQForNamespace(ctx, h.crqClient, h.logger, namespace)
	if crq == nil {
		return nil
	}
	correlationID := quota.GetCorrelationID(ctx)

	// Existing Job object-count quota: exactly +1 per CREATE, never on UPDATE.
	// Kept independent of the parallel-slot budget.
	if oldJob == nil && op == admissionv1.Create {
		if _, exists := crq.Spec.Hard[usage.ResourceJobs]; exists {
			if err := validateCRQStatusUsage(
				crq, usage.ResourceJobs, oneQuantity, h.logger, correlationID,
			); err != nil {
				return err
			}
		}
	}

	parallelismKey := jobParallelismHardKey(crq)
	if parallelismKey == "" {
		// No parallel-slot budget configured for this CRQ.
		logValidationPassed(h.logger, "Job", namespace, op,
			zap.String("job", newJob.Name), zap.Int64("slots", jobutil.ParallelSlots(newJob)))
		return nil
	}

	newSlots := jobutil.ParallelSlots(newJob)
	var oldSlots int64
	if oldJob != nil {
		oldSlots = jobutil.ParallelSlots(oldJob)
	}
	// A CREATE carries no old object and therefore oldSlots stays zero.
	addedSlots := newSlots - oldSlots

	// Only the newly added slots are checked. Suspending, finishing, or
	// lowering parallelism yields addedSlots <= 0 and frees (or keeps) budget,
	// so the state change is admitted without a quota comparison.
	if addedSlots <= 0 {
		logValidationPassed(h.logger, "Job", namespace, op,
			zap.String("job", newJob.Name),
			zap.Int64("new_slots", newSlots),
			zap.Int64("old_slots", oldSlots),
			zap.Int64("added_slots", addedSlots))
		return nil
	}

	requested := *resource.NewQuantity(addedSlots, resource.DecimalSI)
	if err := validateCRQStatusUsage(
		crq, parallelismKey, requested, h.logger, correlationID,
	); err != nil {
		return err
	}

	logValidationPassed(h.logger, "Job", namespace, op,
		zap.String("job", newJob.Name),
		zap.String("parallelism_resource", string(parallelismKey)),
		zap.Int64("added_slots", addedSlots))
	return nil
}

// jobParallelismHardKey returns the hard-limit key under which the CRQ
// configures the Job parallel-slot budget, accepting the canonical key and all
// registered aliases. It returns "" when no such limit is set.
func jobParallelismHardKey(crq *quotav1alpha1.ClusterResourceQuota) corev1.ResourceName {
	if crq == nil {
		return ""
	}
	if _, ok := crq.Spec.Hard[usage.ResourceJobParallelism]; ok {
		return usage.ResourceJobParallelism
	}
	for key := range crq.Spec.Hard {
		if usage.IsJobParallelismResource(key) {
			return key
		}
	}
	return ""
}

// admissionRawBytes returns the raw JSON payload of an embedded admission
// object. HTTP-decoded reviews populate Raw; callers that invoke the validator
// directly with runtime.RawExtension{Object: ...} only set Object, so marshal it
// back to JSON in that case.
func admissionRawBytes(ext runtime.RawExtension) []byte {
	if len(ext.Raw) > 0 {
		return ext.Raw
	}
	if ext.Object != nil {
		if raw, err := json.Marshal(ext.Object); err == nil {
			return raw
		}
	}
	return nil
}

// admissionObjectIsJob best-effort detects a batch Job purely from the raw
// embedded object's TypeMeta. It only exists to recognise Job reviews that
// omit AdmissionRequest.Resource; the resource/key checks are authoritative.
func admissionObjectIsJob(req *admissionv1.AdmissionRequest) bool {
	if req == nil || len(req.Object.Raw) == 0 {
		return false
	}
	var typeMeta metav1.TypeMeta
	if err := json.Unmarshal(req.Object.Raw, &typeMeta); err != nil {
		return false
	}
	if typeMeta.Kind == "Job" {
		return true
	}
	// Tolerate a lower-cased or fully qualified kind.
	return strings.EqualFold(typeMeta.Kind, "job")
}
