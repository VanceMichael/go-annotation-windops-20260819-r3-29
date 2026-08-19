package policy

import (
	"time"
	"windops/internal/fault"
)

func EvaluateWorkerStopsOnCancellation(ctx Context) (Result, error) {
	return evaluateSeededWorkerStopsOnCancellation(ctx)
}

var _ = time.Second
var _ = fault.CodeInvalid
