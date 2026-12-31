package gomacs

import (
	"strings"
	"testing"

	glisp "github.com/glycerine/zygomys/v9/zygo"
)

func TestLispInterpV9LoadsDefaultConfigAndRunsEditorForms(t *testing.T) {
	InitEditor()
	env := NewLispInterp(false)
	defer env.Close()

	if len(Global.messages) != 0 {
		t.Fatalf("default Lisp config produced errors on zygomys v9: %v", Global.messages)
	}
	if len(funcnames) == 0 {
		t.Fatal("LoadDefaultCommands registered no commands")
	}

	res, err := evalLispString(env, "(+ 20 22)")
	if err != nil {
		t.Fatalf("arithmetic eval failed: %v", err)
	}
	if n, ok := res.(*glisp.SexpInt); !ok || n.Val != 42 {
		t.Fatalf("(+ 20 22) = %#v, want SexpInt 42", res)
	}

	if _, err := evalLispString(env, "(settabstop 8) (setsofttab true)"); err != nil {
		t.Fatalf("settabstop/setsofttab failed: %v", err)
	}
	if Global.Tabsize != 8 || !Global.SoftTab {
		t.Fatalf("Global tab settings = tab:%d soft:%v", Global.Tabsize, Global.SoftTab)
	}
	res, err = evalLispString(env, "(gettabstr)")
	if err != nil {
		t.Fatalf("gettabstr failed: %v", err)
	}
	if s, ok := res.(*glisp.SexpStr); !ok || s.S != strings.Repeat(" ", 8) {
		t.Fatalf("(gettabstr) = %#v, want 8 spaces", res)
	}

	if _, err := evalLispString(env, `(emacsdefinecmd "test-v9-cmd" (fn [] (settabstop 6)))`); err != nil {
		t.Fatalf("emacsdefinecmd failed: %v", err)
	}
	cmd := funcnames[StrToCmdName("test-v9-cmd")]
	if cmd == nil {
		t.Fatal("emacsdefinecmd did not register command in funcnames")
	}
	Global.Tabsize = 4
	if err := cmd.Run(env); err != nil {
		t.Fatalf("defined Lisp command Run failed: %v", err)
	}
	if Global.Tabsize != 6 {
		t.Fatalf("Lisp command closure via env.Apply set Tabsize = %d, want 6", Global.Tabsize)
	}

	if _, err := evalLispString(env, `(addhook "v9-hook-mode" (fn [] (settabstop 12)))`); err != nil {
		t.Fatalf("addhook failed: %v", err)
	}
	hookMode := StrToCmdName("v9-hook-mode")
	ExecHooksForMode(env, hookMode)
	if Global.Tabsize != 12 {
		t.Fatalf("Lisp mode hook set Tabsize = %d, want 12", Global.Tabsize)
	}
	// nil interpreter environment skips Lisp hooks safely.
	ExecHooksForMode(nil, hookMode)

	// Global functions defined before Apply survive Clear() and remain callable.
	if res, err := evalLispString(env, "(+ 3 4)"); err != nil || res.(*glisp.SexpInt).Val != 7 {
		t.Fatalf("post-Apply eval = %v, %v, want 7", res, err)
	}

	if _, err := evalLispString(env, "(settabstop)"); err == nil {
		t.Fatal("(settabstop) without args did not return WrongNargs error")
	}
}
