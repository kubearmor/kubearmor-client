// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Authors of KubeArmor

package registry

import (
	"bytes"
	"errors"
	"testing"

	log "github.com/sirupsen/logrus"
)

func TestIsDockerConnectionError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil error", err: nil, want: false},
		{name: "docker daemon unreachable", err: errors.New("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?"), want: true},
		{name: "docker sock error", err: errors.New("dial unix /var/run/docker.sock: connect: no such file or directory"), want: true},
		{name: "registry auth error", err: errors.New("unauthorized: authentication required"), want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isDockerConnectionError(tc.err); got != tc.want {
				t.Fatalf("isDockerConnectionError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestLogPullError(t *testing.T) {
	var buf bytes.Buffer
	origOut := log.StandardLogger().Out
	log.SetOutput(&buf)
	defer log.SetOutput(origOut)

	logPullError("nginx:latest", errors.New("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?"))
	out := buf.String()
	if !bytes.Contains([]byte(out), []byte("Docker prerequisite missing or daemon not running")) {
		t.Fatalf("expected Docker prerequisite hint in log output, got: %s", out)
	}
	if !bytes.Contains([]byte(out), []byte("nginx:latest")) {
		t.Fatalf("expected image name in log output, got: %s", out)
	}

	buf.Reset()
	logPullError("nginx:latest", errors.New("manifest unknown"))
	out = buf.String()
	if !bytes.Contains([]byte(out), []byte("Failed to pull image. Dumping generic policies.")) {
		t.Fatalf("expected generic pull warning in log output, got: %s", out)
	}
	if !bytes.Contains([]byte(out), []byte("manifest unknown")) {
		t.Fatalf("expected underlying error in log output, got: %s", out)
	}
}
