// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Authors of KubeArmor

package vm

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"

	pb "github.com/kubearmor/KubeArmor/protobuf"
	"google.golang.org/grpc"
)

type countingPolicyServer struct {
	pb.UnimplementedPolicyServiceServer
	calls int
}

func (s *countingPolicyServer) HostPolicy(context.Context, *pb.Policy) (*pb.Response, error) {
	s.calls++
	return &pb.Response{}, nil
}

func TestPolicyHandlingSkipsEmptyDocuments(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fake := &countingPolicyServer{}
	srv := grpc.NewServer()
	pb.RegisterPolicyServiceServer(srv, fake)
	go func() { _ = srv.Serve(lis) }()
	defer srv.Stop()

	file := filepath.Join(t.TempDir(), "policy.yaml")
	doc := "---\napiVersion: security.kubearmor.com/v1\nkind: KubeArmorHostPolicy\nmetadata:\n  name: p\n---\n"
	if err := os.WriteFile(file, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := PolicyHandling("ADDED", file, PolicyOptions{GRPC: lis.Addr().String()}); err != nil {
		t.Fatal(err)
	}
	if fake.calls != 1 {
		t.Fatalf("want 1 policy sent, got %d", fake.calls)
	}
}
