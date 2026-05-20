func ladderLength(beginWord string, endWord string, wordList []string) int {
    set := make(map[string][]string)

	found := false
	for _, w := range wordList {
		if w == endWord {found = true}

		for i := 0; i < len(w); i++ {
			temp := w[:i] + "*" + w[i+1:]
			set[temp] = append(set[temp], w)
		}
	}
	if !found {return 0}

	q := []string{beginWord}
	visited := make(map[string]bool)
	steps := 1

	for len(q) > 0 {
		size := len(q)
		for k := 0; k < size; k ++{
			w := q[k]
			for i := 0; i < len(w); i++ {
				temp := w[:i] + "*" + w[i+1:]

				for _, word := range set[temp] {
					if word == endWord {return steps + 1}
					if visited[word] {continue}
					visited[word] = true
					q = append(q, word)
				}
			}
		}
		steps++
		q = q[size:]
	}
	return 0
}
