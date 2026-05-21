func foreignDictionary(words []string) string {
    graph := make(map[byte][]byte)

	for _, w := range words {
		for i := 0; i < len(w); i++ {
			if _, ok := graph[w[i]]; !ok {
				graph[w[i]] = []byte{}
			}
		}
	}

	for i := 0; i < len(words) - 1; i++ {
		j := 0

		minLen := min(len(words[i]), len(words[i + 1]))

		for j < minLen && words[i][j] == words[i+1][j] {
			j++
		}

		if j == minLen {
			if len(words[i]) > len(words[i+1]) {
				return ""
			}
			continue
		}
		graph[words[i][j]] = append(graph[words[i][j]], words[i+1][j])
	}

	inDegree := make(map[byte]int)

	for key, deps := range graph {
		if _, ok := inDegree[key]; !ok {
			inDegree[key] = 0
		}

		for _, dep := range deps {
			inDegree[dep]++
		}
	}

	q := []byte{}

	for key, deg := range inDegree {
		if deg == 0 {q = append(q, key)}
	}

	var b strings.Builder
	for len(q) > 0 {
		char := q[0]
		q = q[1:]
		b.WriteByte(char)
		// Update deps = 
		for _, dep := range graph[char] {
			inDegree[dep]--
			if inDegree[dep] == 0 {q = append(q, dep)}
		}
	}
	if b.Len() != len(inDegree) {return ""}
	return b.String()
}
