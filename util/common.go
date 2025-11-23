package util

import (
	"encoding/json"
	"fmt"
	"sort"
)

func AreSlicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func MergeAndDeduplicate(slice1, slice2 []string) []string {
	// 创建一个map来存储唯一的元素
	seen := make(map[string]bool)
	var result []string

	// 遍历第一个切片，将未出现过的元素添加到结果切片和map中
	for _, item := range slice1 {
		if !seen[item] {
			result = append(result, item)
			seen[item] = true
		}
	}

	// 遍历第二个切片，将未出现过的元素添加到结果切片和map中
	for _, item := range slice2 {
		if !seen[item] {
			result = append(result, item)
			seen[item] = true
		}
	}

	return result
}

func RemoveElementByIndex(slice []string, index int) []string {
	// 检查索引是否越界
	if index < 0 || index >= len(slice) {
		return slice
	}
	// 将索引之后的元素前移覆盖要删除的元素
	return append(slice[:index], slice[index+1:]...)
}

func SortMapByFloatKey(m map[float64][]interface{}) []float64 {
	keys := make([]float64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Float64s(keys)
	return keys
}

// Contains 判断切片是否包含某元素
func Contains[T comparable](slice []T, item T) bool {
	for _, a := range slice {
		if a == item {
			return true
		}
	}
	return false
}

func MapToJSON(m interface{}) string {
	// 使用 json.Marshal 将 map 转换为 JSON 字节切片
	jsonData, err := json.Marshal(m)
	if err != nil {
		// 若转换失败，打印错误信息并返回空字符串
		fmt.Printf("Failed to convert map to JSON: %v\n", err)
		return ""
	}
	// 将 JSON 字节切片转换为字符串
	return string(jsonData)
}
