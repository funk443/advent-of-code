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

type position struct {
	x, y int
}

func (pos *position) move(movement rune) error {
	switch movement {
	case '^':
		pos.y++

	case 'v':
		pos.y--

	case '<':
		pos.x--

	case '>':
		pos.x++

	default:
		return fmt.Errorf("invalid char: %c", movement)
	}

	return nil
}

func main() {
	internal.ReadAndSolve(&solver{})
}

func (s *solver) ProcessPuzzle(raw []string) error {
	s.puzzle = raw[0]
	return nil
}

func (s *solver) Solve1() (string, error) {
	pos := position{}
	visited := map[position]struct{}{pos: {}}

	for _, r := range s.puzzle {
		err := pos.move(r)
		if err != nil {
			return "", err
		}
		visited[pos] = struct{}{}
	}

	return strconv.Itoa(len(visited)), nil
}

func (s *solver) Solve2() (string, error) {
	positions := []position{{}, {}}
	visited := map[position]struct{}{positions[0]: {}}

	for i, r := range s.puzzle {
		index := i % 2
		err := positions[index].move(r)
		if err != nil {
			return "", err
		}

		visited[positions[index]] = struct{}{}
	}

	return strconv.Itoa(len(visited)), nil
}
