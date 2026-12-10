func isAnagram(s string, t string) bool {
    if len(s) != len(t) {
        return false
    }

    tbl := map[byte]int{}

    for i := 0; i < len(t); i++ {
        tbl[t[i]]++
    }

    for i := 0; i < len(s); i++ {
        if tbl[s[i]] == 0 {
            return false
        }

        tbl[s[i]]--
    }

    return true
}