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

type Preprocessor func([]string) ([]string, error)
type Solver func([]string) (string, error)

func Solve(puzzle []string, solvers ...Solver) {
	for i, s := range solvers {
		ans, err := s(puzzle)
		if err != nil {
			stderr("ERROR: failed to solve part %d: %v", i, err)
			continue
		}

		fmt.Println(ans)
	}
}

func ReadAndSolve(preproc Preprocessor, solvers ...Solver) {
	bytez, err := io.ReadAll(os.Stdin)
	if err != nil {
		stderr("ERROR: failed to read from stdin: %v", err)
		return
	}

	lines := strings.Split(string(bytez), "\n")
	puzzle := []string{}
	for _, line := range lines {
		s := strings.TrimSpace(line)
		if s != "" {
			puzzle = append(puzzle, s)
		}
	}

	if len(puzzle) <= 0 {
		stderr("ERROR: input is empty")
		return
	}

	if preproc != nil {
		puzz, err := preproc(puzzle)
		if err != nil {
			stderr("ERROR: failed to run input preprocessor: %v", err)
			return
		}

		puzzle = puzz
	}

	Solve(puzzle, solvers...)
}

func stderr(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
}
