// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Authors of KubeArmor

package probe

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	kspfake "github.com/kubearmor/KubeArmor/pkg/KubeArmorController/client/clientset/versioned/fake"
	"github.com/kubearmor/kubearmor-client/k8s"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	k8sfake "k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func newTestClient() *k8s.Client {
	k8sCS := k8sfake.NewSimpleClientset(
		&corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: "default",
				Annotations: map[string]string{
					"kubearmor-file-posture": "audit",
					"kubearmor-visibility":   "process,file",
				},
			},
		},
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "web-pod",
				Namespace: "default",
				Labels:    map[string]string{"app": "web"},
				Annotations: map[string]string{
					"kubearmor-policy": "enabled",
				},
			},
		},
	)
	kspCS := kspfake.NewSimpleClientset()
	return &k8s.Client{
		K8sClientset: k8sCS,
		KSPClientset: kspCS.SecurityV1(),
	}
}

func TestPodsOnlyReturnsPodListError(t *testing.T) {
	c := newTestClient()
	want := errors.New("pod list denied")
	c.K8sClientset.(*k8sfake.Clientset).PrependReactor("list", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, want
	})
	for _, format := range []string{"json", "text"} {
		t.Run(format, func(t *testing.T) {
			var buf bytes.Buffer
			err := printWhenKubeArmorIsRunningInK8s(c, Options{PodsOnly: true, Output: format, Writer: &buf}, &Status{})
			if !errors.Is(err, want) {
				t.Fatalf("expected pod list error, got %v", err)
			}
			if buf.Len() != 0 {
				t.Fatalf("unexpected output after pod list failure: %q", buf.String())
			}
		})
	}
}

func TestPodsOnlyEmptyList(t *testing.T) {
	c := newTestClient()
	c.K8sClientset = k8sfake.NewSimpleClientset()
	var buf bytes.Buffer
	err := printWhenKubeArmorIsRunningInK8s(c, Options{PodsOnly: true, Output: "json", Writer: &buf}, &Status{})
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]map[string]map[string]map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if ns := result["Probe Data"]["ArmoredPods"]["Namespaces"]; ns == nil || len(ns) != 0 {
		t.Fatalf("expected empty Namespaces object, got %s", buf.String())
	}
}

func TestPrintWhenKubeArmorIsRunningInK8sPodsOnlyJSON(t *testing.T) {
	c := newTestClient()
	var buf bytes.Buffer
	dsStatus := &Status{Desired: "1", Ready: "1", Available: "1"}

	err := printWhenKubeArmorIsRunningInK8s(c, Options{
		Output:   "json",
		PodsOnly: true,
		Writer:   &buf,
	}, dsStatus)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed map[string]map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to parse JSON output %q: %v", buf.String(), err)
	}
	probeData := parsed["Probe Data"]
	if _, ok := probeData["ArmoredPods"]; !ok {
		t.Fatalf("expected ArmoredPods in JSON output, got %v", probeData)
	}
	for _, omitted := range []string{"DaemonsetStatus", "Deployments", "Containers", "Nodes"} {
		if _, ok := probeData[omitted]; ok {
			t.Fatalf("expected %s to be omitted when PodsOnly is true, got %v", omitted, probeData)
		}
	}
	if !strings.Contains(buf.String(), "web-pod") {
		t.Fatalf("expected web-pod in output, got %s", buf.String())
	}
}

func TestPrintWhenKubeArmorIsRunningInK8sPodsOnlyText(t *testing.T) {
	c := newTestClient()
	var buf bytes.Buffer
	dsStatus := &Status{Desired: "1", Ready: "1", Available: "1"}

	err := printWhenKubeArmorIsRunningInK8s(c, Options{
		Output:   "no-color",
		PodsOnly: true,
		Writer:   &buf,
	}, dsStatus)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Armored Up pods") || !strings.Contains(out, "web-pod") {
		t.Fatalf("expected Armored Up Pods table with web-pod, got:\n%s", out)
	}
	for _, omitted := range []string{"Daemonset :", "Deployments :", "Containers :"} {
		if strings.Contains(out, omitted) {
			t.Fatalf("expected %q to be omitted when PodsOnly is true, got:\n%s", omitted, out)
		}
	}
}

func TestPrintWhenKubeArmorIsRunningInK8sDefaultIncludesAllSections(t *testing.T) {
	c := newTestClient()
	var buf bytes.Buffer
	dsStatus := &Status{Desired: "1", Ready: "1", Available: "1"}

	err := printWhenKubeArmorIsRunningInK8s(c, Options{
		Output:   "json",
		PodsOnly: false,
		Writer:   &buf,
	}, dsStatus)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed map[string]map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to parse JSON output %q: %v", buf.String(), err)
	}
	probeData := parsed["Probe Data"]
	for _, key := range []string{"DaemonsetStatus", "Deployments", "Containers", "Nodes", "ArmoredPods"} {
		if _, ok := probeData[key]; !ok {
			t.Fatalf("expected %s in default JSON output, got %v", key, probeData)
		}
	}
}
