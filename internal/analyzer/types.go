package analyzer

import "github.com/Pristen-Colasso/GOCONCUR/internal/model"

type Severity = model.Severity
type Confidence = model.Confidence
type Finding = model.Finding
type StackFrame = model.StackFrame
type StackSignature = model.StackSignature

const (
	SeverityInfo     = model.SeverityInfo
	SeverityWarning  = model.SeverityWarning
	SeverityHigh     = model.SeverityHigh
	SeverityCritical = model.SeverityCritical

	ConfidenceLow    = model.ConfidenceLow
	ConfidenceMedium = model.ConfidenceMedium
	ConfidenceHigh   = model.ConfidenceHigh
)
