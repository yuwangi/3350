package service

import (
	"fmt"
	"path/filepath"

	"github.com/xuri/excelize/v2"
)

// ProcessExcel 读取源文件，剔除公式并保留数据和合并单元格，写入新文件
func ProcessExcel(srcPath string) (string, error) {
	f, err := excelize.OpenFile(srcPath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	for _, sheetName := range sheets {
		// 1. 获取所有合并单元格
		mergeCells, err := f.GetMergeCells(sheetName)
		if err != nil {
			return "", fmt.Errorf("获取合并单元格失败 [%s]: %v", sheetName, err)
		}

		// 2. 遍历所有单元格，清除公式保留值
		rows, err := f.GetRows(sheetName)
		if err != nil {
			return "", fmt.Errorf("读取行数据失败 [%s]: %v", sheetName, err)
		}

		for rIdx, row := range rows {
			for cIdx := range row {
				cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+1)
				
				// 获取单元格公式
				formula, err := f.GetCellFormula(sheetName, cell)
				if err == nil && formula != "" {
					// 如果有公式，获取计算后的值
					val, err := f.GetCellValue(sheetName, cell)
					if err == nil {
						// 清除公式，设置值为计算后的结果
						f.SetCellFormula(sheetName, cell, "")
						f.SetCellValue(sheetName, cell, val)
					}
				}
			}
		}

		// 3. 重新应用合并单元格 (通常开新文件或在原对象修改，这里是在对象内修改)
		// 注意：excelize 在读取时已经保留了 Merge 信息，但如果我们要“完全按照源处理方法”，
		// 我们需要确保在清除公式后Merge依然有效。
		// 实际上 GetMergeCells 返回的是范围，我们可以确信它们还在。
		for _, m := range mergeCells {
			err := f.MergeCell(sheetName, m.GetStartAxis(), m.GetEndAxis())
			if err != nil {
				// 忽略已合并的错误，确保万无一失
			}
		}
	}

	// 生成目标文件名
	ext := filepath.Ext(srcPath)
	base := srcPath[:len(srcPath)-len(ext)]
	dstPath := base + "_ok" + ext

	if err := f.SaveAs(dstPath); err != nil {
		return "", fmt.Errorf("保存文件失败: %v", err)
	}

	return dstPath, nil
}

// GenerateTestData 生成测试用的 test.xlsx
func GenerateTestData(filePath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Sheet1"
	f.SetSheetName("Sheet1", sheet)

	// 设置一些基础数据
	f.SetCellValue(sheet, "A1", "项目")
	f.SetCellValue(sheet, "B1", "数值1")
	f.SetCellValue(sheet, "C1", "数值2")
	f.SetCellValue(sheet, "D1", "合计(公式)")

	f.SetCellValue(sheet, "A2", "苹果")
	f.SetCellValue(sheet, "B2", 10)
	f.SetCellValue(sheet, "C2", 20)
	f.SetCellFormula(sheet, "D2", "B2+C2")

	f.SetCellValue(sheet, "A3", "项2")
	f.SetCellValue(sheet, "B3", 100)
	f.SetCellValue(sheet, "C3", 200)
	f.SetCellFormula(sheet, "D3", "SUM(B3:C3)")

	// 设置合并单元格
	f.SetCellValue(sheet, "A4", "合并单元格示例")
	f.MergeCell(sheet, "A4", "C4")
	f.SetCellValue(sheet, "D4", "数值4")

	if err := f.SaveAs(filePath); err != nil {
		return err
	}
	return nil
}
