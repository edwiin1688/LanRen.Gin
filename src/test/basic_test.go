package my_test

import (
	"fmt"
	"testing"
)

// TestSomething 基本測試範例 ✅
func TestSomething(t *testing.T) {
	fmt.Println("1. 執行基本測試...")
}

// TestFail 示範測試失敗 (Fail) ❌
// t.Fail() 會標記測試失敗，但會繼續執行後續程式碼
func TestFail(t *testing.T) {
	fmt.Println("2. 測試失敗示範 (Fail)")
	t.Fail()
}

// TestError 示範錯誤記錄 (Error) ⚠️
// t.Error() 等同於 Log() 加上 Fail()，標記失敗並輸出日誌
func TestError(t *testing.T) {
	fmt.Println("3. 測試錯誤示範 (Error)")
	t.Error("發生了一些預期外的錯誤")
}

// Add 計算 A+B 的結果 ➕
func Add(a, b int) int {
	return a + b
}

// TestAdd 測試加法邏輯 🔍
func TestAdd(t *testing.T) {
	fmt.Println("4. 正在測試 Add 函式...")
	if Add(1, 2) == 3 {
		t.Log("測試通過：my_test.Add PASS ✅")
	} else {
		t.Error("測試失敗：my_test.Add FAIL ❌")
	}
}

// TestSkip1 示範跳過測試 (Skip) ⏩
// 調用 t.Skip() 後，後續的程式碼將不會被執行
func TestSkip1(t *testing.T) {
	fmt.Println("5. 測試跳過示範 (Skip 開始)")
	t.Skip("跳過此測試...")
	fmt.Println("這行將不會被執行") // 因為上方已 Skip
}

// BenchmarkAdd 效能測試範例 ⚡
// 注意：根據 README 建議，效能測試建議與一般測試分開不同檔案以避免潛在衝突
func BenchmarkAdd(b *testing.B) {
	fmt.Println("6. 正在執行單元測試檔案內的效能測試...")
	for i := 0; i < b.N; i++ {
		Add(1, 2)
	}
}

