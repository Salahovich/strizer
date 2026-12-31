package advise

import "testing"

func TestTextsOfAgentsAreShort(t *testing.T) {
	for _, one := range []struct {
		text  string
		words int
		want  string
	}{
		{"Setup files of version 1.2. Version 3 is installed. Nobody has opened them for a year or so.", 10, "Setup files of version 1.2. Version 3 is installed."},
		{"One sentence that is longer than it should be stays.", 3, "One sentence that is longer than it…"},
		{"No end", 5, "No end"},
		{"", 5, ""},
	} {
		if got := Brief(one.text, one.words); got != one.want {
			t.Errorf("%q became %q", one.text, got)
		}
	}
	if got := Last("I recommended 12 items. Copy the old backup first."); got != "Copy the old backup first." {
		t.Error(got)
	}
	if Last("") != "" {
		t.Error("something came from nothing")
	}
}
