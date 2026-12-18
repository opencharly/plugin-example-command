package examplecommand

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"testing"

	pb "github.com/opencharly/spec/proto"
	"google.golang.org/grpc"
)

type fakeRunStream struct {
	grpc.ServerStream
	frames []*pb.TerminalFrame
	sent   []*pb.TerminalFrame
}

func (f *fakeRunStream) Context() context.Context { return context.Background() }
func (f *fakeRunStream) Send(frame *pb.TerminalFrame) error {
	f.sent = append(f.sent, frame)
	return nil
}
func (f *fakeRunStream) Recv() (*pb.TerminalFrame, error) {
	if len(f.frames) == 0 {
		return nil, io.EOF
	}
	frame := f.frames[0]
	f.frames = f.frames[1:]
	return frame, nil
}

func TestRunStreamsJoinedArgsAndExit(t *testing.T) {
	id := strings.Repeat("a", 32)
	header, err := json.Marshal(map[string]any{
		"call_id":  id,
		"key":      "subcommand:examplecommand",
		"project":  "sha256:" + strings.Repeat("b", 64),
		"deadline": "1m",
	})
	if err != nil {
		t.Fatal(err)
	}
	input, err := json.Marshal(map[string]any{"config": map[string]any{"args": []string{"hello", "world"}}})
	if err != nil {
		t.Fatal(err)
	}
	stream := &fakeRunStream{frames: []*pb.TerminalFrame{{HeaderJson: header, CallId: id, InputJson: input}}}
	if err := (server{}).Run(stream); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var stdout strings.Builder
	exit := -1
	for _, frame := range stream.sent {
		var arm struct {
			Chunk *struct {
				Stream string `json:"stream"`
				Data   string `json:"data"`
			} `json:"chunk"`
			Exit *struct {
				Status int `json:"exit_status"`
			} `json:"exit"`
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &arm); err != nil {
			t.Fatalf("decode frame: %v", err)
		}
		if arm.Chunk != nil && arm.Chunk.Stream == "stdout" {
			data, derr := base64.StdEncoding.DecodeString(arm.Chunk.Data)
			if derr != nil {
				t.Fatalf("decode stdout: %v", derr)
			}
			stdout.Write(data)
		}
		if arm.Exit != nil {
			exit = arm.Exit.Status
		}
	}
	if got := stdout.String(); got != "hello world\n" {
		t.Fatalf("stdout = %q, want %q", got, "hello world\n")
	}
	if exit != 0 {
		t.Fatalf("exit status = %d, want 0", exit)
	}
}
