package service

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessExcel(t *testing.T) {
	// 创建测试目录
	tmpDir := "test_tmp"
	os.MkdirAll(tmpDir, 0755)
	defer os.RemoveAll(tmpDir)

	testFile := filepath.Join(tmpDir, "test_source.xlsx")
	err := GenerateTestData(testFile)
	if err != nil {
		t.Fatalf("生成测试数据失败: %v", err)
	}

	dst, err := ProcessExcel(testFile)
	if err != nil {
		t.Fatalf("处理 Excel 失败: %v", err)
	}

	if _, err := os.Stat(dst); os.IsNotExist(err) {
		t.Errorf("目标文件未生成: %s", dst)
	}

	fmt.Printf("处理后的文件: %s\n", dst)
}
