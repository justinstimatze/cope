package scan

import "testing"

func TestBuriedHandoff(t *testing.T) {
	buried := "The fix is deployed. Please rerun `~/run-repo-move.sh` in your terminal.\n\nThe gate now charges each process for what it can bind.\n\nA gap I didn't fix: dlopen after a move.\n\nNothing is committed yet."
	if v := buriedHandoff(buried); len(v) != 1 || v[0].Matched != "~/run-repo-move.sh" {
		t.Errorf("buried inline command: got %+v", v)
	}
	fenced := "Run this:\n\n```\nsudo ./x.sh\n```\n\nIt rebuilds the base.\n\nThen it stages it.\n\nPaste the output."
	if v := buriedHandoff(fenced); len(v) != 1 {
		t.Errorf("buried fenced command: got %+v", v)
	}
	last := "The fix is deployed.\n\nThe gate changed.\n\nRun this in your terminal and paste the output:\n\n```\n~/run-repo-move.sh\n```"
	if v := buriedHandoff(last); len(v) != 0 {
		t.Errorf("command at the end flagged: %+v", v)
	}
	mine := "I ran `sudo ./build.sh` and it passed.\n\nThe digest matched.\n\nMore.\n\nDone."
	if v := buriedHandoff(mine); len(v) != 0 {
		t.Errorf("a command the writer ran flagged: %+v", v)
	}
}
