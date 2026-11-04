package romantoint

// RomanToInt converts a valid Roman numeral in the range [1, 3999] to its
// integer value.
func RomanToInt(s string) int {
	// TODO: implement
	var val [128]int
	val['I'] = 1
	val['V'] = 5
	val['X'] = 10
	val['L'] = 50
	val['C'] = 100
	val['D'] = 500
	val['M'] = 1000

	total := 0
	n := len(s)

	for i := 0; i < n; i++ {
		current := val[s[i]]
		if i+1 < n && current < val[s[i+1]] {
			total -= current
		} else {
			total += current
		}
	}
	return total
}
