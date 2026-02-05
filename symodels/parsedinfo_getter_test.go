package symodels

import (
	"testing"
)

func TestGetAllGlobalCodeBlocks(t *testing.T) {
	// 构造测试数据
	// 假设文件有 20 行
	// 方法 1: 5-10
	// 方法 2: 15-18
	// 预期全局块: 1-4, 11-14, 19-19
	parsed := &ParsedInfo{
		MethodInfos: []map[string]interface{}{
			{
				string(MethodStart): 5,
				string(MethodEnd):   10,
				string(MethodFile):  "test.go",
			},
			{
				string(MethodStart): 15,
				string(MethodEnd):   18,
				string(MethodFile):  "test.go",
			},
		},
	}

	blocks := parsed.GetGlobalCodeBlocks()

	// 验证结果
	// 现有逻辑:
	// ranges: [5,10], [15,18]
	// sorted: same
	// prevEnd = 0
	// 1. r=[5,10]: 5-0 > 1 => block [1, 4], prevEnd = 10
	// 2. r=[15,18]: 15-10 > 1 => block [11, 14], prevEnd = 18
	// trailing: prevEnd > 0 => block [19, 19]
	// expected: 3 blocks

	if len(blocks) != 3 {
		t.Errorf("Expected 3 blocks, got %d", len(blocks))
	}

	expected := []BlockInfo{
		{File: "test.go", StartLine: 1, EndLine: 4},
		{File: "test.go", StartLine: 11, EndLine: 14},
		{File: "test.go", StartLine: 19, EndLine: 19},
	}

	for i, b := range blocks {
		if i >= len(expected) {
			break
		}
		if b.StartLine != expected[i].StartLine || b.EndLine != expected[i].EndLine {
			t.Errorf("Block %d mismatch: expected %v, got %v", i, expected[i], b)
		}
	}

	// 测试重叠情况
	// 方法 1: 5-10
	// 方法 2: 8-12 (重叠)
	// ranges: [5,10], [8,12]
	// sorted: same
	// prevEnd = 0
	// 1. r=[5,10]: block [1, 4], prevEnd = 10
	// 2. r=[8,12]: 8-10 <= 1 => no block, prevEnd = 12
	// trailing: block [13, 13]
	parsedOverlap := &ParsedInfo{
		MethodInfos: []map[string]interface{}{
			{
				string(MethodStart): 5,
				string(MethodEnd):   10,
				string(MethodFile):  "test.go",
			},
			{
				string(MethodStart): 8,
				string(MethodEnd):   12,
				string(MethodFile):  "test.go",
			},
		},
	}
	blocksOverlap := parsedOverlap.GetGlobalCodeBlocks()
	if len(blocksOverlap) != 2 {
		t.Errorf("Overlap: Expected 2 blocks, got %d", len(blocksOverlap))
	}
	// [1,4], [13,13]

	// 测试嵌套情况
	// 方法 1: 5-20
	// 方法 2: 10-15
	// ranges: [5,20], [10,15]
	// 1. r=[5,20]: block [1,4], prevEnd = 20
	// 2. r=[10,15]: 10-20 <= 1 => no block, prevEnd = 20
	// trailing: [21, 21]
	parsedNested := &ParsedInfo{
		MethodInfos: []map[string]interface{}{
			{
				string(MethodStart): 5,
				string(MethodEnd):   20,
				string(MethodFile):  "test.go",
			},
			{
				string(MethodStart): 10,
				string(MethodEnd):   15,
				string(MethodFile):  "test.go",
			},
		},
	}
	blocksNested := parsedNested.GetGlobalCodeBlocks()
	if len(blocksNested) != 2 {
		t.Errorf("Nested: Expected 2 blocks, got %d", len(blocksNested))
	}
}
