func isAnagram(s string, t string) bool {
	tLen := len(t)
	sLen := len(s)
	tbl := map[string]int{}

	if tLen != sLen {
		return false
	}

	for i:=0; i < tLen; i++ {
		val := string(t[i])
		if _, ok := tbl[val]; ok {
			tbl[val]++	
		} else {
			tbl[val] = 1
		}
	}

	for i:=0; i < sLen; i++ {
		val := string(s[i])
		if count, ok := tbl[val]; ok && count != 0 {
			tbl[val]--
		} else {
			return false
		}
	}

	return true
}
