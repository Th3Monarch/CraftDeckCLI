// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

//go:build !windows

package config

import "os"

func replaceFile(src, dst string) error {
	return os.Rename(src, dst)
}
