package domain

// SagaStatus is the state of a registration. A saga starts, and then ends once, either way.
type SagaStatus string

// Saga states.
const (
	SagaStarted SagaStatus = "started"
	// SagaCompleted means the user became active.
	SagaCompleted SagaStatus = "completed"
	// SagaCompensated means the user was rejected and what had been done is being undone.
	SagaCompensated SagaStatus = "compensated"
)
