type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var b strings.Builder

	for _, w := range strs {
		b.WriteString(strconv.Itoa(len(w)))
		b.WriteByte('#')
		b.WriteString(w)
	}
	return b.String()
}

func (s *Solution) Decode(encoded string) []string {
	i := 0
	res := []string{}
	for i < len(encoded) {
		j := i

		for encoded[j] != '#' {
			j++
		}
		length, _ := strconv.Atoi(encoded[i:j])
		start := j + 1
		end := start + length
		res = append(res, encoded[start:end])
		i = end 
	}
	return res
}
