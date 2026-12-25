package explorer

import "testing"

func TestNormalizeLetter(t *testing.T) {
	cases := map[string]string{
		"E":     "E",
		"e":     "E",
		"E:":    "E",
		"e:":    "E",
		`E:\`:   "E",
		`e:\`:   "E",
		`E:/`:   "E",
		"  f: ": "F",
		`"G:"`:  "G",
	}
	for in, want := range cases {
		got, err := NormalizeLetter(in)
		if err != nil {
			t.Errorf("NormalizeLetter(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("NormalizeLetter(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeLetterRejectsBadValues(t *testing.T) {
	for _, in := range []string{"", "   ", "EE", "1", "E:\\Windows", `\\server\share`, "C:/Windows"} {
		if _, err := NormalizeLetter(in); err == nil {
			t.Errorf("NormalizeLetter(%q) should fail", in)
		}
	}
}

func TestRootPath(t *testing.T) {
	got, err := RootPath("e:")
	if err != nil {
		t.Fatal(err)
	}
	if got != `E:\` {
		t.Fatalf("RootPath = %q, want %q", got, `E:\`)
	}
}
