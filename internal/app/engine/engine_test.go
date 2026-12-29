package engine

import (
	"github.com/RoboCup-SSL/ssl-game-controller/internal/app/config"
	"github.com/RoboCup-SSL/ssl-game-controller/internal/app/state"
	"github.com/RoboCup-SSL/ssl-game-controller/internal/app/statemachine"
	"github.com/go-test/deep"
	"google.golang.org/protobuf/proto"
	"os"
	"testing"
)

func Test_Engine(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "")
	if err != nil {
		t.Fatal("Could not create a temporary directory: ", err)
	}
	defer func() {
		if err := os.RemoveAll(tmpDir); err != nil {
			t.Fatalf("Could not cleanup tmpDir %v: %v", tmpDir, err)
		}
	}()

	gameConfig := config.DefaultControllerConfig().Game
	gameConfig.StateStoreFile = tmpDir + "/store.json.stream"
	engine := NewEngine(gameConfig, config.Engine{ConfigFilename: tmpDir + "/engine.yaml"})
	hook := make(chan HookOut)
	engine.RegisterHook("engineTest", hook)
	if err := engine.Start(); err != nil {
		t.Fatal("Could not start engine")
	}
	wantNewState := state.NewState()
	proto.Merge(wantNewState, engine.currentState)
	engine.Enqueue(&statemachine.Change{
		Origin: proto.String("Test"),
		Change: &statemachine.Change_NewCommandChange{
			NewCommandChange: &statemachine.Change_NewCommand{
				Command: state.NewCommandNeutral(state.Command_HALT),
			},
		},
	})
	// wait for the changes to be processed
	<-hook
	engine.UnregisterHook("engineTest")
	engine.Stop()

	wantNewState.Command = state.NewCommandNeutral(state.Command_HALT)

	gotNewState := engine.currentState
	diffs := deep.Equal(gotNewState, wantNewState)
	if len(diffs) > 0 {
		t.Error("Entries differ: ", diffs)
	}
}

func TestNextCommandContinueWithoutScheduledCommand(t *testing.T) {
	engine := &Engine{
		changeQueue:  make(chan *statemachine.Change, 1),
		currentState: state.NewState(),
	}
	engine.currentState.NextCommand = nil
	actionType := ContinueAction_NEXT_COMMAND
	engine.performContinueAction(&ContinueAction{Type: &actionType})
	if len(engine.changeQueue) != 0 {
		t.Fatal("NEXT_COMMAND without a scheduled command must not enqueue an empty command")
	}
}

func TestRejectEmptyNewCommand(t *testing.T) {
	engine := &Engine{}
	change := &statemachine.Change{
		Change: &statemachine.Change_NewCommandChange{
			NewCommandChange: &statemachine.Change_NewCommand{},
		},
	}
	if changes := engine.processChange(change); len(changes) != 0 {
		t.Fatal("malformed command change must be ignored")
	}
}
