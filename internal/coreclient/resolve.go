// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package coreclient

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
)

// ResolveServer locates a server by exact ID first, then exact Name, then case-insensitive Name.
// If multiple servers share the supplied name, an ambiguous usage error listing every candidate ID
// is returned instead of picking one arbitrarily.
func ResolveServer(ctx context.Context, app *craftdeck.App, ref string) (craftdeck.Server, error) {
	needle := strings.TrimSpace(ref)
	if needle == "" {
		return craftdeck.Server{}, exitcode.NewUsage("server reference cannot be empty", "Pass a server ID or unique name.", nil)
	}

	// 1. Exact ID lookup first.
	srv, err := app.Servers().Get(ctx, needle)
	if err == nil {
		return srv, nil
	}
	if !errors.Is(err, craftdeck.ErrNotFound) {
		return craftdeck.Server{}, err
	}

	// 2. Scan all workspace profiles by name.
	all, err := app.Servers().ListAll(ctx)
	if err != nil {
		return craftdeck.Server{}, err
	}

	var exactMatches []craftdeck.Server
	var foldMatches []craftdeck.Server
	for _, s := range all {
		if s.Name == needle {
			exactMatches = append(exactMatches, s)
		}
		if strings.EqualFold(s.Name, needle) {
			foldMatches = append(foldMatches, s)
		}
	}

	matches := exactMatches
	if len(matches) == 0 {
		matches = foldMatches
	}
	switch len(matches) {
	case 0:
		return craftdeck.Server{}, fmt.Errorf("%w: server %q", craftdeck.ErrNotFound, needle)
	case 1:
		return matches[0], nil
	default:
		candidates := make([]exitcode.Candidate, len(matches))
		for i, m := range matches {
			candidates[i] = exitcode.Candidate{
				ID:        m.ID,
				Name:      m.Name,
				ProfileID: m.ProfileID,
			}
		}
		return craftdeck.Server{}, exitcode.NewAmbiguous(needle, candidates)
	}
}
