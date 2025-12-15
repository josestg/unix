package main

import (
	"fmt"
	"os"

	"github.com/josestg/unix/internal/date"
)

func main() {
	// date unix|datetime|rfc
	// s[0] -> index pertama
	// s[1] -> index kedua
	// s[3] -> index keempat.

	// https://math.libretexts.org/Courses/Fresno_City_College/Math_3A%3A_College_Algebra_-_Fresno_City_College/02%3A_Functions/2.02%3A_Domain_and_Range
	// s[batas_bawah: batas_atas] -> s[0:3) -> s[:3)
	// batas atas diabaikan       -> s[1:len(s)) -> s[1:] -> s[1:]
	// xs := strings.Split("a1               a2   a3", " ")
	// fmt.Printf("%q", xs)
	stdio := &date.Stdio{
		Input:  os.Stdin,
		Output: os.Stdout,
		Error:  os.Stderr,
	}
	err := date.Start(stdio, os.Args[1:])
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "main error (%q) exit program with 1\n", err.Error())
		os.Exit(1) // general error. 127 command not found.
	}
}
