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
	ids []string
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(ids []string) error {
	s.ids = ids
	return nil
}

func (s *solver) Solve1() (string, error) {
	counts := map[string]int{}
	for _, id := range s.ids {
		counts[id]++
	}

	acc := 1
	for range 3 {
		maxK := ""
		for k, v := range counts {
			if maxK == "" || counts[maxK] < v {
				maxK = k
			}
		}

		val, err := strconv.Atoi(maxK)
		if err != nil {
			return "", fmt.Errorf("invalid key: %s", maxK)
		}

		acc *= val
		delete(counts, maxK)
	}

	return strconv.Itoa(acc), nil
}

func (s *solver) Solve2() (string, error) {
	counts := map[string]int{}
	for _, id := range s.ids {
		counts[id]++
	}

	acc := 1
	for range 3 {
		minK := ""
		for k, v := range counts {
			if minK == "" || counts[minK] > v {
				minK = k
			}
		}

		val, err := strconv.Atoi(minK)
		if err != nil {
			return "", fmt.Errorf("invalid key: %s", minK)
		}

		acc *= val
		delete(counts, minK)
	}

	return strconv.Itoa(acc), nil
}
