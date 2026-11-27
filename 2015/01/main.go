// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package main

import (
	"fmt"
	"github.com/funk443/advent-of-code/internal"
	"strconv"
)

type solver struct {
	puzzle string
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(raw []string) error {
	s.puzzle = raw[0]
	return nil
}

func (s *solver) Solve1() (string, error) {
	level := 0
	for _, r := range s.puzzle {
		switch r {
		case '(':
			level++

		case ')':
			level--

		default:
			return "", fmt.Errorf("invalid input char: %c", r)
		}
	}

	return strconv.Itoa(level), nil
}

func (s *solver) Solve2() (string, error) {
	level := 0
	for i, r := range s.puzzle {
		if level == -1 {
			return strconv.Itoa(i), nil
		}

		switch r {
		case '(':
			level++

		case ')':
			level--

		default:
			return "", fmt.Errorf("invalid input char: %c", r)
		}
	}

	return "", fmt.Errorf("no answer found")
}
