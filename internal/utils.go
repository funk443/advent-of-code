// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package internal

import (
	"fmt"
	"os"
)

func ReportErr(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format, a...)
}
