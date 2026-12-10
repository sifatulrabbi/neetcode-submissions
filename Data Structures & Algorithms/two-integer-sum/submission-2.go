func twoSum(nums []int, target int) []int {
	tbl := map[int]int{}
	for i, n := range nums {
		tbl[n] = i
	}

	pair := []int{}
	for i, n := range nums {
		diff := target - n

		if j, ok := tbl[diff]; ok && i != j {
			if i < j {
				pair = append(pair, i, j)
			} else {
				pair = append(pair, j, i)
			}
			break
		}
	}
	return pair
}