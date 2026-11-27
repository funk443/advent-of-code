// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package main

import (
	"github.com/funk443/advent-of-code/internal"
	"slices"
	"strconv"
	"strings"
)

type solver struct {
	puzzle [][]rune
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(puzzle []string) error {
	for _, str := range puzzle {
		s.puzzle = append(s.puzzle, []rune(str))
	}
	return nil
}

func (s *solver) Solve1() (string, error) {
	return strconv.Itoa(
		s.countNiceStrings(hasThreeVowels, hasConsecutives, dontHaveBadWords),
	), nil
}

func (s *solver) Solve2() (string, error) {
	return strconv.Itoa(s.countNiceStrings(hasPair, hasOreo)), nil
}

func (s *solver) countNiceStrings(preds ...func([]rune) bool) int {
	count := 0
	for _, str := range s.puzzle {
		if isNiceString(str, preds...) {
			count++
		}
	}

	return count
}

func isNiceString(s []rune, preds ...func([]rune) bool) bool {
	for _, pred := range preds {
		if !pred(s) {
			return false
		}
	}

	return true
}

func hasThreeVowels(s []rune) bool {
	count := 0
	vowels := []rune{'a', 'e', 'i', 'o', 'u'}

	for _, r := range s {
		if slices.Contains(vowels, r) {
			count++
		}
	}

	return count >= 3
}

func hasConsecutives(s []rune) bool {
	if len(s) < 2 {
		return false
	}

	for i, r := range s[:len(s)-1] {
		if r == s[i+1] {
			return true
		}
	}

	return false
}

func dontHaveBadWords(s []rune) bool {
	str := string(s)
	return !strings.Contains(str, "ab") &&
		!strings.Contains(str, "cd") &&
		!strings.Contains(str, "pq") &&
		!strings.Contains(str, "xy")
}

func hasPair(s []rune) bool {
	if len(s) < 4 {
		return false
	}

	for i, r := range s[:len(s)-3] {
		for j := i + 2; j < len(s)-1; j++ {
			if s[j] == r && s[j+1] == s[i+1] {
				return true
			}
		}
	}

	return false
}

func hasOreo(s []rune) bool {
	if len(s) < 3 {
		return false
	}

	for i, r := range s[:len(s)-2] {
		if r == s[i+2] {
			return true
		}
	}

	return false
}
