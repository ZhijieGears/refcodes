package main

import (
	"github.com/ZhijieGears/refcodes/bench/adapt/readin"
	"github.com/ZhijieGears/refcodes/bench/footprint/measure"
)

func main() { measure.Run("IP 归属地：按地址查", readin.PrepareIP, readin.IP) }
