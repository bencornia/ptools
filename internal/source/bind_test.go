package source

import (
	"testing"
)

// bindProject declares Server, and AbstractServer to stand in for it, and
// tests that run one or the other through each kind of module expression.
var bindProject = map[string]string{
	"Machines.p": `machine Server { start state S {} }
machine AbstractServer { start state S {} }
machine Client { start state S {} }
spec Safe observes eX { start state S {} }
event eX;
`,
	"Modules.p": `module Real = { Server, Client };
module Abstract = { AbstractServer -> Server };
module Loop = (union Loop, { Client });
`,
	"Tests.p": `test tcReal [main=Client]: assert Safe in (union Real, { Client });
test tcAbstract [main=Client]: assert Safe in (union { Client }, Abstract);
test tcCompose [main=Client]: main Client in (compose { Client }, hidei Server in Abstract);
test tcRenamed [main=Client]: rename Front to Server in { AbstractServer -> Front };
test param (n in [2, 3]) tcParam [main=Client]: hidee eX in Abstract;
test tcLoop [main=Client]: Loop;
test tcRefines [main=Client]: Abstract refines Real;
`,
}

func TestBind(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, bindProject)
	x, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()

	for _, c := range []struct {
		test, server string
	}{
		{"", "Server"},
		{"tcUnknown", "Server"},
		{"tcReal", "Server"},
		{"tcAbstract", "AbstractServer"},
		{"tcCompose", "AbstractServer"},
		{"tcRenamed", "AbstractServer"},
		{"tcParam___n_2", "AbstractServer"},
		{"tcParam", "AbstractServer"},
		{"tcLoop", "Server"},
		{"tcRefines", "AbstractServer"},
	} {
		x.Bind(c.test)
		if m := x.Machine("Server"); m == nil || m.Name != c.server {
			t.Errorf("under %q, Server is %v, want %s", c.test, m, c.server)
		}
		for _, name := range []string{"Client", "Safe", "AbstractServer"} {
			if m := x.Machine(name); m == nil || m.Name != name {
				t.Errorf("under %q, %s is %v", c.test, name, m)
			}
		}
		if m := x.Machine("Missing"); m != nil {
			t.Errorf("under %q, an undeclared machine is %s", c.test, m.Name)
		}
	}
}

func TestBindToAnUndeclaredMachine(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"A.p": `machine Server { start state S {} }
test tc [main=Server]: { Gone -> Server };
`,
	})
	x, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	x.Bind("tc")
	if m := x.Machine("Server"); m == nil || m.Name != "Server" {
		t.Errorf("Server bound to a machine that isn't declared is %v, want Server", m)
	}
}
