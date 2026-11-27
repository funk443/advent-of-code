// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package internal

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type Solver func([]string) (string, error)

func Solve(puzzle []string, solvers ...Solver) {
	for i, s := range solvers {
		ans, err := s(puzzle)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: failed to solve part %d: %v\n", i, err)
			continue
		}

		fmt.Println(ans)
	}
}

func ReadAndSolve(solvers ...Solver) {
	bytez, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: failed to read from stdin: %v\n", err)
		return
	}

	puzzle := strings.Split(string(bytez), "\n")
	for i, s := range puzzle {
		puzzle[i] = strings.TrimSpace(s)
	}

	Solve(puzzle, solvers...)
}
