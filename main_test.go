package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	testData := []struct {
		size      int
		lenResult int
	}{
		{size: 0, lenResult: 0},
		{size: 1, lenResult: 1},
		{size: -1, lenResult: 0},
		{size: 100_000, lenResult: 100_000},
	}
	for _, test := range testData {
		slice := generateRandomElements(test.size)
		assert.Len(t, slice, test.lenResult)
	}
}

func TestMaximum(t *testing.T) {
	testData := []struct {
		slice []int
		exp   int
	}{
		{slice: []int{}, exp: 0},
		{slice: nil, exp: 0},
		{slice: []int{7, 4, 2, 6, 3, 1, 0}, exp: 7},
		{slice: []int{-48, -9, -337, -16, -5}, exp: 0},
		{slice: []int{17, 4, 357, 85, 19, 0, 39, 1}, exp: 357},
		{slice: []int{14, 25, 739, 48, 1, 54, 37, 11, 83, 26, 135, 18, 256, 4, 398, 0, 99}, exp: 739},
	}

	for _, test := range testData {
		max := maximum(test.slice)
		assert.Equal(t, test.exp, max)

		maxChunks := maxChunks(test.slice)
		assert.Equal(t, test.exp, maxChunks)
	}
}
