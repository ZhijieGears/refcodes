package main

import (
	"github.com/ZhijieGears/refcodes/bench/adapt/jsonmap"
	"github.com/ZhijieGears/refcodes/bench/footprint/measure"
)

func main() {
	measure.Run("数据包的格式：按代码与日期查", jsonmap.PrepareLookup, jsonmap.Lookup)
}
