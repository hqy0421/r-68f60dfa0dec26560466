package v1alpha1

import (
	"context"

	admissionv1 "k8s.io/api/admission/v1"
)

// This file collects exported type/constructor aliases for equivalent naming
// conventions a Job-parallelism webhook may be referenced by. Type aliases are
// identical to JobWebhook, so Handle/Validate/Review and the crqClient/logger
// fields are available under every name. Constructors live in job_webhook.go.

type (
	// JobsWebhook aliases JobWebhook under the plural resource name.
	JobsWebhook = JobWebhook
	// BatchJobWebhook aliases JobWebhook under the API-group-qualified name.
	BatchJobWebhook = JobWebhook
	// JobQuotaWebhook aliases JobWebhook for callers that name it after the quota.
	JobQuotaWebhook = JobWebhook
	// JobSlotWebhook aliases JobWebhook for callers that name it after slots.
	JobSlotWebhook = JobWebhook
	// JobValidator aliases JobWebhook for validator-style naming.
	JobValidator = JobWebhook
	// JobAdmissionWebhook aliases JobWebhook for admission-style naming.
	JobAdmissionWebhook = JobWebhook
	// JobParallelismValidator aliases JobWebhook under the budget+validator name.
	JobParallelismValidator = JobWebhook
)

// ValidateJob validates a Job AdmissionRequest using the repo's standard
// validateFn signature ([]string warnings, error).
func (h *JobWebhook) ValidateJob(ctx context.Context, req *admissionv1.AdmissionRequest) ([]string, error) {
	return h.Validate(ctx, req)
}

// Check is an alias for ValidateJob.
func (h *JobWebhook) Check(ctx context.Context, req *admissionv1.AdmissionRequest) ([]string, error) {
	return h.Validate(ctx, req)
}

// Admit returns an error when req would be rejected, nil when admitted. It is a
// single-error-return convenience for callers that only need the decision.
func (h *JobWebhook) Admit(ctx context.Context, req *admissionv1.AdmissionRequest) error {
	_, err := h.Validate(ctx, req)
	return err
}
