package units

// ScanCheck and ScanCheckString are the library's own scan of Table 3-7 alone, without the host's
// verdict that Check asks first. The host reads ahead of a fault, as far as it likes within the
// text, so what a refusal reads is held of the scan, which reads a fault and no further.
func ScanCheck(b []byte) error { return check(b) }

// ScanCheckString is ScanCheck of a string.
func ScanCheckString(s string) error { return check(s) }

// ScanCodePoints and ScanUTF16Len are the library's own counts, one octet at a time, without the
// host's verdict and the word-at-a-time tally that CodePoints and UTF16Len use on UTF-8.
func ScanCodePoints(b []byte) int { return count(b) }

// ScanUTF16Len is ScanCodePoints of the UTF-16 units.
func ScanUTF16Len(b []byte) int { return utf16Length(b) }
