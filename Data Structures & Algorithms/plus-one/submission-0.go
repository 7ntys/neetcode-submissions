func plusOne(digits []int) []int {
    carry := 1

	for i := len(digits) - 1; i >= 0; i-- {
		digits[i] += carry
		carry = 0
		if digits[i] > 9 {
			carry = digits[i] / 10
			digits[i] %= 10
		}
	}

	if carry > 0 {
		res := []int{carry}
		res = append(res, digits...)
		return res
	}
	return digits
}
