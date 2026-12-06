// SPDX-FileCopyrightText: Nocturne contributors
//
// SPDX-License-Identifier: Apache-2.0

//go:build !nocturne

package main

import (
	"os"
	"syscall"
)

var stopSignals = []os.Signal{syscall.SIGINT, syscall.SIGTERM}
