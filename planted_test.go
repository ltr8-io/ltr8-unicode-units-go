package units_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// plantedHub makes a copy of the hub's cases, edits it, and judges it as the suite is judged: by
// judgeHub, which is the function that runs the suite.
func plantedHub(t *testing.T, edit func(dir string)) *result {
	t.Helper()
	src := filepath.Join(hubDirectory(t, "ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS"), "conformance", "cases")
	hub := t.TempDir()
	dir := filepath.Join(hub, "conformance", "cases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit(dir)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatalf("the planted suite is not read: %v", err)
	}
	return res
}

// inCase replaces the first old of the line of the case id with replacement. It fails where the
// case or the old text is not there, so that a plant that changes nothing is no plant.
func inCase(t *testing.T, dir, id, old, replacement string) {
	t.Helper()
	family, _, _ := strings.Cut(id, ".")
	path := filepath.Join(dir, family+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	found := false
	for i, line := range lines {
		if !strings.HasPrefix(line, `{"id": "`+id+`", `) {
			continue
		}
		if !strings.Contains(line, old) || old == replacement {
			t.Fatalf("%s holds no %q to change to %q: %s", id, old, replacement, line)
		}
		lines[i] = strings.Replace(line, old, replacement, 1)
		found = true
	}
	if !found {
		t.Fatalf("no case %s", id)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// caseOf is the id of the first case of the format, in the files' order, whose line holds has.
func caseOf(t *testing.T, format, has string) string {
	t.Helper()
	dir := filepath.Join(hubDirectory(t, "ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS"), "conformance", "cases")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(raw)) {
			if strings.Contains(line, `"format": "`+format+`"`) && strings.Contains(line, has) &&
				!strings.Contains(line, `"input": [`) {
				return regexp.MustCompile(`^\{"id": "([^"]+)"`).FindStringSubmatch(line)[1]
			}
		}
	}
	t.Fatalf("no case of %s holds %q", format, has)
	return ""
}

type plant struct{ name, format, old, replacement string }

// A reader that passed a wrong answer would hold the library to nothing. Each plant is a wrong
// answer in a copy of the cases, in a case that nothing else would refuse, and each member that a
// case can state has one: the format, the options, the input, the octets, the reason, the index,
// the verdict, the integer accepted, the boolean, the text. The reader is judgeHub, as it is for
// the suite, and it must fail the very case, and read the copy without a fault.
func TestAPlantedWrongAnswerFailsTheReader(t *testing.T) {
	control := plantedHub(t, func(string) {})
	if len(control.failures) != 0 || len(control.faults) != 0 || len(countsFault(control)) != 0 {
		t.Fatalf("the copy fails before anything is planted: %v %v %v", control.failures, control.faults,
			countsFault(control))
	}
	for _, p := range []plant{
		{"a count, one more", "code-points", `"accepted": 3}`, `"accepted": 4}`},
		{"a count, one fewer", "code-points", `"accepted": 3}`, `"accepted": 2}`},
		{"a count of octets", "code-points", `"octets": "`, `"octets": "00`},
		{"a count of units, one more", "utf16-units", `"accepted": 3}`, `"accepted": 4}`},
		{"a count of units of octets", "utf16-units", `"octets": "`, `"octets": "00`},
		{"a count of octets of UTF-8", "utf8-octets", `"accepted": 4}`, `"accepted": 5}`},
		{"a verdict, longer", "code-points-more-than", `"accepted": true`, `"accepted": false`},
		{"a verdict, not longer", "code-points-more-than", `"accepted": false`, `"accepted": true`},
		{"a verdict, shorter", "code-points-fewer-than", `"accepted": true`, `"accepted": false`},
		{"a verdict, not shorter", "code-points-fewer-than", `"accepted": false`, `"accepted": true`},
		{"a verdict of octets, longer", "utf8-octets-more-than", `"accepted": true`, `"accepted": false`},
		{"a verdict of octets, shorter", "utf8-octets-fewer-than", `"accepted": false`, `"accepted": true`},
		{"a limit of a bound, one more", "code-points-more-than", `"max": 1}, "input": "ab"`, `"max": 2}, "input": "ab"`},
		{"a limit of a negative bound", "utf8-octets-fewer-than", `"min": -1`, `"min": 1`},
		{"a reason", "utf8-text", `"reason": "INVALID_START"`, `"reason": "TRUNCATED"`},
		{"a reason, continuation", "utf8-text", `"reason": "INVALID_CONTINUATION"`, `"reason": "INVALID_START"`},
		{"a reason, truncated", "utf8-text", `"reason": "TRUNCATED"`, `"reason": "INVALID_CONTINUATION"`},
		{"an index of a refusal", "utf8-text", `"index": 1}`, `"index": 2}`},
		{"an index of a refusal at 0", "utf8-text", `"index": 0}`, `"index": 1}`},
		{"an index of a refusal after wide characters", "utf8-text", `"index": 5}`, `"index": 4}`},
		{"a refusal accepted", "utf8-text", `"refused": {"reason": "INVALID_START", "index": 1}`, `"accepted": "a"`},
		{"a refusal of octets that are UTF-8", "utf8-text", `"accepted": "a"`,
			`"refused": {"reason": "INVALID_START", "index": 0}`},
		{"a subpart, one more", "utf8-maximal-subpart", `"accepted": 2}`, `"accepted": 3}`},
		{"a subpart that is none", "utf8-maximal-subpart", `"accepted": 0}`, `"accepted": 1}`},
		{"a quotation", "quotation", `"accepted": "\"\\u0000\""`, `"accepted": "\"\\u0001\""`},
		{"a quotation, the dots", "quotation", `...\"`, `..\"`},
		{"an escape, a digit", "escape", `"accepted": "\\u001F"`, `"accepted": "\\u001f"`},
		{"an escape, beyond U+FFFF", "escape", `\\u{`, `\\u{0`},
		{"a name", "code-point-name", `"accepted": "U+0041"`, `"accepted": "U+041"`},
		{"a code point of a name", "code-point-name", `"code_point": 65`, `"code_point": 66`},
		{"a name refused", "code-point-name", `"refused": {"reason": "OUT_OF_RANGE"}`, `"accepted": "U+0000"`},
		{"an index of a conversion, one more", "utf16-index-of-code-point", `{"index": 1}, "input": "index"`,
			`{"index": 2}, "input": "index"`},
		{"an answer of a conversion", "utf16-index-of-code-point", `"accepted": 1}`, `"accepted": 2}`},
		{"an answer of the octet conversion", "octet-index-of-code-point", `"accepted": 1}`, `"accepted": 2}`},
		{"an answer of the code point of an octet", "code-point-index-of-octet", `"accepted": 1}`, `"accepted": 2}`},
		{"an answer of the code point of a unit", "code-point-index-of-utf16", `"accepted": 1}`, `"accepted": 2}`},
		{"a conversion refused", "octet-index-of-code-point", `"refused": {"reason": "OUT_OF_RANGE"}`, `"accepted": 0`},
		{"a conversion accepted", "code-point-index-of-octet", `"accepted": 1}`,
			`"refused": {"reason": "OUT_OF_RANGE"}}`},
		{"a format", "code-points", `"format": "code-points", "input": "\u00e9"`,
			`"format": "utf8-octets", "input": "\u00e9"`},
	} {
		t.Run("failure/"+p.name, func(t *testing.T) {
			id := ""
			res := plantedHub(t, func(dir string) {
				id = caseOf(t, p.format, p.old)
				inCase(t, dir, id, p.old, p.replacement)
			})
			if len(res.faults) != 0 {
				t.Errorf("the plant is a fault of the suite and no wrong answer: %v", res.faults)
			}
			if !slices.ContainsFunc(res.failures, func(f string) bool { return strings.HasPrefix(f, id+": ") }) {
				t.Errorf("the reader passed a wrong answer of %s; failures %v", id, res.failures)
			}
			if len(res.failures) != 1 {
				t.Errorf("%d cases failed, want the one: %v", len(res.failures), res.failures)
			}
		})
	}
}

func rewrite(t *testing.T, path, old, replacement string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s holds no %q", path, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, replacement, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

const backslash = "\x5c"

// A fault in a case, as the contract lists them, fails the reader as a fault of the suite and not
// as a case that was judged.
func TestAPlantedFaultOfACaseFailsTheReader(t *testing.T) {
	for _, p := range []plant{
		{"a byte past ASCII", "code-points", `"input": "`, "\"input\": \"\xc3\xa9"},
		{"a null", "code-points", `"accepted": 3}`, `"accepted": null}`},
		{"a key the contract does not name", "code-points", `"accepted"`, `"planted": 1, "accepted"`},
		{"a key of another case", "code-points", `"accepted"`, `"Accepted"`},
		{"a format the hub does not list", "code-points", `"format": "code-points"`, `"format": "code-points-all"`},
		{"an id of another family", "code-points", `{"id": "`, `{"id": "x`},
		{"an id not of the form", "code-points", `.code-points.`, `.Code-Points.`},
		{"an index outside the text", "utf8-text", `"index": 1}`, `"index": 99}`},
		{"an index below 0", "utf8-text", `"index": 1}`, `"index": -1}`},
		{"an index that is no integer", "utf8-text", `"index": 1}`, `"index": 1.0}`},
		{"an index past 2^53 - 1", "utf8-text", `"index": 1}`, `"index": 9007199254740992}`},
		{"an index with an exponent", "utf8-text", `"index": 1}`, `"index": 1e0}`},
		{"a reason the hub does not list", "utf8-text", `"reason": "INVALID_START"`, `"reason": "END"`},
		{"a reason that the format does not list", "utf8-text", `"reason": "INVALID_START"`, `"reason": "OUT_OF_RANGE"`},
		{"a refusal of a text with no index", "utf8-text", `, "index": 1}`, `}`},
		{"a refusal with an index where the format has none", "utf16-index-of-code-point",
			`"refused": {"reason": "OUT_OF_RANGE"}`, `"refused": {"reason": "OUT_OF_RANGE", "index": 0}`},
		{"an option the hub does not list", "code-points-more-than", `"max": `, `"limit": `},
		{"an option that is no integer", "code-points-more-than", `"max": 1}`, `"max": 1.5}`},
		{"a constraint no option sets", "code-points-more-than", `"accepted": true`, `"refused": {"constraint": "max"}`},
		{"a refusal that is two", "utf8-text", `"refused": {"reason": "INVALID_START", "index": 1}`,
			`"refused": {"reason": "INVALID_START", "index": 1, "constraint": "max"}`},
		{"a refusal of nothing", "utf8-text", `"refused": {"reason": "INVALID_START", "index": 1}`, `"refused": {}`},
		{"options refused beside a text", "code-points-more-than", `"accepted": true`, `"refused": {"options": true}`},
		{"an array that holds no lone surrogate", "code-points", `"input": "a"`, `"input": [97]`},
		{"a string that holds a lone surrogate", "code-points", `"input": "a"`, `"input": "a` + backslash + `ud800"`},
		{"a code point past U+10FFFF", "code-points", `"input": "a"`, `"input": [1114112, 55296]`},
		{"octets that are not lower-case base16", "utf8-text", `"octets": "41ff"`, `"octets": "41FF"`},
		{"octets that are no base16", "utf8-text", `"octets": "41ff"`, `"octets": "41f"`},
		{"two of input and octets", "utf8-text", `"octets"`, `"input": "a", "octets"`},
		{"two of refused and accepted", "utf8-text", `"refused"`, `"accepted": "a", "refused"`},
		{"a written where the format writes nothing", "code-points", `"accepted": 3}`, `"accepted": 3, "written": "a"}`},
		{"no id", "code-points", `{"id": `, `{"i": `},
		{"no format", "code-points", `"format": "code-points", `, ``},
		{"an id twice", "code-points", `.1", "format": "code-points"`, `.1", "format": "code-points"`},
	} {
		if p.old == p.replacement {
			continue
		}
		t.Run("fault/"+p.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) {
				id := caseOf(t, p.format, p.old)
				inCase(t, dir, id, p.old, p.replacement)
			})
			if len(res.faults) == 0 {
				t.Errorf("the reader passed a fault of the suite; failures %v", res.failures)
			}
		})
	}
}

// A fault of the directory or the file as a whole, and a suite that is not the one that was pinned.
func TestAPlantedFaultOfTheSuiteFailsTheReader(t *testing.T) {
	cases := func(dir string) string { return filepath.Join(dir, "lengths.json") }
	for name, edit := range map[string]func(t *testing.T, dir string){
		"a family that is not the file's": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `{"family": "lengths"`, `{"family": "lenghts"`)
		},
		"a key of the file that the contract does not name": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `{"family": "lengths"`, `{"planted": 1, "family": "lengths"`)
		},
		"a file that lacks its cases": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `"cases"`, `"kases"`)
		},
		"a directory whose name ends in .json": func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "planted.json"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"a link whose name ends in .json": func(t *testing.T, dir string) {
			if err := os.Symlink("lengths.json", filepath.Join(dir, "planted.json")); err != nil {
				t.Fatal(err) // A skip is not seen in the log.
			}
		},
		"a byte order mark": func(t *testing.T, dir string) {
			raw, err := os.ReadFile(cases(dir))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(cases(dir), append([]byte("\xef\xbb\xbf"), raw...), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"a version of the case format that is not read": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "version 2 of the case format.", "version 3 of the case format.")
		},
		"a README that states no version": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "The cases are written to version 2", "The cases are written for 2")
		},
	} {
		t.Run(name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { edit(t, dir) })
			if len(res.faults) == 0 {
				t.Errorf("the reader passed a fault of the suite")
			}
		})
	}
	t.Run("count/a file of no case", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw := `{"family": "planted", "about": "Nothing.", "cases": [` + "\n]}\n"
			if err := os.WriteFile(filepath.Join(dir, "planted.json"), []byte(raw), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(res.faults) != 0 || len(countsFault(res)) == 0 {
			t.Errorf("a file of no case: faults %v, counts %v", res.faults, countsFault(res))
		}
	})
	t.Run("count/a file gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			if err := os.Remove(filepath.Join(dir, "lengths.json")); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite without a family passed")
		}
	})
	t.Run("count/the last case gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			path := filepath.Join(dir, "table-3-7.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(raw), "\n")
			last := len(lines) - 3 // Before the closing "]}" and the line feed.
			lines[last-1] = strings.TrimSuffix(lines[last-1], ",")
			lines = slices.Delete(lines, last, last+1)
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(res.faults) != 0 || len(countsFault(res)) == 0 {
			t.Errorf("a suite with its last case gone: faults %v, counts %v", res.faults, countsFault(res))
		}
	})
	t.Run("count/a case that a declaration marks gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			path := filepath.Join(dir, "steps.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(raw), "\n")
			lines = slices.Delete(lines, 2, 3)
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite with a case that a declaration marks gone passed")
		}
	})
}

// A suite that is not there is a failure and not a pass, and a failure and not a skip.
func TestAMissingSuiteFails(t *testing.T) {
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, "conformance", "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if res, err := judgeHub(empty); err == nil && len(res.faults) == 0 {
		t.Error("a suite with no README passed")
	}
	readme := "The cases are written to version 2 of the case format.\n"
	if err := os.WriteFile(filepath.Join(empty, "conformance", "cases", "README.md"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := judgeHub(empty)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.faults) == 0 || len(countsFault(res)) == 0 {
		t.Error("a suite of no case passed")
	}
	// A directory with no checkout is an error, which hubDirectory fails the test with, and does
	// not skip it for.
	t.Setenv("LTR8_HUB_UNICODE_UNITS", "")
	t.Chdir(t.TempDir())
	if dir, err := findHub("ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS"); err == nil || dir != "" ||
		!strings.Contains(err.Error(), "fetch-references.sh fetches it") {
		t.Errorf("a suite that is not fetched is %q, %v", dir, err)
	}
	var seen recorder
	if got := hubDirectory(&seen, "ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS"); got != "" || seen.failed != 1 ||
		seen.skipped != 0 {
		t.Errorf("hubDirectory gives %q, fails %d times and skips %d, want none, once and never",
			got, seen.failed, seen.skipped)
	}
	t.Setenv("LTR8_HUB_UNICODE_UNITS", empty)
	if dir, err := findHub("ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS"); err != nil || dir != empty {
		t.Errorf("a named checkout is %q, %v", dir, err)
	}
}

// recorder is a failer that keeps what it is told, so that a test can see that hubDirectory fails
// and does not skip.
type recorder struct{ failed, skipped int }

func (*recorder) Helper()        {}
func (r *recorder) Fatal(...any) { r.failed++ }
func (r *recorder) Skip(...any)  { r.skipped++ }

// The suite is the commit that the script pins, unless a directory is named to try a change to the
// suite before it is pinned.
func TestTheSuiteIsAtItsPin(t *testing.T) {
	if os.Getenv("LTR8_HUB_UNICODE_UNITS") != "" {
		t.Log("another checkout of the hub is named, which the pin does not hold")
		return
	}
	script, err := os.ReadFile(filepath.Join("scripts", "fetch-references.sh"))
	if err != nil {
		t.Fatal(err)
	}
	pin := regexp.MustCompile(`(?m)^HUB_PIN="([0-9a-f]{40})"$`).FindSubmatch(script)
	if pin == nil {
		t.Fatal("the script pins no commit by its full SHA")
	}
	dir := hubDirectory(t, "ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS")
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("the suite is no checkout of the hub: %v", err)
	}
	if got := strings.TrimSpace(string(head)); got != string(pin[1]) {
		t.Errorf("the suite is at %s, and the script pins %s", got, pin[1])
	}
}
