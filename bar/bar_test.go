package bar

import (
	"fmt"
	"strconv"
	"testing"
	"time"
)

func BenchmarkNewBar(_ *testing.B) {
	bar := NewBar("服务检查")
	for n := range 30 {
		// go func(n int) {
		bar.AddStartBar(strconv.Itoa(n), fmt.Sprintf("检查： %s...", strconv.Itoa(n)))
		bar.SetBarState(strconv.Itoa(n), fmt.Sprintf("%25s：OK", strconv.Itoa(n)), StateSuccess)
		// }(n)
	}
}

func TestNewBar(_ *testing.T) {
	bar := NewBar("服务检查")
	for n := range 30 {
		// go func(n int) {
		bar.AddStartBar(strconv.Itoa(n), fmt.Sprintf("检查： %s...", strconv.Itoa(n)))
		time.Sleep(time.Millisecond * 100)
		bar.SetBarState(strconv.Itoa(n), fmt.Sprintf("%25s：OK", strconv.Itoa(n)), StateSuccess)
		// }(n)
	}
	bar.Stop()
}
