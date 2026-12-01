// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package main

import (
	"github.com/funk443/advent-of-code/internal"
	"regexp"
	"strconv"
	"strings"
)

type solver struct {
	puzzle []string
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(puzzle []string) error {
	for _, str := range puzzle {
		s.puzzle = append(s.puzzle, strings.TrimSpace(str))
	}
	return nil
}

func (s *solver) Solve1() (string, error) {
	acc := 0
	for _, str := range s.puzzle {
		acc += len([]rune(str)) - countChars(str)
	}
	return strconv.Itoa(acc), nil
}

func (s *solver) Solve2() (string, error) {
	acc := 0
	for _, str := range s.puzzle {
		acc += encodedLen(str) - len([]rune(str))
	}
	return strconv.Itoa(acc), nil
}

func countChars(s string) int {
	re1 := regexp.MustCompile(`\\\\`)
	s = re1.ReplaceAllString(s, "A")

	re2 := regexp.MustCompile(`\\"`)
	s = re2.ReplaceAllString(s, "A")

	re3 := regexp.MustCompile(`\\x\w\w`)
	s = re3.ReplaceAllString(s, "A")

	return len([]rune(s)) - 2
}

func encodedLen(s string) int {
	re1 := regexp.MustCompile(`\\`)
	s = re1.ReplaceAllString(s, "\\\\")

	re2 := regexp.MustCompile(`"`)
	s = re2.ReplaceAllString(s, "\\\"")

	return len([]rune(s)) + 2
}
