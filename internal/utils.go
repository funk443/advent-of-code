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

type Solver interface {
	ProcessPuzzle([]string) error
	Solve1() (string, error)
	Solve2() (string, error)
}

func Solve(puzzle []string, s Solver) {
	err := s.ProcessPuzzle(puzzle)
	if err != nil {
		stderr("ERROR: failed to process puzzle: %v", err)
		return
	}

	ans, err := s.Solve1()
	if err != nil {
		stderr("ERROR: failed to solve part 1: %v", err)
		return
	}
	fmt.Println(ans)

	ans, err = s.Solve2()
	if err != nil {
		stderr("ERROR: failed to solve part 2: %v", err)
		return
	}
	fmt.Println(ans)
}

func ReadAndSolve(s Solver) {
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

	Solve(puzzle, s)
}

func stderr(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
}
