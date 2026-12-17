// Package examplecommand is the importable reference charly SUBCOMMAND-class plugin, usable in
// BOTH placements: COMPILED INTO charly in-process (NewServer is registered by
// plugins_generated.go) OR served OUT-OF-PROCESS (the cmd/serve shim). The `run` row carries
// `#RunInput{config}` with `{"args": [...]}`; both placements run the SAME runCommand (print the
// joined args), so the command behaves identically regardless of placement.
package examplecommand

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewMeta returns the shared describe half of this plugin's CharlyServer: its subcommand
// capability and its self-contained CUE schema, via sdk.NewMeta → BuildCapabilities.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "subcommand", Word: "examplecommand"}},
		schemaFS)
}

// server serves the one `run` row this plugin provides. sdk.Meta answers `describe` and embeds
// pb.UnimplementedCharlyServer, so every row this plugin does not serve refuses loudly.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor a per-plugin cmd/serve passes to
// transport.Main, and the one a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Run answers the `run` row for subcommand:examplecommand: the first terminal frame carries
// `#RunInput{config}` with `{"args": [...]}`, the command prints the joined args, and the exit
// status streams back.
func (server) Run(stream pb.Charly_RunServer) error {
	call, err := sdk.ReceiveTerminalCall(stream)
	if err != nil {
		return err
	}
	if len(call.Input()) == 0 {
		return fmt.Errorf("examplecommand: missing #RunInput")
	}
	var runIn spec.RunInput
	if err := json.Unmarshal(call.Input(), &runIn); err != nil {
		return fmt.Errorf("examplecommand: decode #RunInput: %w", err)
	}
	if err := sdk.ValidateGenerated("#RunInput", runIn); err != nil {
		return fmt.Errorf("examplecommand: invalid #RunInput: %w", err)
	}
	var cfg struct {
		Args []string `json:"args"`
	}
	if raw, err := json.Marshal(runIn.Config); err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	exit := 0
	if err := runCommandStream(stream, string(call.Header().CallID), cfg.Args); err != nil {
		var ee *sdk.ExitCodeError
		if errors.As(err, &ee) && ee.Code != 0 {
			exit = ee.Code
		} else {
			exit = 1
		}
		writeChunk(stream, string(call.Header().CallID), "stderr", []byte(err.Error()+"\n"))
	}
	arm, err := json.Marshal(map[string]any{"exit": map[string]any{"exit_status": exit}})
	if err != nil {
		return fmt.Errorf("examplecommand: encode exit frame: %w", err)
	}
	return stream.Send(&pb.TerminalFrame{StreamJson: arm, CallId: string(call.Header().CallID)})
}

// runCommandStream runs the command with stdout redirected into the run stream.
func runCommandStream(stream pb.Charly_RunServer, callID string, args []string) error {
	r, w, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("examplecommand: stdout pipe: %w", err)
	}
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 32*1024)
		for {
			n, rerr := r.Read(buf)
			if n > 0 {
				writeChunk(stream, callID, "stdout", buf[:n])
			}
			if rerr != nil {
				return
			}
		}
	}()
	runCommand(args)
	_ = w.Close()
	wg.Wait()
	_ = r.Close()
	return nil
}

func writeChunk(stream pb.Charly_RunServer, callID, name string, data []byte) {
	arm, _ := json.Marshal(map[string]any{"chunk": map[string]any{
		"stream": name,
		"data":   base64.StdEncoding.EncodeToString(data),
	}})
	_ = stream.Send(&pb.TerminalFrame{StreamJson: arm, CallId: callID})
}

// CliMain is the direct CLI-mode entry (charly fork/execs the binary with the pass-through tokens
// after `charly examplecommand`). It runs the SAME effect as the `run` row.
func CliMain(args []string) int {
	runCommand(args)
	return 0
}

// runCommand is the command's ONE effect, shared by both placements: print the joined args to
// stdout (charly's own stdout when compiled-in/in-proc; the fork/exec'd process's stdout OOP), so
// a test can assert the command ran, which args it received, AND that it reached a real stdout.
func runCommand(args []string) {
	fmt.Println(strings.Join(args, " "))
}
