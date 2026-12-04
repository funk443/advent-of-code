// Copyright (C) 2026 by CToID <funk443@icloud.com>
// SPDX-License-Identifier: 0BSD
//
// This program is free software licensed under the BSD Zero Clause
// License. It comes without any warranty, to the extent permitted
// by applicable law. See the COPYING file for more details.

package main

import (
	"github.com/funk443/advent-of-code/internal"
	"strconv"
)

type position struct {
	x, y int
}

type solver struct {
	trees      map[position]struct{}
	groundSize int
}

var _ internal.Solver = (*solver)(nil)

func main() {
	internal.ReadAndSolve(&solver{trees: map[position]struct{}{}})
}

func (s *solver) ProcessPuzzle(raw []string) error {
	for y, row := range raw {
		for x, ground := range row {
			if ground == '#' {
				s.trees[position{x: x, y: y}] = struct{}{}
			}
		}
	}

	s.groundSize = len(raw)

	return nil
}

func (s *solver) Solve1() (string, error) {
	count := 0
	for a, _ := range s.trees {
		for i := 1; i < s.groundSize-a.x; i++ {
			posToCheck := []position{
				{x: a.x + i, y: a.y},
				{x: a.x, y: a.y + i},
				{x: a.x + i, y: a.y + i},
			}

			found := true
			for _, pos := range posToCheck {
				if _, ok := s.trees[pos]; !ok {
					found = false
					break
				}
			}

			if found {
				count++
			}
		}
	}

	return strconv.Itoa(count), nil
}

func (s *solver) Solve2() (string, error) {
	count := 0
	for a, _ := range s.trees {
		for b, _ := range s.trees {
			if a == b {
				continue
			}

			if a.x <= b.x || a.y > b.y {
				continue
			}

			dx := b.x - a.x
			dy := b.y - a.y

			rDx := dy
			rDy := -dx

			posToCheck := []position{
				{x: a.x + rDx, y: a.y + rDy},
				{x: b.x + rDx, y: b.y + rDy},
			}

			found := true
			for _, pos := range posToCheck {
				if _, ok := s.trees[pos]; !ok {
					found = false
					break
				}
			}

			if found {
				count++
			}
		}
	}

	return strconv.Itoa(count), nil
}
