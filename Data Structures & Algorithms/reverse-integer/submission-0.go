func reverse(x int) int {
	res := 0
	maxFlag, minFlag := math.MaxInt32 / 10, math.MinInt32 / 10
	maxDigit, minDigit := math.MaxInt32 % 10, math.MinInt32 % 10
	for x != 0 {
		digit := x % 10
		x /= 10

		// is res on its way to overflow ?
		if res > maxFlag || res < minFlag {return 0}
		if res == maxFlag || res == minFlag {
			if digit > maxDigit || digit < minDigit {return 0}
		}

		res = res * 10 + digit
	}
	return res
}
