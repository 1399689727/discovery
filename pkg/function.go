package pkg

import "os"

func FileExists(filename string) bool {
	_, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
	}
	return true
}

func RemoveDuplicates(slice []int) []int {
	seen := make(map[int]bool)
	result := []int{}

	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
