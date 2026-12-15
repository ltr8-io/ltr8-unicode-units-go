#!/usr/bin/env python3
"""Plants breaks in a copy of the library, one at a time, and names the tests that catch each.

  python3 -I scripts/plant-breaks.py          runs every break
  python3 -I scripts/plant-breaks.py 3 17     runs the breaks numbered so

Each break is one edit of one file, made in a copy of the working tree that is made afresh, with
the mtimes of the copy new, so that a build is never reused. The edit must apply exactly once, or
the run stops: a break that changes nothing is no break. A break that no test catches is reported
as such, and the run fails. The tests of the suite's reader are skipped, since they plant wrong
answers of their own (TestAPlanted*); the fetched suite is copied with the tree.

The edits are of text that is in the library now. They are the breaks that the tests were written
against: Table 3-7's maximal subparts, the reason, the index and the subpart length, the UTF-16
counts, each bound's early stop, the index conversions, the escape set and the lengths of its
digits, the quotation's 40 code points and dots, and the name function's range.
"""

import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

# (what is broken, file, text now, text planted)
BREAKS = [
    # Table 3-7.
    ("C0 and C1 begin a sequence", "scan.go", "case lead < 0xC2:", "case lead < 0xC0:"),
    ("E0 takes 80 as its second octet", "scan.go", "need, lo = 3, 0xA0", "need, lo = 3, 0x80"),
    ("ED takes A0 to BF as its second", "scan.go", "need, hi = 3, 0x9F", "need, hi = 3, 0xBF"),
    ("F0 takes 80 as its second octet", "scan.go", "need, lo = 4, 0x90", "need, lo = 4, 0x80"),
    ("F4 takes 90 to BF as its second", "scan.go", "need, hi = 4, 0x8F", "need, hi = 4, 0xBF"),
    ("F5 begins a sequence, and F4 has no narrower range", "scan.go", "case lead < 0xF4:",
     "case lead < 0xF6:"),
    ("a range excludes its lowest octet", "scan.go", "c < lo || c > hi", "c <= lo || c > hi"),
    ("a range excludes its highest octet", "scan.go", "c < lo || c > hi", "c < lo || c >= hi"),
    ("a third octet keeps the second's range", "scan.go", "lo, hi = 0x80, 0xBF // The third",
     "lo, hi = lo, hi // The third"),
    # The reason, the index and the length of the subpart.
    ("a bad continuation has a subpart of 1", "scan.go", "return k, InvalidContinuation",
     "return 1, InvalidContinuation"),
    ("a truncation has a subpart of 1", "scan.go", "return k, Truncated", "return 1, Truncated"),
    ("a bad start is a bad continuation", "scan.go", "return 1, InvalidStart\n\tcase lead < 0xE0",
     "return 1, InvalidContinuation\n\tcase lead < 0xE0"),
    ("a truncation is a bad continuation", "scan.go", "return k, Truncated",
     "return k, InvalidContinuation"),
    ("Check names the octet after the fault", "scan.go", "Index: i, Length: w}",
     "Index: i + 1, Length: w}"),
    ("Check names a length of 1", "scan.go", "Index: i, Length: w}", "Index: i, Length: 1}"),
    ("the name of TRUNCATED is cut", "errors.go", 'return "TRUNCATED"', 'return "TRUNCATE"'),
    ("a reason is spelt with a space", "errors.go", 'return "INVALID_START"', 'return "INVALID START"'),
    ("the message says another thing", "errors.go", "units: octets are not UTF-8: ", "units: not UTF-8: "),
    ("a refusal answers another value than ErrOutOfRange", "index.go",
     "func UTF16Index(s string, cp int) (int, error) {\n\tif cp < 0 {\n\t\treturn 0, ErrOutOfRange",
     "func UTF16Index(s string, cp int) (int, error) {\n\tif cp < 0 {\n\t\treturn 0, rangeError(\"units: OUT_OF_RANGE \")"),
    ("ErrOutOfRange has another message", "errors.go", 'const ErrOutOfRange = rangeError("units: OUT_OF_RANGE")',
     'const ErrOutOfRange = rangeError("units: out of range")'),
    # A refusal holds nothing of the input, and has no cause.
    ("a message holds the octets refused", "errors.go", 'strconv.Itoa(e.Length)\n}',
     'strconv.Itoa(e.Length) + " " + plantOctets\n}',
     ("scan.go", "return &SyntaxError{Reason: reason, Index: i, Length: w}",
      "plantOctets = string(s[i : i+w])\n\t\t\treturn &SyntaxError{Reason: reason, Index: i, Length: w}"),
     ("scan.go", "type octets interface", "var plantOctets string\n\ntype octets interface")),
    ("a message holds the octets refused, in hex", "errors.go", 'strconv.Itoa(e.Length)\n}',
     'strconv.Itoa(e.Length) + " " + strconv.FormatInt(int64(plantOctets[0]), 16)\n}',
     ("scan.go", "return &SyntaxError{Reason: reason, Index: i, Length: w}",
      "plantOctets = string(s[i : i+w])\n\t\t\treturn &SyntaxError{Reason: reason, Index: i, Length: w}"),
     ("scan.go", "type octets interface", "var plantOctets string\n\ntype octets interface")),
    ("a message holds a character beyond ASCII", "errors.go", "units: octets are not UTF-8: ",
     "units: octets are not UTF-8 \u2014 "),
    ("a SyntaxError holds the octets refused", "errors.go", "Length int\n}", "Length int\n\t// Text is planted.\n\tText string\n}",
     ("scan.go", "return &SyntaxError{Reason: reason, Index: i, Length: w}",
      "return &SyntaxError{Reason: reason, Index: i, Length: w, Text: string(s[i : i+w])}")),
    ("a SyntaxError has a cause", "errors.go", "// rangeError is the type of ErrOutOfRange",
     "func (e *SyntaxError) Unwrap() error { return rangeError(\"cause\") }\n\n// rangeError is the type of ErrOutOfRange"),
    ("an out of range index wraps the text", "index.go",
     "func UTF16Index(s string, cp int) (int, error) {\n\tif cp < 0 {\n\t\treturn 0, ErrOutOfRange",
     "func UTF16Index(s string, cp int) (int, error) {\n\tif cp < 0 {\n\t\treturn 0, fmt.Errorf(\"%w: %q\", ErrOutOfRange, s)",
     ("index.go", "package units\n", "package units\n\nimport \"fmt\"\n")),
    ("an out of range octet index wraps ErrOutOfRange", "index.go",
     "func ByteIndexInString(s string, cp int) (int, error) { return byteIndex(s, cp) }",
     "func ByteIndexInString(s string, cp int) (int, error) {\n\ti, err := byteIndex(s, cp)\n\tif err != nil {\n\t\terr = fmt.Errorf(\"%w\", err)\n\t}\n\treturn i, err\n}",
     ("index.go", "package units\n", "package units\n\nimport \"fmt\"\n")),
    ("CodePointName refuses with a message of its own", "quote.go", "if codePoint < 0 || codePoint > 0x10FFFF {\n\t\treturn \"\", ErrOutOfRange",
     "if codePoint < 0 || codePoint > 0x10FFFF {\n\t\treturn \"\", rangeError(\"units: OUT_OF_RANGE: \" + string(codePoint))"),
    # Decoding a code point, for the escape and the quotation.
    ("a code point of three octets is read with 6 bits", "scan.go", "rune(s[i]&0x0F)<<12",
     "rune(s[i]&0x3F)<<12"),
    ("a subpart is written as a question mark", "scan.go", "return replacement, n", "return '?', n"),
    # An octet that begins no sequence is read alone, and the host's path agrees with the scan.
    ("a bad start reads the octet after it", "scan.go", "return 1, InvalidStart\n\tcase lead < 0xE0:",
     "if i+1 < len(s) {\n\t\t\tplantSink = s[i+1]\n\t\t}\n\t\treturn 1, InvalidStart\n\tcase lead < 0xE0:",
     ("scan.go", "type octets interface", "var plantSink byte\n\ntype octets interface")),
    ("the tally counts a continuation by one bit", "scan.go", "x & ^(x << 1) & high", "x & high"),
    ("the tally counts a lead of four by three bits", "scan.go", "x & (x << 1) & (x << 2) & (x << 3) & high",
     "x & (x << 1) & (x << 2) & high"),
    ("the tally's tail counts no continuation", "scan.go", "if c&0xC0 == 0x80 {", "if c&0xC0 == 0xC0 {"),
    ("the tally's tail counts no lead of four", "scan.go", "if c >= 0xF0 {", "if c > 0xF4 {"),
    ("the units of UTF-8 forget the leads of four", "scan.go", "return len(s) - continuations + fours",
     "return len(s) - continuations + 0*fours"),
    ("CodePoints counts a refused text as the host does", "count.go",
     "\t\treturn wellFormedCount(b)\n\t}\n\treturn count(b)", "\t\treturn wellFormedCount(b)\n\t}\n\treturn utf8.RuneCount(b)"),
    ("UTF16Len of a string counts a refused text as the host does", "count.go",
     "\treturn utf16Length(s)\n}", "\treturn utf8.RuneCountInString(s)\n}"),
    ("Check passes what the host does not", "count.go", "\tif utf8.Valid(b) {\n\t\treturn nil\n\t}",
     "\tif utf8.Valid(b) || len(b) > 8 && b[8] == 0xFF {\n\t\treturn nil\n\t}"),
    ("Check reads the whole of a refused text first", "count.go",
     "\tif utf8.Valid(b) {\n\t\treturn nil\n\t}\n\treturn check(b)",
     "\tif utf8.Valid(b) || count(b) < 0 {\n\t\treturn nil\n\t}\n\treturn check(b)"),
    ("CheckString reads the whole of a refused text first", "count.go",
     "\tif utf8.ValidString(s) {\n\t\treturn nil\n\t}\n\treturn check(s)",
     "\tif utf8.ValidString(s) || utf8.RuneCountInString(s) < 0 {\n\t\treturn nil\n\t}\n\treturn check(s)"),
    ("the answer's buffer is grown an eighth past it", "quote.go", "out.Grow(size)", "out.Grow(size + size/8 + 1)"),
    # The UTF-16 counts.
    ("a sequence of four octets is one unit", "scan.go", "\t\treturn 2\n", "\t\treturn 1\n"),
    ("UTF16Len counts one for each code point", "scan.go", "n += units16(w, reason)",
     "n += min(units16(w, reason), 1)"),
    ("UTF16Index counts one for each code point", "index.go", "units += units16(w, reason)",
     "units += min(units16(w, reason), 1)"),
    ("an index of units inside a pair rounds up", "index.go", "if i < units+u {", "if i <= units+u {"),
    # The bounds, and where each stops.
    ("longer: the length does not settle a long text", "scan.go", "case (n+3)/4 > max:", "case false:"),
    ("longer: the length does not settle a short text", "scan.go", "case n <= max:", "case false:"),
    ("longer: a quarter of the length is not rounded up", "scan.go", "case (n+3)/4 > max:",
     "case n/4 > max:"),
    ("longer: stops one code point late", "scan.go", "if seen > max {", "if seen > max+1 {"),
    ("longer: a limit below 0 is not longer", "scan.go", "case max < 0:\n\t\treturn true",
     "case max < 0:\n\t\treturn false"),
    ("shorter: the length does not settle a short text", "scan.go", "case n < min:", "case false:"),
    ("shorter: the length does not settle a long text", "scan.go", "case (n+3)/4 >= min:", "case false:"),
    ("shorter: stops one code point late", "scan.go", "seen == min {", "seen == min+1 {"),
    ("shorter: a limit of 0 is shorter", "scan.go", "case min <= 0:\n\t\treturn false",
     "case min <= 0:\n\t\treturn true"),
    # The index conversions.
    ("an octet index rounds up", "index.go", "if i < pos+w {", "if i <= pos+w {"),
    ("an octet index may pass the end", "index.go", "if i < 0 || i > len(s) {",
     "if i < 0 || i > len(s)+1 {"),
    ("a code-point index of -1 is the first", "index.go", "if cp < 0 {\n\t\treturn 0, ErrOutOfRange\n\t}\n\tunits",
     "if cp < -1 {\n\t\treturn 0, ErrOutOfRange\n\t}\n\tunits"),
    ("the end of the octets is not an index", "index.go", "\tfor seen := 0; seen < cp; seen++ {\n\t\tif i >= len(s) {",
     "\tfor seen := 0; seen < cp; seen++ {\n\t\tif i+1 >= len(s) {"),
    # The escape set, and the digits of an escape.
    ("the tags range loses its last code point", "escaped.go", "{0xE0000, 0xE0FFF}", "{0xE0000, 0xE0FFE}"),
    ("the format characters lose one", "escaped.go", "{0x2060, 0x206F}", "{0x2060, 0x206E}"),
    ("DEL is written as itself", "quote.go", " || r == 0x7F", ""),
    ("a double quote is written as itself", "quote.go", "r == '\"' || ", ""),
    ("a beyond-BMP escape is sized one too long", "quote.go", "\t}\n\treturn 9\n", "\t}\n\treturn 10\n"),
    ("a beyond-BMP escape has a leading zero", "quote.go", "for shift := 16; shift >= 0",
     "for shift := 20; shift >= 0"),
    ("an escape is written in lower-case digits", "quote.go", 'const upperHex = "0123456789ABCDEF"',
     'const upperHex = "0123456789abcdef"'),
    ("an escape has three digits", "quote.go", "for shift := 12; shift >= 0", "for shift := 8; shift >= 0"),
    ("a beyond-BMP escape has no braces", "quote.go", "out.WriteString(`\\u{`)", "out.WriteString(`\\u`)"),
    # The quotation: its 40 code points and its dots.
    ("a quotation keeps 41 code points", "quote.go", "const quoted = 40", "const quoted = 41"),
    ("a quotation keeps 39 code points", "quote.go", "const quoted = 40", "const quoted = 39"),
    ("the dots are two", "quote.go", 'out.WriteString("...")', 'out.WriteString("..")'),
    ("the dots are not counted in the size", "quote.go", "size += 3", "size += 2"),
    ("dots follow exactly 40 code points", "quote.go", "if n == limit {", "if n >= limit-1 {"),
    ("an escape is sized one short for each code point", "quote.go", "size += utf8.RuneLen(r)",
     "size += utf8.RuneLen(r) - 1"),
    ("an escape stops at 40 code points", "quote.go", "func Escape(s string) string { return write(s, -1, false) }",
     "func Escape(s string) string { return write(s, quoted, false) }"),
    # The name of a code point.
    ("U+10FFFF is no code point", "quote.go", "codePoint > 0x10FFFF", "codePoint >= 0x10FFFF"),
    ("-1 is a code point", "quote.go", "codePoint < 0 ||", "codePoint < -1 ||"),
    ("a name has three digits at least", "quote.go", "len(digits)-n < 4", "len(digits)-n < 3"),
    ("a name has lower-case digits", "quote.go", "digits[n] = upperHex[v&0xF]",
     "digits[n] = \"0123456789abcdef\"[v&0xF]"),
    # What a refusal holds, in forms that a list of words does not see.
    ("a message holds the first octet in decimal", "errors.go", 'strconv.Itoa(e.Length)\n}',
     'strconv.Itoa(e.Length) + " " + strconv.Itoa(int(plantOctets[0]))\n}',
     ("scan.go", "return &SyntaxError{Reason: reason, Index: i, Length: w}",
      "plantOctets = string(s[i : i+w])\n\t\t\treturn &SyntaxError{Reason: reason, Index: i, Length: w}"),
     ("scan.go", "type octets interface", "var plantOctets string\n\ntype octets interface")),
    ("a message holds the first octet in octal", "errors.go", 'strconv.Itoa(e.Length)\n}',
     'strconv.Itoa(e.Length) + " \\\\" + strconv.FormatInt(int64(plantOctets[0]), 8)\n}',
     ("scan.go", "return &SyntaxError{Reason: reason, Index: i, Length: w}",
      "plantOctets = string(s[i : i+w])\n\t\t\treturn &SyntaxError{Reason: reason, Index: i, Length: w}"),
     ("scan.go", "type octets interface", "var plantOctets string\n\ntype octets interface")),
    ("a message holds the ASCII character beside the fault", "errors.go", 'strconv.Itoa(e.Length)\n}',
     'strconv.Itoa(e.Length) + " " + plantOctets\n}',
     ("scan.go", "return &SyntaxError{Reason: reason, Index: i, Length: w}",
      "plantOctets = \"?\"\n\t\t\tif i > 0 {\n\t\t\t\tplantOctets = string(s[i-1 : i])\n\t\t\t} else if i+w < len(s) {\n\t\t\t\tplantOctets = string(s[i+w : i+w+1])\n\t\t\t}\n\t\t\treturn &SyntaxError{Reason: reason, Index: i, Length: w}"),
     ("scan.go", "type octets interface", "var plantOctets string\n\ntype octets interface")),
    ("an exported method returns an error", "errors.go", "// rangeError is the type of ErrOutOfRange",
     "// Err is planted.\nfunc (r Reason) Err() error { return ErrOutOfRange }\n\n// rangeError is the type of ErrOutOfRange"),
    ("an exported function returns a type of its own that is an error", "errors.go",
     "// rangeError is the type of ErrOutOfRange",
     "// Planted is planted.\nfunc Planted() *SyntaxError { return nil }\n\n// rangeError is the type of ErrOutOfRange"),
    ("an exported variable holds a function that returns an error", "errors.go",
     "// rangeError is the type of ErrOutOfRange",
     "// Planted is planted.\nvar Planted = func() error { return ErrOutOfRange }\n\n// rangeError is the type of ErrOutOfRange"),
]


def run(number: int, name: str, path: str, old: str, new: str, *more) -> tuple[bool, list[str]]:
    with tempfile.TemporaryDirectory(prefix="units-go-plant-") as tmp:
        copy = Path(tmp) / "tree"
        # No -p: the copy's files have the time of the copy.
        # The repository's own .git is left out, and the fetched suite's is kept: a test holds it
        # to its pin.
        shutil.copytree(
            ROOT, copy, copy_function=shutil.copy,
            ignore=lambda directory, names: [".git"] if Path(directory) == ROOT else [],
        )
        target = copy / path
        text = target.read_text()
        if text.count(old) != 1:
            raise SystemExit(f"break {number} ({name}): {old!r} appears {text.count(old)} times in {path}")
        target.write_text(text.replace(old, new))
        # A break that needs a second edit, as a variable that its first one writes.
        for other, before, after in more:
            extra = (copy / other).read_text()
            if extra.count(before) != 1:
                raise SystemExit(f"break {number} ({name}): {before!r} appears {extra.count(before)} times")
            (copy / other).write_text(extra.replace(before, after))
        done = subprocess.run(
            ["go", "test", "-count=1", "-timeout", "300s", "-skip", "Planted|Missing", "."],
            cwd=copy, capture_output=True, text=True,
        )
        output = done.stdout + done.stderr
        caught = sorted(set(re.findall(r"^--- FAIL: (Test\w+)", output, re.M)))
        if "[build failed]" in output:
            caught.append("(does not build)")
        if re.search(r"^panic: ", output, re.M):
            caught.append("(a panic)")
        return done.returncode != 0, caught


def main() -> None:
    wanted = {int(arg) for arg in sys.argv[1:]}
    missed = 0
    for number, (name, path, old, new, *more) in enumerate(BREAKS, 1):
        if wanted and number not in wanted:
            continue
        failed, caught = run(number, name, path, old, new, *more)
        names = [c.removeprefix("Test") for c in caught]
        shown = ", ".join(names[:3]) + (f" and {len(names) - 3} more" if len(names) > 3 else "")
        print(f"{number:3} {name}: {shown or 'NOT CAUGHT'}", flush=True)
        if not failed:
            missed += 1
    if missed:
        raise SystemExit(f"{missed} breaks were not caught")


if __name__ == "__main__":
    main()
