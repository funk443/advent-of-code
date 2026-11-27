// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package main

import (
	"crypto/md5"
	"fmt"
	"github.com/funk443/advent-of-code/internal"
	"strconv"
	"strings"
)

const maxTries = 10_000_000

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
	prefix := strings.Repeat("0", 5)
	for i := range maxTries {
		sum := fmt.Sprintf("%x", md5.Sum([]byte(fmt.Sprintf("%s%d", s.puzzle, i))))
		if strings.HasPrefix(sum, prefix) {
			return strconv.Itoa(i), nil
		}
	}

	return "", fmt.Errorf("no answer found")
}

func (s *solver) Solve2() (string, error) {
	prefix := strings.Repeat("0", 6)
	for i := range maxTries {
		sum := fmt.Sprintf("%x", md5.Sum([]byte(fmt.Sprintf("%s%d", s.puzzle, i))))
		if strings.HasPrefix(sum, prefix) {
			return strconv.Itoa(i), nil
		}
	}

	return "", fmt.Errorf("no answer found")
}
