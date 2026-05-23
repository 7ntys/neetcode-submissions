func myPow(x float64, n int) float64 {
    if n < 0 {
		x = 1 / x
		n = -1 * n
	}
	return fastPow(x, n)
}

func fastPow(x float64, n int) float64 {
	if n == 0 {return 1}
	res := 1.0
	if n % 2 ==  1 {
		res = x
	}
	fast := fastPow(x, n / 2)
	res *= fast * fast
	return res
}