package hubsuite_test

// The adapter of ltr8-unicode-units: the one file of the reader that names the library, stating it
// as the shared files ask it (adapter.md of the reader's notes lists what an adapter states).
//
// The library is functions of the package over a text and its octets, and no format: no format
// has a factory, a standard, a write or a caller's refusal. A function of a string is a read the
// reader asks of every case of its format, and its function of octets is the read's form of
// octets, named in Named where its name is not the read's and Bytes (CodePoints beside
// CodePointsInString), so that it is asked and held as the read is.

import (
	"errors"
	"fmt"
	"reflect"

	units "ltr8.io/unicode-units"
)

// The commit of the hub the figures are of, which scripts/fetch-references.sh fetches.
const unitsPin = "840fa68a3876f561dbb7db505e28df72819f2d79"

func unitsIsInt(v any) bool  { _, ok := v.(int64); return ok }
func unitsIsBool(v any) bool { _, ok := v.(bool); return ok }
func unitsIsText(v any) bool { _, ok := v.(string); return ok }

// unitsIsFound is the shape of first-lone-surrogate's accepted: {"index": N}, or {}.
func unitsIsFound(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	if len(m) == 0 {
		return true
	}
	_, ok = m["index"].(int64)
	return ok && len(m) == 1
}

// unitsLen is the host's answer of the octets of a string's UTF-8, which the library leaves to the
// host (the hub's docs/surface.md, Beyond the suite): a Go string is its UTF-8.
func unitsLen(s string) int { return len(s) }

// unitsLenMoreThan and unitsLenFewerThan are the host's answers of the bounds of that count.
func unitsLenMoreThan(s string, limit int64) bool  { return int64(len(s)) > limit }
func unitsLenFewerThan(s string, limit int64) bool { return int64(len(s)) < limit }

// unitsInt is a count or an index the library answers, as a case states one.
func unitsInt(v any, _ *Calls) (any, error) {
	n, ok := v.(int)
	if !ok {
		return nil, fmt.Errorf("a %T, not an int", v)
	}
	return int64(n), nil
}

// unitsSame is an answer that is already of the case's terms: a bool, or a text.
func unitsSame(v any, _ *Calls) (any, error) { return v, nil }

// unitsChecked is a check that accepted: the octets are UTF-8, and the text they encode is the
// host's own conversion of them, which is the case's input itself. unitsTheText holds that it is.
func unitsChecked(v any, _ *Calls) (any, error) {
	if v != nil {
		return nil, fmt.Errorf("the check answered %v", v)
	}
	return true, nil
}

func unitsTheText(accepted any, text string) any {
	if s, ok := accepted.(string); ok && s == text {
		return true
	}
	return fmt.Sprintf("accepted %q, which is not the octets' text %q", accepted, text)
}

// unitsSubpart is the length of the maximal subpart that a check's refusal carries, 0 where it
// accepted.
func unitsSubpart(v any, _ *Calls) (any, error) {
	if v == nil {
		return int64(0), nil
	}
	var e *units.SyntaxError
	if err, ok := v.(error); !ok || !errors.As(err, &e) {
		return nil, fmt.Errorf("the check answered %v", v)
	}
	return int64(e.Length), nil
}

// unitsIndexOption is the argument of an index format's option, of the host's int: every index of
// a case is within 32 bits (the hub's README, The options).
func unitsIndexOption(o map[string]any) []any { n, _ := o["index"].(int64); return []any{int(n)} }

func unitsLimit(name string) func(map[string]any) []any {
	return func(o map[string]any) []any { n, _ := o[name].(int64); return []any{n} }
}

// unitsRefusal reads the library's two refusals: octets that are no UTF-8, by their reason and the
// octet their sequence begins at, and OUT_OF_RANGE, which names no position.
func unitsRefusal(err error) (PortRefusal, bool) {
	switch e := err.(type) {
	case *units.SyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: e.Reason.String(), Index: e.Index, Count: -1}, true
	}
	if reflect.TypeOf(err) == unitsRangeType && err == units.ErrOutOfRange {
		return PortRefusal{Kind: KindSyntax, Name: "OUT_OF_RANGE", Index: noIndex, Count: -1}, true
	}
	return PortRefusal{}, false
}

var (
	unitsSyntaxType = reflect.TypeFor[*units.SyntaxError]()
	unitsRangeType  = reflect.TypeOf(units.ErrOutOfRange)
)

// unitsNoUTF8 is the reasons of octets that are no UTF-8, each of a case with an index.
var unitsNoUTF8 = map[string]bool{"INVALID_START": true, "INVALID_CONTINUATION": true, "TRUNCATED": true}

// unitsOutOfRange is the reason of an index or a code point outside what the question reads.
var unitsOutOfRange = map[string]bool{"OUT_OF_RANGE": false}

// unitsFormat is a format of the library: what the README lists of it, the reads of a string the
// reader asks, and the function of octets the format's More asks.
func unitsFormat(listing Listing, reads []Read) *FormatAdapter {
	fa := &FormatAdapter{
		Listing:      listing,
		Reads:        reads,
		Around:       [2]string{"\U0001F40D\xff", "\xfe\U0001D11E"},
		AroundOctets: [2][]byte{[]byte("\xc2\xa7\xff"), []byte("\xfe\xe2\x80\xa0")},
		Continues:    [2]string{"a", "b"},
	}
	if len(listing.Reasons) > 0 {
		fa.HiddenParts = unitsFirstTwo
	}
	if listing.Reasons != nil {
		if _, ok := listing.Reasons["OUT_OF_RANGE"]; ok {
			fa.RefusalTypes = map[Kind]reflect.Type{KindSyntax: unitsRangeType}
		} else if len(listing.Reasons) > 0 {
			fa.RefusalTypes = map[Kind]reflect.Type{KindSyntax: unitsSyntaxType}
		}
	}
	return fa
}

// unitsFirstTwo is the first two code points of a case's input, which a refusal holds nothing of.
func unitsFirstTwo(c *Case) []string {
	if len(c.Input) == 0 {
		return nil
	}
	return []string{string(c.Input[:min(2, len(c.Input))])}
}

func unitsListing(value Shape, options map[string]Shape, reasons map[string]bool) Listing {
	if options == nil {
		options = map[string]Shape{}
	}
	if reasons == nil {
		reasons = map[string]bool{}
	}
	return Listing{Options: options, Reasons: reasons, Value: value}
}

func unitsFormats() map[string]*FormatAdapter {
	index := map[string]Shape{"index": unitsIsInt}
	plain := func(name string, fn any, answer func(any, *Calls) (any, error)) Read {
		return Read{Name: name, Func: [3]any{fn}, Kind: Plain, Answer: answer}
	}
	bound := func(name string, fn, bytes any, option string) []Read {
		return []Read{{Name: name, Func: [3]any{fn, nil, bytes}, BytesAlone: bytes != nil, Kind: Plain,
			Options: unitsLimit(option), Answer: unitsSame}}
	}
	raising := func(name string, fn any) []Read {
		return []Read{{Name: name, Func: [3]any{fn}, Kind: Raising, Options: unitsIndexOption, Answer: unitsInt}}
	}
	// paired is a read of a string whose function of octets is named otherwise (Named).
	paired := func(r Read, octets any, octetsName string) []Read {
		r.Func[FormBytes], r.Named[FormBytes], r.BytesAlone = octets, octetsName, true
		return []Read{r}
	}
	return map[string]*FormatAdapter{
		"code-points": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			paired(plain("CodePointsInString", units.CodePointsInString, unitsInt), units.CodePoints, "CodePoints")),
		"utf16-units": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			paired(plain("UTF16LenInString", units.UTF16LenInString, unitsInt), units.UTF16Len, "UTF16Len")),
		"utf8-octets": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			[]Read{plain("unitsLen", unitsLen, unitsInt)}),
		"code-points-more-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"max": unitsIsInt}, nil),
			bound("LongerThanCodePoints", units.LongerThanCodePoints, units.LongerThanCodePointsBytes, "max")),
		"code-points-fewer-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"min": unitsIsInt}, nil),
			bound("ShorterThanCodePoints", units.ShorterThanCodePoints, units.ShorterThanCodePointsBytes, "min")),
		"utf8-octets-more-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"max": unitsIsInt}, nil),
			bound("unitsLenMoreThan", unitsLenMoreThan, nil, "max")),
		"utf8-octets-fewer-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"min": unitsIsInt}, nil),
			bound("unitsLenFewerThan", unitsLenFewerThan, nil, "min")),
		"first-lone-surrogate": unitsFormat(unitsListing(unitsIsFound, nil, nil), nil),
		"utf8-text": unitsFormat(unitsListing(unitsIsText, nil, unitsNoUTF8),
			paired(Read{Name: "CheckString", Func: [3]any{units.CheckString}, Kind: Raising, Answer: unitsChecked, Expected: unitsTheText}, units.Check, "Check")),
		"utf8-maximal-subpart": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			paired(plain("CheckString", units.CheckString, unitsSubpart), units.Check, "Check")),
		"quotation": unitsFormat(unitsListing(unitsIsText, nil, nil),
			[]Read{{Name: "Quote", Func: [3]any{units.Quote, nil, units.QuoteBytes}, BytesAlone: true, Kind: Plain, Answer: unitsSame}}),
		"escape": unitsFormat(unitsListing(unitsIsText, nil, nil),
			[]Read{{Name: "Escape", Func: [3]any{units.Escape, nil, units.EscapeBytes}, BytesAlone: true, Kind: Plain, Answer: unitsSame}}),
		"utf16-index-of-code-point": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			raising("UTF16Index", units.UTF16Index)),
		"code-point-index-of-utf16": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			raising("CodePointIndexOfUTF16", units.CodePointIndexOfUTF16)),
		"octet-index-of-code-point": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			paired(raising("ByteIndexInString", units.ByteIndexInString)[0], units.ByteIndex, "ByteIndex")),
		"code-point-index-of-octet": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			paired(raising("CodePointIndexInString", units.CodePointIndexInString)[0], units.CodePointIndex, "CodePointIndex")),
		"code-point-name":           unitsName(),
		"code-point-at":             unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil),
		"code-point-before":         unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil),
		"next-code-point-index":     unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil),
		"previous-code-point-index": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil),
	}
}

// unitsName is code-point-name, which reads no text: the reader asks it by the format's More, of
// the option code_point, a rune.
func unitsName() *FormatAdapter {
	l := unitsListing(unitsIsText, map[string]Shape{"code_point": unitsIsInt}, unitsOutOfRange)
	l.NoText = true
	fa := unitsFormat(l, nil)
	fa.More = func(c *Case, ask *Asker) []string {
		n, _ := c.Options["code_point"].(int64)
		got, err := ask.Call(units.CodePointName, rune(n))
		if err != nil {
			return []string{"CodePointName: " + err.Error()}
		}
		name, refused := got[0].(string), got[1]
		if c.Refused != nil {
			if refused != error(units.ErrOutOfRange) || name != "" {
				return []string{fmt.Sprintf("CodePointName(%d) answered %q, %v, expected OUT_OF_RANGE", n, name, refused)}
			}
			return nil
		}
		if refused != nil || name != c.Accepted {
			return []string{fmt.Sprintf("CodePointName(%d) answered %q, %v, expected %s", n, name, refused, shown(c.Accepted))}
		}
		return nil
	}
	fa.MoreRequired = func(*Case) []string { return []string{"CodePointName"} }
	return fa
}

// unitsIsStep is a case of the four steps, whose index counts UTF-16 units.
func unitsIsStep(c *Case) bool {
	switch c.Format {
	case "code-point-at", "code-point-before", "next-code-point-index", "previous-code-point-index":
		return true
	}
	return false
}

// unitsNegativeOption is a case with an option below 0: a bound's limit, an index or a code point.
func unitsNegativeOption(c *Case) bool {
	for _, v := range c.Options {
		if n, ok := v.(int64); ok && n < 0 {
			return true
		}
	}
	return false
}

func portAdapter() *Adapter {
	return &Adapter{
		Hub: "ltr8-unicode-units", Pin: unitsPin, Root: "..", Fetched: ".references/hubs/ltr8-unicode-units",
		Script: "../scripts/fetch-references.sh", Source: "..",
		Formats: unitsFormats(),
		Counts:  unitsCounts,
		Refusal: unitsRefusal,
		Declared: map[string]string{
			capLone:                "a Go string is of bytes, and holds no lone surrogate; the port reads octets",
			"utf16_steps":          "a Go string's index counts octets, and the port has no step over UTF-16 units",
			"first_lone_surrogate": "a Go string holds no lone surrogate, so the port has none to find",
		},
		Own: map[string]func(*Case) bool{
			"utf16_steps":          unitsIsStep,
			"first_lone_surrogate": func(c *Case) bool { return c.Format == "first-lone-surrogate" },
			"negative_options":     unitsNegativeOption,
		},
		Sections: map[string]Section{
			"What a refusal holds": {Why: "the contract's rule, which the reader holds of every refusal"},
			"The tools":            {Why: "the hub's tools, of which the shared tests run the plants"},
		},
	}
}

// The figures at the pin: the cases judged, those each declaration skips, and each entry point's
// questions over them.
var unitsCounts = Counts{
	Run:     8542,
	Skipped: map[string]int{"first_lone_surrogate": 243, capLone: 2342, "utf16_steps": 1552},
	Asked: map[string]int{
		"ByteIndex(whole)":                  272,
		"ByteIndexInString(a string)":       272,
		"Check(whole)":                      2516,
		"CheckString(a string)":             2516,
		"CodePointIndex(whole)":             433,
		"CodePointIndexInString(a string)":  433,
		"CodePointIndexOfUTF16(a string)":   124,
		"CodePointName":                     33,
		"CodePoints(whole)":                 1297,
		"CodePointsInString(a string)":      1297,
		"Escape(a string)":                  234,
		"EscapeBytes(whole)":                234,
		"LongerThanCodePoints(a string)":    608,
		"LongerThanCodePointsBytes(whole)":  608,
		"Quote(a string)":                   251,
		"QuoteBytes(whole)":                 251,
		"ShorterThanCodePoints(a string)":   608,
		"ShorterThanCodePointsBytes(whole)": 608,
		"UTF16Index(a string)":              105,
		"UTF16Len(whole)":                   1298,
		"UTF16LenInString(a string)":        1298,
		"by the package":                    16026,
		"unitsLen(a string)":                103,
		"unitsLenFewerThan(a string)":       330,
		"unitsLenMoreThan(a string)":        330,
	},
}
