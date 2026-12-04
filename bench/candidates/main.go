package main

import (
	"fmt"

	"github.com/ZhijieGears/refcodes/bench/compare"
)

func main() {
	for i := range compare.Candidates {
		fmt.Println(i)
	}
}
