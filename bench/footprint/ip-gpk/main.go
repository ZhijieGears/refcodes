package main

import (
	"github.com/ZhijieGears/refcodes/bench/adapt/own"
	"github.com/ZhijieGears/refcodes/bench/footprint/measure"
)

func main() { measure.Run("IP 归属地：按地址查", own.PrepareIP, own.IP) }
