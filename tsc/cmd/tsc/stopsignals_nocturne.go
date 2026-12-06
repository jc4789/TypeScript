// SPDX-FileCopyrightText: Nocturne contributors
//
// SPDX-License-Identifier: Apache-2.0

//go:build nocturne

package main

import "os"

var stopSignals = []os.Signal{os.Interrupt}
