package intron

// Private variables and methods
var complement = func() (t [256]byte) {
	// Set default conversion => N
	for i := range t {
		t[i] = 'N'
	}
	// Conversion strings
	from := "ACGTURYSWKMBDHVN-"
	to := "TGCAAYRSWMKVHDBN-"
	for i := range from {
		t[from[i]] = to[i]             // Uppercase
		t[from[i]|0x20] = to[i] | 0x20 // Lowercase
	}
	return t
}()

func revComp(s []byte) []byte {
	out := make([]byte, len(s))
	for i, b := range s {
		out[len(s)-1-i] = complement[b]
	}
	return out
}
