func eraseOverlapIntervals(intervals [][]int) int {
    sort.Slice(intervals, func(i,j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	fmt.Println(intervals)
	cleaned := [][]int{intervals[0]}
	for i := 0; i < len(intervals); i++ {
		last := cleaned[len(cleaned) - 1]
		if last[1] > intervals[i][0] {
			// which one to keep ?
			if last[1] < intervals[i][1] {
				continue
			} else {
				cleaned = cleaned[:len(cleaned) - 1]
				cleaned = append(cleaned, intervals[i])
			}
		} else {
			cleaned = append(cleaned, intervals[i])
		}
	}	
	fmt.Println(cleaned)
	return len(intervals) - len(cleaned)
}
