func isHappy(n int) bool {
    seen := make(map[int]bool)

	for n > 1 {
		if seen[n] {return false}
		seen[n] = true
		x := 0

		for n > 9 {
			digit := n % 10
			x += digit * digit
			n /= 10
		}
		
		x += n * n
		
		n = x
	}
	return true
}
