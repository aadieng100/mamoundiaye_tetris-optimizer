package main

import (
	"fmt"
	"testing"
)

func TestTetris(t *testing.T) {

	var tests = []struct {
		name   string
		input  string
		output int
	}{
		{
			"good 0",
			"test/good00.txt",
			0,
		}, {
			"good 1",
			"test/good01.txt",
			9,
		},
		{
			"good 2",
			"test/good02.txt",
			4,
		}, {
			"good 3",
			"test/good03.txt",
			5,
		},
		{
			"bad 0",
			"test/bad00.txt",
			0,
		}, {
			"bad 1",
			"test/bad01.txt",
			9,
		},
		{
			"bad 2",
			"test/bad02.txt",
			4,
		}, {
			"bad 3",
			"test/bad03.txt",
			5,
		}, {
			"badformat",
			"test/badformat.txt",
			1,
		},
	}
	for _, v := range tests {

		tetristes, err := GetTetris(v.input)
		if err != "" {
			fmt.Println("\033[31m",err,"\033[0m")
		} else {
			data := Resolve(tetristes)
			empty := CountPoint(data)
			if empty != v.output {
				t.Error("❌ Test Failed: ", v.name, "\nInputted: ", v.input, "\nExpected: ", v.output, "\nReceived: ", empty)
			} else {
				fmt.Println("✅ Test Succeeded ", v.name)

			}
		}
	}
}
