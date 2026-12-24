// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package exitcode

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"
)

func TestFromErrorMapping(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		wantCode int
		wantSlug string
	}{
		{"invalid path", fmt.Errorf("%w: bad dir", craftdeck.ErrInvalidPath), Usage, "invalid_path"},
		{"not found", fmt.Errorf("%w: server x", craftdeck.ErrNotFound), NotFound, "not_found"},
		{"already running", craftdeck.ErrAlreadyRunning, Conflict, "already_running"},
		{"not running", craftdeck.ErrNotRunning, Conflict, "not_running"},
		{"busy", craftdeck.ErrBusy, Conflict, "busy"},
		{"confirm required", craftdeck.ErrConfirmationRequired, ConfirmationRequired, "confirmation_required"},
		{"unsupported schema", craftdeck.ErrUnsupportedSchema, Unsupported, "unsupported_schema"},
		{"unsupported platform", craftdeck.ErrUnsupportedPlatform, Unsupported, "unsupported_platform"},
		{"operation canceled", craftdeck.ErrOperationCanceled, Canceled, "canceled"},
		{"context canceled", context.Canceled, Canceled, "canceled"},
		{"deadline exceeded", context.DeadlineExceeded, Error, "timeout"},
		{"closed", craftdeck.ErrClosed, Error, "core_closed"},
		{"unknown", errors.New("boom"), Error, "internal_error"},
		{"usage error", NewUsage("bad flag", "see --help", nil), Usage, "invalid_usage"},
		{"ambiguous", NewAmbiguous("srv", []Candidate{{ID: "a", Name: "srv"}, {ID: "b", Name: "srv"}}), Usage, "ambiguous_server"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FromError(tc.err)
			if got.Code != tc.wantCode {
				t.Fatalf("Code = %d, want %d", got.Code, tc.wantCode)
			}
			if got.Slug != tc.wantSlug {
				t.Fatalf("Slug = %q, want %q", got.Slug, tc.wantSlug)
			}
		})
	}
	if Code(nil) != OK {
		t.Fatalf("Code(nil) = %d, want %d", Code(nil), OK)
	}
}
