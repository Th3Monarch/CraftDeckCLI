// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package exitcode

import (
	"context"
	"errors"
	"fmt"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"
)

// Semantic exit codes for CraftDeckCLI.
const (
	OK                   = 0
	Error                = 1
	Usage                = 2
	NotFound             = 3
	Conflict             = 4
	ConfirmationRequired = 5
	Unsupported          = 6
	ConfigCorrupt        = 7
	Canceled             = 130
)

// Candidate identifies a server candidate when a user-supplied name is ambiguous.
type Candidate struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ProfileID string `json:"profileId,omitempty"`
}

// CLIError represents a structured error with a deterministic exit code.
type CLIError struct {
	Code       int         `json:"code"`
	Slug       string      `json:"slug"`
	Message    string      `json:"message"`
	Hint       string      `json:"hint,omitempty"`
	Candidates []Candidate `json:"candidates,omitempty"`
	Err        error       `json:"-"`
}

func (e *CLIError) Error() string {
	return e.Message
}

func (e *CLIError) Unwrap() error {
	return e.Err
}

// NewUsage constructs a usage/argument/validation error (exit code 2).
func NewUsage(message, hint string, err error) *CLIError {
	return &CLIError{
		Code:    Usage,
		Slug:    "invalid_usage",
		Message: message,
		Hint:    hint,
		Err:     err,
	}
}

// NewAmbiguous constructs a usage error (exit code 2) listing matching server candidates.
func NewAmbiguous(ref string, candidates []Candidate) *CLIError {
	return &CLIError{
		Code:       Usage,
		Slug:       "ambiguous_server",
		Message:    fmt.Sprintf("multiple servers match %q; specify an exact server ID", ref),
		Hint:       "Run `craftdeck server list --all` to inspect server IDs.",
		Candidates: candidates,
	}
}

// FromError maps arbitrary or Core sentinel errors into a deterministic CLIError.
func FromError(err error) *CLIError {
	if err == nil {
		return nil
	}
	var ce *CLIError
	if errors.As(err, &ce) {
		return ce
	}

	switch {
	case errors.Is(err, craftdeck.ErrInvalidPath):
		return &CLIError{
			Code:    Usage,
			Slug:    "invalid_path",
			Message: err.Error(),
			Hint:    "Verify --data-dir / CRAFTDECK_HOME and --servers-dir point to valid directories.",
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrNotFound):
		return &CLIError{
			Code:    NotFound,
			Slug:    "not_found",
			Message: err.Error(),
			Hint:    "Run `craftdeck server list --all` to check available resources.",
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrAlreadyRunning):
		return &CLIError{
			Code:    Conflict,
			Slug:    "already_running",
			Message: err.Error(),
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrNotRunning):
		return &CLIError{
			Code:    Conflict,
			Slug:    "not_running",
			Message: err.Error(),
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrBusy):
		return &CLIError{
			Code:    Conflict,
			Slug:    "busy",
			Message: err.Error(),
			Hint:    "Retry after the concurrent CraftDeck operation completes.",
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrConfirmationRequired):
		return &CLIError{
			Code:    ConfirmationRequired,
			Slug:    "confirmation_required",
			Message: err.Error(),
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrUnsupportedSchema):
		return &CLIError{
			Code:    Unsupported,
			Slug:    "unsupported_schema",
			Message: err.Error(),
			Hint:    "Upgrade CraftDeckCLI to a version supporting this data schema.",
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrUnsupportedPlatform):
		return &CLIError{
			Code:    Unsupported,
			Slug:    "unsupported_platform",
			Message: err.Error(),
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrOperationCanceled), errors.Is(err, context.Canceled):
		return &CLIError{
			Code:    Canceled,
			Slug:    "canceled",
			Message: "operation canceled",
			Err:     err,
		}
	case errors.Is(err, context.DeadlineExceeded):
		return &CLIError{
			Code:    Error,
			Slug:    "timeout",
			Message: err.Error(),
			Hint:    "Increase the limit with --timeout if needed.",
			Err:     err,
		}
	case errors.Is(err, craftdeck.ErrClosed):
		return &CLIError{
			Code:    Error,
			Slug:    "core_closed",
			Message: err.Error(),
			Err:     err,
		}
	default:
		return &CLIError{
			Code:    Error,
			Slug:    "internal_error",
			Message: err.Error(),
			Err:     err,
		}
	}
}

// Code returns the exit code for err (0 for nil).
func Code(err error) int {
	if err == nil {
		return OK
	}
	return FromError(err).Code
}
