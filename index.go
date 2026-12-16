package units

// UTF16Index is the UTF-16 index of the code point of the text s at the code-point index cp, or of
// the end of s where cp is its length: the units of the cp code points before it. A string that
// holds octets that are no UTF-8 counts each maximal subpart one code point, of one unit. A cp
// below 0 or past the end is refused with ErrOutOfRange. It reads the first cp code points.
//
//go:noinline
func UTF16Index(s string, cp int) (int, error) {
	if cp < 0 {
		return 0, ErrOutOfRange
	}
	units := 0
	for i, seen := 0, 0; seen < cp; seen++ {
		if i >= len(s) {
			return 0, ErrOutOfRange
		}
		w, reason := sequence(s, i)
		units += units16(w, reason)
		i += w
	}
	return units, nil
}

// CodePointIndexOfUTF16 is the code-point index of the unit of the text s at the UTF-16 index i, or
// of the end of s where i is its length in units. An index between the halves of a pair, which a
// UTF-16 index may name, answers the pair's code point. An i below 0 or past the end is refused
// with ErrOutOfRange.
//
//go:noinline
func CodePointIndexOfUTF16(s string, i int) (int, error) {
	if i < 0 {
		return 0, ErrOutOfRange
	}
	units, seen := 0, 0
	for pos := 0; pos < len(s); seen++ {
		w, reason := sequence(s, pos)
		u := units16(w, reason)
		if i < units+u {
			return seen, nil
		}
		units += u
		pos += w
	}
	if i == units {
		return seen, nil
	}
	return 0, ErrOutOfRange
}

// byteIndex is the octet index of the code point at cp of s, or of its end.
func byteIndex[S octets](s S, cp int) (int, error) {
	if cp < 0 {
		return 0, ErrOutOfRange
	}
	i := 0
	for seen := 0; seen < cp; seen++ {
		if i >= len(s) {
			return 0, ErrOutOfRange
		}
		w, _ := sequence(s, i)
		i += w
	}
	return i, nil
}

// codePointIndex is the code-point index of the octet at i of s, or of its end.
func codePointIndex[S octets](s S, i int) (int, error) {
	if i < 0 || i > len(s) {
		return 0, ErrOutOfRange
	}
	seen := 0
	for pos := 0; pos < len(s); seen++ {
		w, _ := sequence(s, pos)
		if i < pos+w {
			return seen, nil
		}
		pos += w
	}
	return seen, nil
}

// ByteIndex is the octet index of the code point at the code-point index cp of the text that the
// UTF-8 octets b decode to, or of their end where cp is the number of code points, each maximal
// subpart of octets that are no UTF-8 counting one. A cp below 0 or past the end is refused with
// ErrOutOfRange. It reads the first cp code points.
//
//go:noinline
func ByteIndex(b []byte, cp int) (int, error) { return byteIndex(b, cp) }

// ByteIndexInString is ByteIndex of the octets of s.
//
//go:noinline
func ByteIndexInString(s string, cp int) (int, error) { return byteIndex(s, cp) }

// CodePointIndex is the code-point index of the octet at i of the UTF-8 octets b, or of their end
// where i is their length. An index inside a sequence, or inside a maximal subpart of octets that
// are no UTF-8, answers the start of that sequence or subpart. An i below 0 or past the end is
// refused with ErrOutOfRange.
//
//go:noinline
func CodePointIndex(b []byte, i int) (int, error) { return codePointIndex(b, i) }

// CodePointIndexInString is CodePointIndex of the octets of s.
//
//go:noinline
func CodePointIndexInString(s string, i int) (int, error) { return codePointIndex(s, i) }
