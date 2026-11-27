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
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	bytez, err := io.ReadAll(os.Stdin)
	if err != nil {
		internal.ReportErr("ERROR: failed to read stdin: %v\n", err)
		return
	}

	puzzle := strings.TrimSpace(string(bytez))

	ans, err := solve1(puzzle)
	if err != nil {
		internal.ReportErr("ERROR: failed to solve part 1: %v\n", err)
		return
	}
	fmt.Println(ans)

	ans, err = solve2(puzzle)
	if err != nil {
		internal.ReportErr("ERROR: failed to solve part 2: %v\n", err)
		return
	}
	fmt.Println(ans)
}

func solve1(puzzle string) (string, error) {
	level := 0
	for _, r := range puzzle {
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

func solve2(puzzle string) (string, error) {
	level := 0
	for i, r := range puzzle {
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
