package session

import (
	"os"
	"path/filepath"
	"testing"
)

// boundProject has a Server, and an AbstractServer that tcAbstract binds
// to the Server interface in its place.
var boundProject = map[string]string{
	"App.pproj": `<Project><ProjectName>App</ProjectName><InputFiles><PFile>./PSrc/</PFile><PFile>./PTst/</PFile></InputFiles></Project>`,
	"PSrc/Server.p": `event eReq;
machine Server {
    start state Wait {
        on eReq do {
            print "real";
        }
    }
}
`,
	"PSrc/AbstractServer.p": `machine AbstractServer {
    start state Wait {
        on eReq do {
            print "abstract";
        }
    }
}
`,
	"PTst/Test.p": `machine Driver {
    start state Init {
        entry {
            send new Server(), eReq;
        }
    }
}
module Abstract = { AbstractServer -> Server };
test tcReal [main=Driver]: union { Server }, { Driver };
test tcAbstract [main=Driver]: union Abstract, { Driver };
`,
}

// boundTrace is tcAbstract's: PChecker names the AbstractServer it runs
// for the Server interface.
const boundTrace = `[
	{"type": "CreateStateMachine", "details": {"id": "Driver(1)", "log": "Driver(1) was created"}},
	{"type": "StateTransition", "details": {"id": "Driver(1)", "state": "Init", "isEntry": true, "log": "Driver(1) enters state 'Init'"}},
	{"type": "CreateStateMachine", "details": {"id": "Server(2)", "creatorName": "Driver(1)", "log": "Server(2) was created"}},
	{"type": "SendEvent", "details": {"sender": "Driver(1)", "target": "Server(2)", "event": "eReq", "state": "Init", "log": "sent eReq"}},
	{"type": "StateTransition", "details": {"id": "Server(2)", "state": "Wait", "isEntry": true, "log": "Server(2) enters state 'Wait'"}},
	{"type": "DequeueEvent", "details": {"id": "Server(2)", "event": "eReq", "state": "Wait", "log": "Server(2) dequeued eReq"}},
	{"type": "Print", "details": {"log": "abstract"}}
]`

func TestOpenFollowsTheTestCaseBindings(t *testing.T) {
	root := t.TempDir()
	for name, text := range boundProject {
		path := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(root, "PCheckerOutput", "BugFinding")
	os.MkdirAll(out, 0o755)
	tracePath := filepath.Join(out, "App_0_0.trace.json")
	if err := os.WriteFile(tracePath, []byte(boundTrace), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		name, schedule string
		want           map[int]string
	}{
		{"the schedule names tcAbstract", "--test-method:tcAbstract\n(0)\n", map[int]string{
			2: "PSrc/AbstractServer.p:1",
			5: "PSrc/AbstractServer.p:3",
			6: "PSrc/AbstractServer.p:4",
		}},
		{"the schedule names tcReal", "--test-method:tcReal\n(0)\n", map[int]string{
			2: "PSrc/Server.p:2",
			5: "PSrc/Server.p:4",
		}},
		{"there's no schedule", "", map[int]string{
			2: "PSrc/Server.p:2",
			5: "PSrc/Server.p:4",
		}},
	} {
		schedule := filepath.Join(out, "App_0_0.schedule")
		os.Remove(schedule)
		if c.schedule != "" {
			if err := os.WriteFile(schedule, []byte(c.schedule), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		s, closeSession, err := Open(tracePath, Options{})
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range c.want {
			if got := where(s, i); got != want {
				t.Errorf("%s: step %d (%s) at %s, want %s", c.name, i, s.Steps[i].Log, got, want)
			}
		}
		closeSession()
	}
}
