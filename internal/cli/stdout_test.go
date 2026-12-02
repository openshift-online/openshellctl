package cli

import (
	"io"
	"strings"
	"testing"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	pb "github.com/ai-openshell/sdk-go/proto/openshellv1"
	"go.uber.org/mock/gomock"

	"github.com/openshift-online/openshellctl/pkg/gateway/mock"
	"github.com/openshift-online/openshellctl/pkg/sandbox"
)

// testStream replays a fixed list of events then returns io.EOF.
type testStream struct {
	events []*pb.SandboxStreamEvent
	i      int
}

func (s *testStream) Recv() (*pb.SandboxStreamEvent, error) {
	if s.i >= len(s.events) {
		return nil, io.EOF
	}
	ev := s.events[s.i]
	s.i++
	return ev, nil
}

func (s *testStream) Close() {}

func stoppedEvent() *pb.SandboxStreamEvent {
	return &pb.SandboxStreamEvent{Payload: &pb.SandboxStreamEvent_Sandbox{
		Sandbox: &pb.Sandbox{Status: &pb.SandboxStatus{Phase: pb.SandboxPhase_SANDBOX_PHASE_STOPPED}},
	}}
}

func readyEvent() *pb.SandboxStreamEvent {
	return &pb.SandboxStreamEvent{Payload: &pb.SandboxStreamEvent_Sandbox{
		Sandbox: &pb.Sandbox{Status: &pb.SandboxStatus{Phase: pb.SandboxPhase_SANDBOX_PHASE_READY}},
	}}
}

func TestOutputGoesToStdout(t *testing.T) {
	user := &types.CurrentUser{
		Subject:          "user@example.com",
		DisplayName:      "Test User",
		IdentityProvider: "https://auth.example.com",
		Roles:            []string{"admin", "user"},
		Scopes:           []string{"read", "write"},
	}

	cases := []struct {
		name     string
		args     []string
		setup    func(gw *mock.MockGateway)
		wantText string
	}{
		{
			name: "whoami",
			args: []string{"whoami"},
			setup: func(gw *mock.MockGateway) {
				gw.EXPECT().CurrentUser(gomock.Any()).Return(user, nil)
			},
			wantText: "Subject: user@example.com",
		},
		{
			name: "sandbox_stop",
			args: []string{"sandbox", "stop", "test-sb"},
			setup: func(gw *mock.MockGateway) {
				gw.EXPECT().StopSandbox(gomock.Any(), "default", "test-sb").
					Return(&types.Sandbox{Name: "test-sb"}, nil)
				gw.EXPECT().WatchSandbox(gomock.Any(), gomock.Any()).
					Return(&testStream{events: []*pb.SandboxStreamEvent{stoppedEvent()}}, nil)
			},
			wantText: "✓ Stopped sandbox test-sb",
		},
		{
			name: "sandbox_start",
			args: []string{"sandbox", "start", "test-sb"},
			setup: func(gw *mock.MockGateway) {
				gw.EXPECT().StartSandbox(gomock.Any(), "default", "test-sb").
					Return(&types.Sandbox{Name: "test-sb"}, nil)
				gw.EXPECT().WatchSandbox(gomock.Any(), gomock.Any()).
					Return(&testStream{events: []*pb.SandboxStreamEvent{readyEvent()}}, nil)
			},
			wantText: "✓ Started sandbox test-sb",
		},
		{
			name: "sandbox_delete_found",
			args: []string{"sandbox", "delete", "test-sb"},
			setup: func(gw *mock.MockGateway) {
				gw.EXPECT().DeleteSandbox(gomock.Any(), "default", "test-sb").
					Return(true, nil)
			},
			wantText: "✓ Deleted sandbox test-sb",
		},
		{
			name: "sandbox_delete_not_found",
			args: []string{"sandbox", "delete", "test-sb"},
			setup: func(gw *mock.MockGateway) {
				gw.EXPECT().DeleteSandbox(gomock.Any(), "default", "test-sb").
					Return(false, nil)
			},
			wantText: "! Sandbox test-sb not found",
		},
		{
			name: "sandbox_delete_all_empty",
			args: []string{"sandbox", "delete", "--all"},
			setup: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).
					Return(nil, nil)
			},
			wantText: sandbox.NothingToDeleteMessage,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			gw := mock.NewMockGateway(ctrl)
			tc.setup(gw)

			stdout, stderr, err := runCmdSplit(t, cliDeps{Gateway: gw}, tc.args...)
			if err != nil {
				t.Fatalf("command %v failed: %v", tc.args, err)
			}
			if !strings.Contains(stdout, tc.wantText) {
				t.Errorf("stdout: expected to contain %q, got %q", tc.wantText, stdout)
			}
			if strings.Contains(stderr, tc.wantText) {
				t.Errorf("stderr: expected NOT to contain %q, got %q", tc.wantText, stderr)
			}
		})
	}
}
