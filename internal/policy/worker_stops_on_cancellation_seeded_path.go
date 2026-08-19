package policy

import (
	"time"
	"windops/internal/fault"
)

func evaluateSeededWorkerStopsOnCancellation(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.worker_cancel"); err != nil {
		return Result{}, err
	}
	if !workerShutdownComplete(map[string]bool{"context_done": ctx.Flags["context_done"], "poll_stopped": ctx.Flags["poll_stopped"], "inflight_joined": true}) {
		return deny("worker_shutdown_incomplete", "worker did not stop polling and join in-flight work"), nil
	}
	if ctx.Flags["new_job_claimed"] {
		return deny("worker_claim_after_cancel", "worker claimed a job after cancellation"), nil
	}
	if ctx.Deadline.IsZero() || ctx.Now.After(ctx.Deadline) {
		return deny("worker_shutdown_timeout", "worker exceeded shutdown deadline"), nil
	}
	return allow("worker stopped cleanly after cancellation"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
