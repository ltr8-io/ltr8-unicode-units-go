package units_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// formats are the formats of the hub's README, with the options and the reasons it lists for each.
var formats = func() map[string]suiteFormat {
	f := map[string]suiteFormat{}
	for _, name := range []string{"code-points", "utf16-units", "utf8-octets", "first-lone-surrogate",
		"quotation", "escape", "utf8-maximal-subpart"} {
		f[name] = suiteFormat{}
	}
	f["utf8-text"] = suiteFormat{reasons: []string{"INVALID_START", "INVALID_CONTINUATION", "TRUNCATED"}, indexed: true}
	for name, option := range map[string]string{
		"code-points-more-than": "max", "utf8-octets-more-than": "max",
		"code-points-fewer-than": "min", "utf8-octets-fewer-than": "min",
	} {
		f[name] = suiteFormat{options: []string{option}}
	}
	// These refuse for OUT_OF_RANGE, which names no position.
	for name, option := range map[string]string{
		"utf16-index-of-code-point": "index", "code-point-index-of-utf16": "index",
		"octet-index-of-code-point": "index", "code-point-index-of-octet": "index",
		"code-point-at": "index", "code-point-before": "index", "next-code-point-index": "index",
		"previous-code-point-index": "index", "code-point-name": "code_point",
	} {
		f[name] = suiteFormat{options: []string{option}, reasons: []string{"OUT_OF_RANGE"}, unindexed: true}
	}
	return f
}()

// The steps are the formats of the capability utf16_steps, which a Go string cannot ask: its index
// counts octets, and a UTF-16 index is no part of it.
var steps = []string{"code-point-at", "code-point-before", "next-code-point-index", "previous-code-point-index"}

// The port's declarations of what it lacks, which the hub's docs/differences.md states.
var declared = []string{"lone_surrogates", "utf16_steps", "first_lone_surrogate"}

// wantMarked is the cases that each capability of the hub's README marks, at the commit that
// scripts/fetch-references.sh pins. A moved pin changes them, and shows here what it brings.
var wantMarked = map[string]int{
	"octets": 4539, "lone_surrogates": 2342, "utf16_steps": 1552, "first_lone_surrogate": 243,
	"negative_options": 229,
}

// wantFamilies and wantFormats are the cases of each family and of each format, as the hub's README
// counts the first.
var wantFamilies = map[string]int{
	"bounds": 1050, "choice-byte-order-mark": 35, "choice-escape": 280,
	"choice-inside-character": 195, "choice-lone-surrogate-octets": 228,
	"choice-negative-limit": 110, "choice-quotation": 306, "choice-step-inside-pair": 232,
	"code-point-names": 33, "f5-ff": 276, "lengths": 92, "lone-surrogates": 224,
	"octet-indexes": 192, "out-of-range-indexes": 88, "out-of-range-steps": 180, "overlong": 216,
	"past-last": 96, "positions": 380, "replacement-character": 100, "sampled": 2320,
	"sampled-indexes": 592, "sampled-steps": 836, "steps": 304, "surrogates": 128,
	"table-3-7": 2180, "truncation": 700, "utf16-indexes": 162,
}

var wantFormats = map[string]int{
	"code-point-at": 388, "code-point-before": 388, "code-point-index-of-octet": 433,
	"code-point-index-of-utf16": 279, "code-point-name": 33, "code-points": 1437,
	"code-points-fewer-than": 825, "code-points-more-than": 825, "escape": 280,
	"first-lone-surrogate": 243, "next-code-point-index": 388, "octet-index-of-code-point": 272,
	"previous-code-point-index": 388, "quotation": 306, "utf16-index-of-code-point": 245,
	"utf16-units": 1298, "utf8-maximal-subpart": 1194, "utf8-octets": 123,
	"utf8-octets-fewer-than": 434, "utf8-octets-more-than": 434, "utf8-text": 1322,
}

const (
	wantFiles = 27
	wantCases = 11535
	// wantSkipped is the cases that a declaration marks, each counted once: a case marked by two is
	// skipped once, and counted for the first of them in the order declared.
	wantSkipped = 2993
	wantRun     = wantCases - wantSkipped
)

// wantSkippedBy is the skipped cases counted for the first declaration that marks each.
var wantSkippedBy = map[string]int{"lone_surrogates": 2342, "utf16_steps": 548, "first_lone_surrogate": 103}

type result struct {
	files, cases, run, passed, skipped int
	marked, skippedBy                  map[string]int
	perFamily, perFormat               map[string]int
	failures, faults                   []string
}

// marks says which capabilities of the suite a case marks, by its content as the contract says.
func marks(c suiteCase) (names []string) {
	if c.ofOctets {
		names = append(names, "octets")
	}
	if c.loneSurrogate {
		names = append(names, "lone_surrogates")
	}
	if slices.Contains(steps, c.format) {
		names = append(names, "utf16_steps")
	}
	if c.format == "first-lone-surrogate" {
		names = append(names, "first_lone_surrogate")
	}
	if negativeOption(c) {
		names = append(names, "negative_options")
	}
	return names
}

// negativeOption is whether the case sets an option, a limit, an index or a code point, below 0.
func negativeOption(c suiteCase) bool {
	for _, raw := range c.options {
		var n int64
		if json.Unmarshal(raw, &n) == nil && n < 0 {
			return true
		}
	}
	return false
}

// judgeHub asks the library every case of the suite of the hub checked out at hub.
func judgeHub(hub string) (*result, error) {
	cases, err := readSuite(hub, formats)
	res := &result{cases: len(cases), perFamily: map[string]int{}, perFormat: map[string]int{},
		marked: map[string]int{}, skippedBy: map[string]int{}}
	if err != nil {
		res.faults = strings.Split(err.Error(), "\n")
	}
	entries, dirErr := os.ReadDir(filepath.Join(hub, "conformance", "cases"))
	if dirErr != nil {
		return nil, dirErr
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			res.files++
		}
	}
	for _, c := range cases {
		family, _, _ := strings.Cut(c.id, ".")
		res.perFamily[family]++
		res.perFormat[c.format]++
		names := marks(c)
		for _, name := range names {
			res.marked[name]++
		}
		if skip := slices.IndexFunc(declared, func(d string) bool { return slices.Contains(names, d) }); skip >= 0 {
			res.skipped++
			res.skippedBy[declared[skip]]++
			continue
		}
		res.run++
		if err := ask(c); err != nil {
			res.failures = append(res.failures, c.id+": "+err.Error())
			continue
		}
		res.passed++
	}
	return res, nil
}

// countsFault says how the numbers of a result differ from the ones this port asserts.
func countsFault(res *result) (faults []string) {
	check := func(what string, got, want int) {
		if got != want {
			faults = append(faults, fmt.Sprintf("%s: %d, want %d", what, got, want))
		}
	}
	if !maps.Equal(res.perFamily, wantFamilies) {
		faults = append(faults, fmt.Sprintf("the cases by family:\n got %v\nwant %v", res.perFamily, wantFamilies))
	}
	if !maps.Equal(res.perFormat, wantFormats) {
		faults = append(faults, fmt.Sprintf("the cases by format:\n got %v\nwant %v", res.perFormat, wantFormats))
	}
	check("files", res.files, wantFiles)
	check("cases", res.cases, wantCases)
	check("run", res.run, wantRun)
	check("skipped", res.skipped, wantSkipped)
	check("run and skipped", res.run+res.skipped, res.cases)
	check("passed and failed", res.passed+len(res.failures), res.run)
	for name, want := range wantMarked {
		check("marked by "+name, res.marked[name], want)
	}
	for name, want := range wantSkippedBy {
		check("skipped for "+name, res.skippedBy[name], want)
	}
	if len(res.marked) != len(wantMarked) {
		faults = append(faults, fmt.Sprintf("capabilities marked: %v", res.marked))
	}
	return faults
}

func TestHub(t *testing.T) {
	hub := hubDirectory(t, "ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS")
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res.faults {
		t.Errorf("a fault of the suite: %s", f)
	}
	for _, f := range res.failures {
		t.Error(f)
	}
	for _, f := range countsFault(res) {
		t.Error(f)
	}
	readme, err := os.ReadFile(filepath.Join(hub, "conformance", "cases", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	checkAgainstReadme(t, string(readme))
	t.Logf("%d files, %d cases: %d run, %d passed, %d skipped %v; marked %v", res.files, res.cases, res.run,
		res.passed, res.skipped, res.skippedBy, res.marked)
}

// The skips are the cases that a declaration marks and no others, and a declaration that marks no
// case would fail the count above.
func TestWhatIsSkippedIsWhatIsDeclared(t *testing.T) {
	hub := hubDirectory(t, "ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS")
	cases, err := readSuite(hub, formats)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		names := marks(c)
		skipped := slices.ContainsFunc(names, func(n string) bool { return slices.Contains(declared, n) })
		if c.loneSurrogate && !skipped {
			t.Errorf("%s holds a lone surrogate and is asked", c.id)
		}
		if skipped && !c.loneSurrogate && !slices.Contains(steps, c.format) && c.format != "first-lone-surrogate" {
			t.Errorf("%s is skipped and no declaration marks it", c.id)
		}
	}
}

// bytesOf is the octets of a case's text.
func bytesOf(c suiteCase) []byte { return []byte(c.text) }

// surroundings are the octets around a range: each would complete a sequence that the range ends
// inside, or begin one that the range starts after, so that a read past either end changes the
// answer.
var surroundings = []struct{ before, after string }{
	{"\x80\xE2\x82", "\x90\x80\x80\x41"},
	{"\xF0\x9F\x98", "\xA0\x80\x80\x41"},
	{"\xC2", "\x80\x80\x80\x80"},
	{"", "\x8F\x80\x80\x80"},
}

// ranges gives a text as the part of a larger one, in every kind of surroundings: a slice of
// bytes whose capacity runs on, and a substring.
func ranges(text string) (parts []string, slices_ [][]byte) {
	for _, s := range surroundings {
		whole := s.before + text + s.after
		parts = append(parts, whole[len(s.before):len(s.before)+len(text)])
		buf := []byte(whole)
		slices_ = append(slices_, buf[len(s.before):len(s.before)+len(text)])
	}
	return parts, slices_
}

// text is a case's input, or its octets, as the string and the bytes that a caller holds, and each
// again as a part of a larger text. A read of a range answers as the whole does.
type text struct {
	strs  []string
	bytes [][]byte
}

func textOf(c suiteCase) text {
	parts, slices_ := ranges(c.text)
	return text{append([]string{c.text, string(bytesOf(c))}, parts...),
		append([][]byte{bytesOf(c)}, slices_...)}
}

func ask(c suiteCase) error {
	if !c.hasText {
		return errors.New("a case of no text")
	}
	t := textOf(c)
	switch c.format {
	case "code-points":
		want, err := intOf(c.accepted)
		if err != nil {
			return err
		}
		for _, s := range t.strs {
			if got := units.CodePointsInString(s); got != want {
				return fmt.Errorf("CodePointsInString %d, want %d", got, want)
			}
		}
		for _, b := range t.bytes {
			if got := units.CodePoints(b); got != want {
				return fmt.Errorf("CodePoints %d, want %d", got, want)
			}
		}
		if utf8.ValidString(c.text) && utf8.RuneCountInString(c.text) != want {
			return fmt.Errorf("the host counts %d of a text that is UTF-8", utf8.RuneCountInString(c.text))
		}
	case "utf16-units":
		want, err := intOf(c.accepted)
		if err != nil {
			return err
		}
		for _, s := range t.strs {
			if got := units.UTF16LenInString(s); got != want {
				return fmt.Errorf("UTF16LenInString %d, want %d", got, want)
			}
		}
		for _, b := range t.bytes {
			if got := units.UTF16Len(b); got != want {
				return fmt.Errorf("UTF16Len %d, want %d", got, want)
			}
		}
	case "utf8-octets":
		want, err := intOf(c.accepted)
		if err != nil {
			return err
		}
		// The host answers it: the length of a string is the octets of its UTF-8.
		if got := len(c.text); got != want {
			return fmt.Errorf("len %d, want %d", got, want)
		}
	case "code-points-more-than", "code-points-fewer-than", "utf8-octets-more-than", "utf8-octets-fewer-than":
		return askBound(c, t)
	case "utf8-text", "utf8-maximal-subpart":
		return askUTF8(c, t)
	case "quotation", "escape":
		return askQuotation(c, t)
	case "code-point-name":
		return askName(c)
	case "utf16-index-of-code-point", "code-point-index-of-utf16", "octet-index-of-code-point",
		"code-point-index-of-octet":
		return askIndex(c, t)
	default:
		return fmt.Errorf("a format that this port asks nothing of: %s", c.format)
	}
	return nil
}

func intOf(raw json.RawMessage) (int, error) {
	var n int64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, err
	}
	return int(n), nil
}

func optionOf(c suiteCase, name string) (int64, error) {
	var n int64
	raw, ok := c.options[name]
	if !ok {
		return 0, fmt.Errorf("no option %q", name)
	}
	err := json.Unmarshal(raw, &n)
	return n, err
}

func askBound(c suiteCase, t text) error {
	var want bool
	if err := json.Unmarshal(c.accepted, &want); err != nil {
		return err
	}
	option := "max"
	if strings.Contains(c.format, "fewer") {
		option = "min"
	}
	limit, err := optionOf(c, option)
	if err != nil {
		return err
	}
	type read struct {
		name string
		of   func(limit int64) bool
	}
	var reads []read
	switch c.format {
	case "code-points-more-than":
		for _, s := range t.strs {
			reads = append(reads, read{"LongerThanCodePoints", func(l int64) bool { return units.LongerThanCodePoints(s, l) }})
		}
		for _, b := range t.bytes {
			reads = append(reads, read{"LongerThanCodePointsBytes", func(l int64) bool { return units.LongerThanCodePointsBytes(b, l) }})
		}
	case "code-points-fewer-than":
		for _, s := range t.strs {
			reads = append(reads, read{"ShorterThanCodePoints", func(l int64) bool { return units.ShorterThanCodePoints(s, l) }})
		}
		for _, b := range t.bytes {
			reads = append(reads, read{"ShorterThanCodePointsBytes", func(l int64) bool { return units.ShorterThanCodePointsBytes(b, l) }})
		}
	case "utf8-octets-more-than":
		// The host answers it, by the length of the string.
		reads = append(reads, read{"int64(len(s)) > max", func(l int64) bool { return int64(len(c.text)) > l }})
	default:
		reads = append(reads, read{"int64(len(s)) < min", func(l int64) bool { return int64(len(c.text)) < l }})
	}
	for _, r := range reads {
		if got := r.of(limit); got != want {
			return fmt.Errorf("%s of %d answers %v", r.name, limit, got)
		}
	}
	return nil
}

func askUTF8(c suiteCase, t text) error {
	check := []struct {
		name string
		of   func() error
	}{}
	for _, s := range t.strs {
		check = append(check, struct {
			name string
			of   func() error
		}{"CheckString", func() error { return units.CheckString(s) }})
	}
	for _, b := range t.bytes {
		check = append(check, struct {
			name string
			of   func() error
		}{"Check", func() error { return units.Check(b) }})
	}
	valid := utf8.ValidString(c.text)
	if c.format == "utf8-maximal-subpart" {
		want, err := intOf(c.accepted)
		if err != nil {
			return err
		}
		for _, k := range check {
			err := k.of()
			var refusal *units.SyntaxError
			switch {
			case want == 0 && err != nil:
				return fmt.Errorf("%s refused: %v", k.name, err)
			case want != 0 && (!errors.As(err, &refusal) || refusal.Length != want):
				return fmt.Errorf("%s: %v, want a subpart of %d", k.name, err, want)
			}
		}
		if valid != (want == 0) {
			return fmt.Errorf("utf8.Valid answers %v", valid)
		}
		return nil
	}
	for _, k := range check {
		err := k.of()
		if c.reason == "" {
			if err != nil {
				return fmt.Errorf("%s refused: %v", k.name, err)
			}
			continue
		}
		// The error is the type itself, and no other holds it.
		refusal, ok := err.(*units.SyntaxError)
		if !ok {
			return fmt.Errorf("%s: got %T %v, want a *SyntaxError for %s", k.name, err, err, c.reason)
		}
		if refusal.Reason.String() != c.reason || refusal.Index != c.index {
			return fmt.Errorf("%s: refused for %s at %d, want %s at %d", k.name, refusal.Reason, refusal.Index, c.reason, c.index)
		}
	}
	if valid != (c.reason == "") {
		return fmt.Errorf("utf8.Valid answers %v", valid)
	}
	if c.reason == "" {
		// The text that valid octets encode, with a byte order mark kept: Go's own conversion.
		points, err := readText(c.accepted)
		if err != nil {
			return err
		}
		if string(points) != c.text {
			return fmt.Errorf("the octets are %q, and the text accepted is %q", c.text, string(points))
		}
	}
	return nil
}

func askQuotation(c suiteCase, t text) error {
	want, err := readText(c.accepted)
	if err != nil {
		return err
	}
	for _, s := range t.strs {
		got := units.Quote(s)
		if c.format == "escape" {
			got = units.Escape(s)
		}
		if got != string(want) {
			return fmt.Errorf("%s of %q is %q, want %q", c.format, s, got, string(want))
		}
	}
	for _, b := range t.bytes {
		got := units.QuoteBytes(b)
		if c.format == "escape" {
			got = units.EscapeBytes(b)
		}
		if got != string(want) {
			return fmt.Errorf("%s of %q is %q, want %q", c.format, b, got, string(want))
		}
	}
	return nil
}

func askName(c suiteCase) error {
	cp, err := optionOf(c, "code_point")
	if err != nil {
		return err
	}
	got, err := units.CodePointName(rune(cp))
	if c.reason != "" {
		if err != units.ErrOutOfRange || !errors.Is(err, units.ErrOutOfRange) || got != "" {
			return fmt.Errorf("CodePointName(%d) is %q, %v, want OUT_OF_RANGE", cp, got, err)
		}
		return nil
	}
	want, err2 := readText(c.accepted)
	if err2 != nil {
		return err2
	}
	if err != nil || got != string(want) {
		return fmt.Errorf("CodePointName(%d) is %q, %v, want %q", cp, got, err, string(want))
	}
	return nil
}

func askIndex(c suiteCase, t text) error {
	option, err := optionOf(c, "index")
	if err != nil {
		return err
	}
	index := int(option)
	type read struct {
		name string
		of   func() (int, error)
	}
	var reads []read
	switch c.format {
	case "utf16-index-of-code-point":
		for _, s := range t.strs {
			reads = append(reads, read{"UTF16Index", func() (int, error) { return units.UTF16Index(s, index) }})
		}
	case "code-point-index-of-utf16":
		for _, s := range t.strs {
			reads = append(reads, read{"CodePointIndexOfUTF16", func() (int, error) { return units.CodePointIndexOfUTF16(s, index) }})
		}
	case "octet-index-of-code-point":
		for _, s := range t.strs {
			reads = append(reads, read{"ByteIndexInString", func() (int, error) { return units.ByteIndexInString(s, index) }})
		}
		for _, b := range t.bytes {
			reads = append(reads, read{"ByteIndex", func() (int, error) { return units.ByteIndex(b, index) }})
		}
	default:
		for _, s := range t.strs {
			reads = append(reads, read{"CodePointIndexInString", func() (int, error) { return units.CodePointIndexInString(s, index) }})
		}
		for _, b := range t.bytes {
			reads = append(reads, read{"CodePointIndex", func() (int, error) { return units.CodePointIndex(b, index) }})
		}
	}
	for _, r := range reads {
		got, err := r.of()
		if c.reason != "" {
			// The error is the one value, and no other wraps it.
			if err != units.ErrOutOfRange || got != 0 {
				return fmt.Errorf("%s(%d) is %d, %v, want OUT_OF_RANGE", r.name, index, got, err)
			}
			continue
		}
		want, err2 := intOf(c.accepted)
		if err2 != nil {
			return err2
		}
		if err != nil || got != want {
			return fmt.Errorf("%s(%d) is %d, %v, want %d", r.name, index, got, err, want)
		}
	}
	return nil
}

// The README of the hub counts what these constants count, so a moved pin that changes one and not
// the other is found: the cases of each family, their total, and those that each capability marks.
func checkAgainstReadme(t *testing.T, readme string) {
	t.Helper()
	families := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| \\[`([^`]+)`\\]\\([^)]+\\) \\| ([0-9,]+) \\|").
		FindAllStringSubmatch(readme, -1) {
		families[m[1]], _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	}
	if !maps.Equal(families, wantFamilies) {
		t.Errorf("the README's families:\n got %v\nwant %v", families, wantFamilies)
	}
	if m := regexp.MustCompile(`(?m)^\| Total \| ([0-9,]+) \|`).FindStringSubmatch(readme); m == nil ||
		strings.ReplaceAll(m[1], ",", "") != strconv.Itoa(wantCases) {
		t.Errorf("the README's total is %v, want %d", m, wantCases)
	}
	capabilities := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\| ([0-9,]+) \\|").FindAllStringSubmatch(readme, -1) {
		capabilities[m[1]], _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	}
	if !maps.Equal(capabilities, wantMarked) {
		t.Errorf("the README's capabilities:\n got %v\nwant %v", capabilities, wantMarked)
	}
}
