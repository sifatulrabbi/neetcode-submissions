func trap(height []int) int {
	l := len(height)

	if l < 3 {
		return 0
	}

	trappedWater := 0
	// for i := 1; i < l; i++ {
	// 	x, y := findBoundaries(height, i)
	// 	trappedWater += waterAt(x, height[i], y)
	// }
	
	leftBound := findLeftBoundaries(height)
	rightBound := findRightBoundaries(height)
	for i := 0; i < l; i++ {
		left := leftBound[i]
		right := rightBound[i]
		v := height[i]
		if left < v || right < v {
			continue
		}
		trappedWater += min(left - v, right - v)
	}

	return trappedWater
}

// func findBoundaries(height []int, i int) (int, int) {
// 	left, right := 0, 0
// 	for j := i-1; j >=0; j-- {
// 		if height[j] > left {
// 			left = height[j]
// 		}
// 	}
// 	for j := i+1; j<len(height); j++ {
// 		if height[j] > right {
// 			right = height[j]
// 		}
// 	}
// 	return left, right
// }

func waterAt(left, current, right int) int {
	if current > left || current > right {
		return 0
	}

	lc := left - current
	rc := right - current
	if lc > rc {
		return rc
	}
	return lc
}

func findLeftBoundaries(height []int) []int {
	left := make([]int, len(height))
	for i := 1; i < len(height); i++ {
		left[i] = max(height[i-1], left[i-1])
	}
	return left
}

func findRightBoundaries(height []int) []int {
	right := make([]int, len(height))
	for i := len(height)-2; i >= 0; i-- {
		right[i] = max(right[i+1], height[i+1])
	}
	return right
}