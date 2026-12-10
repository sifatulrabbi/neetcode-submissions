func hasDuplicate(nums []int) bool {
    if len(nums) < 2 {
		return false
	}
	tbl := map[int]bool{}
	for _, n := range nums {
		if _, ok := tbl[n]; ok {
			return true
		} else {
			tbl[n] = true
		}
	}
	return false
}
