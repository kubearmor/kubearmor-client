// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Authors of KubeArmor

package log

import (
	"io"
	"regexp"
	"testing"

	pb "github.com/kubearmor/KubeArmor/protobuf"
)

type fakeAlertStream struct {
	pb.LogService_WatchAlertsClient
	namespaces []string
}

func (f *fakeAlertStream) Recv() (*pb.Alert, error) {
	if len(f.namespaces) == 0 {
		return nil, io.EOF
	}
	ns := f.namespaces[0]
	f.namespaces = f.namespaces[1:]
	return &pb.Alert{NamespaceName: ns}, nil
}

type fakeLogStream struct {
	pb.LogService_WatchLogsClient
}

func (fakeLogStream) Recv() (*pb.Log, error) { return &pb.Log{NamespaceName: "mine"}, nil }

func TestLimitCountsPrintedEvents(t *testing.T) {
	Limitchan = make(chan bool, 2)
	CNamespace = regexp.MustCompile("mine")
	events := make(chan EventInfo, 10)
	o := Options{Namespace: "mine", Limit: 3, EventChan: events}
	fd := &Feeder{alertStream: &fakeAlertStream{namespaces: []string{"other", "other", "other", "other", "mine", "mine"}}}

	// filtered events must not use up the limit
	if err := fd.WatchAlerts(o); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("got %d alerts, want 2", len(events))
	}

	// the limit is a total across alerts and logs
	<-Limitchan
	fd.logStream = fakeLogStream{}
	if err := fd.WatchLogs(o); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3", len(events))
	}
	// both waits in StartObserver are released
	if len(Limitchan) != 2 {
		t.Fatalf("got %d signals, want 2", len(Limitchan))
	}
}
