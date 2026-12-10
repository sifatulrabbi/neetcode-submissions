func longestConsecutive(nums []int) int {
	if len(nums) < 1 {
		return 0
	}
	if len(nums) < 2 {
		return 1
	}

	hashMap := map[int]bool{}
	for _, v := range nums {
		hashMap[v] = true
	}

	maxSequence := 0
	for num := range hashMap {
		if _, hasBefore := hashMap[num-1]; hasBefore {
			continue
		}

		// when no before is found
		sequence := 1
		for i := num+1; ; i++ {
			if _, ok := hashMap[i]; ok {
				sequence++
			} else {
				break
			}
		}
		if sequence > maxSequence {
			maxSequence = sequence
		}
	}

	return maxSequence
}