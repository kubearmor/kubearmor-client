// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeArmor

package vm

import (
	"strings"
	"testing"

	tp "github.com/kubearmor/KubeArmor/KubeArmor/types"
)

func TestParsePolicyEventHostValid(t *testing.T) {
	policy := `apiVersion: security.kubearmor.com/v1
kind: KubeArmorHostPolicy
metadata:
  name: hsp-kubearmor-dev-file-path-block
  labels:
    app: kubearmor
spec:
  nodeSelector:
    matchLabels:
      kubernetes.io/hostname: kubearmor-dev
  severity: 5
  file:
    matchPaths:
    - path: /etc/hostname
      readOnly: true
  action: Block
`

	event, kind, err := parsePolicyEvent("ADDED", policy)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if kind != KubeArmorHostPolicy {
		t.Fatalf("kind = %q, want %q", kind, KubeArmorHostPolicy)
	}

	hostEvent, ok := event.(tp.K8sKubeArmorHostPolicyEvent)
	if !ok {
		t.Fatalf("event type = %T, want tp.K8sKubeArmorHostPolicyEvent", event)
	}
	if hostEvent.Type != "ADDED" {
		t.Errorf("event Type = %q, want %q", hostEvent.Type, "ADDED")
	}
	if got := hostEvent.Object.Metadata.Name; got != "hsp-kubearmor-dev-file-path-block" {
		t.Errorf("metadata.name = %q", got)
	}
	if got := hostEvent.Object.Spec.File.MatchPaths; len(got) != 1 {
		t.Fatalf("len(spec.file.matchPaths) = %d, want 1", len(got))
	} else if got[0].Path != "/etc/hostname" || !got[0].ReadOnly {
		t.Errorf("spec.file.matchPaths[0] = %+v", got[0])
	}
}

func TestParsePolicyEventHostRejectsUnknownField(t *testing.T) {
	// matchPath is not a valid key; the real one is matchPaths. Before strict
	// decoding this typo was silently dropped and the policy matched nothing.
	policy := `apiVersion: security.kubearmor.com/v1
kind: KubeArmorHostPolicy
metadata:
  name: hsp-typo
spec:
  file:
    matchPath:
    - path: /etc/hostname
  action: Block
`

	event, kind, err := parsePolicyEvent("ADDED", policy)
	if err == nil {
		t.Fatalf("expected an error for the unknown field, got event %#v", event)
	}
	if kind != KubeArmorHostPolicy {
		t.Errorf("kind = %q, want %q", kind, KubeArmorHostPolicy)
	}
	if !strings.Contains(err.Error(), `unknown field "matchPath"`) {
		t.Errorf("error does not name the field: %v", err)
	}
	if !strings.Contains(err.Error(), KubeArmorHostPolicy) {
		t.Errorf("error does not name the policy kind: %v", err)
	}
}

func TestParsePolicyEventHostRejectsUnknownNestedField(t *testing.T) {
	policy := `apiVersion: security.kubearmor.com/v1
kind: KubeArmorHostPolicy
metadata:
  name: hsp-nested-typo
spec:
  file:
    matchPaths:
    - path: /etc/hostname
      readOnyl: true
  action: Block
`

	_, _, err := parsePolicyEvent("ADDED", policy)
	if err == nil {
		t.Fatal("expected an error for the unknown nested field, got nil")
	}
	if !strings.Contains(err.Error(), `unknown field "readOnyl"`) {
		t.Errorf("error does not name the nested field: %v", err)
	}
}

func TestParsePolicyEventContainerStillAccepted(t *testing.T) {
	policy := `apiVersion: security.kubearmor.com/v1
kind: KubeArmorPolicy
metadata:
  name: process-block
spec:
  selector:
    matchLabels:
      kubearmor.io/container.name: lb
  process:
    matchPaths:
    - path: /usr/bin/ls
  action: Block
`

	event, kind, err := parsePolicyEvent("ADDED", policy)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if kind != KubeArmorPolicy {
		t.Fatalf("kind = %q, want %q", kind, KubeArmorPolicy)
	}
	containerEvent, ok := event.(tp.K8sKubeArmorPolicyEvent)
	if !ok {
		t.Fatalf("event type = %T, want tp.K8sKubeArmorPolicyEvent", event)
	}
	if containerEvent.Object.Metadata.Name != "process-block" {
		t.Errorf("metadata.name = %q", containerEvent.Object.Metadata.Name)
	}
}

func TestParsePolicyEventNetworkAccepted(t *testing.T) {
	policy := `apiVersion: security.kubearmor.com/v1
kind: KubeArmorNetworkPolicy
metadata:
  name: network-block
spec:
  action: Block
`

	event, kind, err := parsePolicyEvent("ADDED", policy)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if kind != KubeArmorNetworkPolicy {
		t.Fatalf("kind = %q, want %q", kind, KubeArmorNetworkPolicy)
	}
	if _, ok := event.(tp.K8sKubeArmorNetworkPolicyEvent); !ok {
		t.Fatalf("event type = %T, want tp.K8sKubeArmorNetworkPolicyEvent", event)
	}
}

func TestParsePolicyEventUnsupportedKind(t *testing.T) {
	policy := `apiVersion: security.kubearmor.com/v1
kind: SomethingElse
metadata:
  name: nope
`

	_, _, err := parsePolicyEvent("ADDED", policy)
	if err == nil {
		t.Fatal("expected an error for an unsupported kind, got nil")
	}
	if !strings.Contains(err.Error(), `unsupported policy kind "SomethingElse"`) {
		t.Errorf("unexpected error: %v", err)
	}
}
