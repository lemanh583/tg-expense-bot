package handler

import "strconv"

// FormatVND converts integer to formatted VND string (e.g. 5.000.000 ₫)
func FormatVND(n int64) string {
	in := strconv.FormatInt(n, 10)
	var out []byte
	if n < 0 {
		in = in[1:]
		out = append(out, '-')
	}
	for i, c := range in {
		out = append(out, byte(c))
		if (len(in)-i-1)%3 == 0 && i != len(in)-1 {
			out = append(out, '.')
		}
	}
	return string(out) + " ₫"
}
