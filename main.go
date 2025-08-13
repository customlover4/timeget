package main

import (
	"fmt"
	"os"

	timegetter "github.com/customlover4/timeget/timeGetter"
)

func main() {
	time, err := timegetter.GetTime()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	fmt.Println(time)
}
