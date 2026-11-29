package reversestring

// Reverse returns s with its Unicode code points (runes) in reverse order.
// Multi-byte UTF-8 characters must remain intact.
func Reverse(s string) string {
	// TODO: implement
	rn := []rune(s)
	nrn := []rune{}
	for i := len(rn) - 1; i >= 0; i-- {
		nrn = append(nrn, rn[i])
	}
	return string(nrn)
}

func reverseString(s string) string {
	rn := []rune(s)
	for i := 0; i < len(s)/2; i++ {
		sp := rn[i]
		rn[i] = rn[len(rn)-(i+1)]
		rn[len(rn)-(i+1)] = sp
	}

	return string(rn)
}
