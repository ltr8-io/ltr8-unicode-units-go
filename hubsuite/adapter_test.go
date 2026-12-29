package hubsuite_test

// The adapter of ltr8-unicode-units: the one file of the reader that names the library, stating it
// as the shared files ask it (adapter.md of the reader's notes lists what an adapter states).
//
// The library is functions of the package over a text and its octets, and no format: no format
// has a factory, a standard, a write or a caller's refusal. A function of a string is a read the
// reader asks of every case of its format; the reader names a read's form of octets by the read's
// name and Bytes, so a function of octets named otherwise (CodePoints beside CodePointsInString)
// is asked by the format's More, through the Asker, of the same case.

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

// unitsOctetsOf is the octets a function of octets is asked of: a case's octets, or its input's
// UTF-8, in an array of their own.
func unitsOctetsOf(c *Case) []byte {
	if c.HasOctets {
		return append([]byte(nil), c.Octets...)
	}
	return []byte(c.Text())
}

// unitsOctetIndex is a refusal's index of a case in octets: a case of octets states it so, and a
// case of a text in code points of it.
func unitsOctetIndex(c *Case, at int) int {
	if c.HasOctets {
		return at
	}
	return len(string(c.Input[:min(at, len(c.Input))]))
}

// An unitsOctets is a function of octets that the reader's reads do not name: the function, the
// arguments after the octets that the case's options make, whether it refuses by its error, and
// the answer of its results as the case states it, with what accepted asks of it.
type unitsOctets struct {
	fn       any
	args     func(options map[string]any) []any
	raising  bool
	answer   func(v any, _ *Calls) (any, error)
	expected func(accepted any, text string) any
}

// more asks the function of octets through the Asker, beside the reader's read of the string, and
// holds its answer to the case: the answer the case states, or its refusal by the reason and the
// index in octets, or OUT_OF_RANGE with none. The reader's holds of what a refusal holds are of the
// read of the string, whose refusal is of the same scan.
func (u unitsOctets) more(c *Case, ask *Asker) []string {
	name := qualifiedName(u.fn)
	args := []any{unitsOctetsOf(c)}
	if u.args != nil {
		args = append(args, u.args(c.Options)...)
	}
	got, err := ask.Call(u.fn, args...)
	if err != nil {
		return []string{name + ": " + err.Error()}
	}
	var refused error
	if u.raising {
		refused, _ = got[len(got)-1].(error)
	}
	if c.Refused != nil {
		if refused == nil {
			return []string{fmt.Sprintf("%s answered %s, expected refused", name, shown(got[0]))}
		}
		r, ok := unitsRefusal(refused)
		if !ok {
			return []string{fmt.Sprintf("%s refused with a %T, no refusal of the library", name, refused)}
		}
		want := noIndex
		if n, ok := c.Refused["index"].(int64); ok {
			want = unitsOctetIndex(c, int(n))
		}
		if r.Kind != KindSyntax || r.Name != c.Refused["reason"] || r.Index != want {
			return []string{fmt.Sprintf("%s refused for %s %s at %d, expected %v at %d", name, r.Kind, r.Name, r.Index, c.Refused["reason"], want)}
		}
		return nil
	}
	if refused != nil {
		return []string{fmt.Sprintf("%s refused for %v, expected accepted", name, refused)}
	}
	answer, err := u.answer(got[0], nil)
	if err != nil {
		return []string{fmt.Sprintf("%s answered what is no answer of the case: %v", name, err)}
	}
	want := c.Accepted
	if u.expected != nil {
		want = u.expected(c.Accepted, string(unitsOctetsOf(c)))
	}
	if !sameJSON(answer, want) {
		return []string{fmt.Sprintf("%s answered %s, expected %s", name, shown(answer), shown(want))}
	}
	return nil
}

func (u unitsOctets) required(*Case) []string { return []string{qualifiedName(u.fn)} }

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
func unitsFormat(listing Listing, reads []Read, octets *unitsOctets) *FormatAdapter {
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
	if octets != nil {
		fa.More, fa.MoreRequired = octets.more, octets.required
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
	count := &unitsOctets{fn: units.CodePoints, answer: unitsInt}
	return map[string]*FormatAdapter{
		"code-points": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			[]Read{plain("CodePointsInString", units.CodePointsInString, unitsInt)}, count),
		"utf16-units": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			[]Read{plain("UTF16LenInString", units.UTF16LenInString, unitsInt)},
			&unitsOctets{fn: units.UTF16Len, answer: unitsInt}),
		"utf8-octets": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			[]Read{plain("unitsLen", unitsLen, unitsInt)}, nil),
		"code-points-more-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"max": unitsIsInt}, nil),
			bound("LongerThanCodePoints", units.LongerThanCodePoints, units.LongerThanCodePointsBytes, "max"), nil),
		"code-points-fewer-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"min": unitsIsInt}, nil),
			bound("ShorterThanCodePoints", units.ShorterThanCodePoints, units.ShorterThanCodePointsBytes, "min"), nil),
		"utf8-octets-more-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"max": unitsIsInt}, nil),
			bound("unitsLenMoreThan", unitsLenMoreThan, nil, "max"), nil),
		"utf8-octets-fewer-than": unitsFormat(unitsListing(unitsIsBool, map[string]Shape{"min": unitsIsInt}, nil),
			bound("unitsLenFewerThan", unitsLenFewerThan, nil, "min"), nil),
		"first-lone-surrogate": unitsFormat(unitsListing(unitsIsFound, nil, nil), nil, nil),
		"utf8-text": unitsFormat(unitsListing(unitsIsText, nil, unitsNoUTF8),
			[]Read{{Name: "CheckString", Func: [3]any{units.CheckString}, Kind: Raising, Answer: unitsChecked, Expected: unitsTheText}},
			&unitsOctets{fn: units.Check, raising: true, answer: unitsChecked, expected: unitsTheText}),
		"utf8-maximal-subpart": unitsFormat(unitsListing(unitsIsInt, nil, nil),
			[]Read{plain("CheckString", units.CheckString, unitsSubpart)},
			&unitsOctets{fn: units.Check, answer: unitsSubpart}),
		"quotation": unitsFormat(unitsListing(unitsIsText, nil, nil),
			[]Read{{Name: "Quote", Func: [3]any{units.Quote, nil, units.QuoteBytes}, BytesAlone: true, Kind: Plain, Answer: unitsSame}}, nil),
		"escape": unitsFormat(unitsListing(unitsIsText, nil, nil),
			[]Read{{Name: "Escape", Func: [3]any{units.Escape, nil, units.EscapeBytes}, BytesAlone: true, Kind: Plain, Answer: unitsSame}}, nil),
		"utf16-index-of-code-point": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			raising("UTF16Index", units.UTF16Index), nil),
		"code-point-index-of-utf16": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			raising("CodePointIndexOfUTF16", units.CodePointIndexOfUTF16), nil),
		"octet-index-of-code-point": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			raising("ByteIndexInString", units.ByteIndexInString),
			&unitsOctets{fn: units.ByteIndex, args: unitsIndexOption, raising: true, answer: unitsInt}),
		"code-point-index-of-octet": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange),
			raising("CodePointIndexInString", units.CodePointIndexInString),
			&unitsOctets{fn: units.CodePointIndex, args: unitsIndexOption, raising: true, answer: unitsInt}),
		"code-point-name":           unitsName(),
		"code-point-at":             unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil, nil),
		"code-point-before":         unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil, nil),
		"next-code-point-index":     unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil, nil),
		"previous-code-point-index": unitsFormat(unitsListing(unitsIsInt, index, unitsOutOfRange), nil, nil),
	}
}

// unitsName is code-point-name, which reads no text: the reader asks it by the format's More, of
// the option code_point, a rune.
func unitsName() *FormatAdapter {
	l := unitsListing(unitsIsText, map[string]Shape{"code_point": unitsIsInt}, unitsOutOfRange)
	l.NoText = true
	fa := unitsFormat(l, nil, nil)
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
		"ByteIndex":                         272,
		"ByteIndexInString(a string)":       272,
		"Check":                             2516,
		"CheckString(a string)":             2516,
		"CodePointIndex":                    433,
		"CodePointIndexInString(a string)":  433,
		"CodePointIndexOfUTF16(a string)":   124,
		"CodePointName":                     33,
		"CodePoints":                        1297,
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
		"UTF16Len":                          1298,
		"UTF16LenInString(a string)":        1298,
		"by the package":                    10210,
		"unitsLen(a string)":                103,
		"unitsLenFewerThan(a string)":       330,
		"unitsLenMoreThan(a string)":        330,
	},
}
