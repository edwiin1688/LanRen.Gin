package my_benchmark

import (
	"fmt"
	"testing"
)

// Add 計算 A+B 的結果 ➕
func Add(a, b int) int {
	return a + b
}

// BenchmarkAdd 是針對 Add 函式的效能測試 ⚡
// 執行指令: go test -bench .
func BenchmarkAdd(b *testing.B) {
	fmt.Println("6. 正在執行效能測試 (Benchmark)...")

	// b.N 是由 Go 測試框架自動調整的循環次數，直到獲得穩定的統計結果
	for i := 0; i < b.N; i++ {
		Add(1, 2)
	}
}

