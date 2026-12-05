// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeArmor

package vm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	tp "github.com/kubearmor/KubeArmor/KubeArmor/types"
	pb "github.com/kubearmor/KubeArmor/protobuf"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"sigs.k8s.io/yaml"
)

const (
	// KubeArmorPolicy is the Kind used for KubeArmor container policies
	KubeArmorPolicy = "KubeArmorPolicy"
	// KubeArmorHostPolicy is the Kind used for KubeArmor host policies
	KubeArmorHostPolicy = "KubeArmorHostPolicy"
	// KubeArmorNetworkPolicy is the Kind used for KubeArmor network policies
	KubeArmorNetworkPolicy = "KubeArmorNetworkPolicy"
)

// PolicyOptions are optional configuration for kArmor vm policy
type PolicyOptions struct {
	GRPC string
}

func sendPolicyOverGRPC(o PolicyOptions, policyEventData []byte, kind string) error {
	var (
		gRPC = ""
		resp *pb.Response
		err  error
	)

	if o.GRPC != "" {
		gRPC = o.GRPC
	} else {
		if val, ok := os.LookupEnv("KUBEARMOR_SERVICE"); ok {
			gRPC = val
		} else {
			gRPC = "localhost:32767"
		}
	}

	conn, err := grpc.NewClient(gRPC, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}

	client := pb.NewPolicyServiceClient(conn)

	req := pb.Policy{
		Policy: policyEventData,
	}

	switch kind {
	case KubeArmorPolicy:
		resp, err = client.ContainerPolicy(context.Background(), &req)
	case KubeArmorHostPolicy:
		resp, err = client.HostPolicy(context.Background(), &req)
	case KubeArmorNetworkPolicy:
		resp, err = client.NetworkPolicy(context.Background(), &req)
	}

	if err != nil {
		return fmt.Errorf("failed to send policy")
	}

	fmt.Printf("Policy %s \n", resp.Status)
	return nil
}

// PolicyHandling Function recives path to YAML file with the type of event and emits an Host Policy Event to KubeArmor gRPC/HTTP Server
func PolicyHandling(t string, path string, o PolicyOptions) error {
	policyFile, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}

	policies := strings.Split(string(policyFile), "---")

	for _, policy := range policies {
		re := regexp.MustCompile(`^\\s*$`)
		if matched := re.MatchString(policy); matched {
			continue
		}

		policyEvent, kind, err := parsePolicyEvent(t, policy)
		if err != nil {
			return err
		}

		policyEventData, err := json.Marshal(policyEvent)
		if err != nil {
			return err
		}

		// Systemd mode, hence send policy over gRPC
		if err = sendPolicyOverGRPC(o, policyEventData, kind); err != nil {
			return err
		}

	}

	return nil
}

// hostPolicyDocument is the on-disk form of a KubeArmorHostPolicy. apiVersion
// and kind are part of the YAML document but not of the event object, so they
// are accepted here instead of being reported as unknown fields.
type hostPolicyDocument struct {
	APIVersion string `json:"apiVersion,omitempty"`
	Kind       string `json:"kind,omitempty"`
	tp.K8sKubeArmorHostPolicy
}

// unmarshalStrict decodes data into v and rejects any field that v's type does
// not recognise. This turns a typo such as "matchPath" into a clear error
// instead of silently dropping the rule.
func unmarshalStrict(data []byte, v any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}

// parsePolicyEvent converts a single YAML policy document into the event that
// is sent to the KubeArmor daemon, returning the policy kind alongside it.
func parsePolicyEvent(t, policy string) (any, string, error) {
	js, err := yaml.YAMLToJSON([]byte(policy))
	if err != nil {
		return nil, "", err
	}

	var k struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(js, &k); err != nil {
		return nil, "", err
	}

	switch k.Kind {
	case KubeArmorHostPolicy:
		var doc hostPolicyDocument
		if err := unmarshalStrict(js, &doc); err != nil {
			return nil, k.Kind, fmt.Errorf("invalid %s: %w", KubeArmorHostPolicy, err)
		}

		return tp.K8sKubeArmorHostPolicyEvent{
			Type:   t,
			Object: doc.K8sKubeArmorHostPolicy,
		}, k.Kind, nil

	case KubeArmorPolicy:
		var containerPolicy tp.K8sKubeArmorPolicy
		if err := json.Unmarshal(js, &containerPolicy); err != nil {
			return nil, k.Kind, err
		}

		return tp.K8sKubeArmorPolicyEvent{
			Type:   t,
			Object: containerPolicy,
		}, k.Kind, nil

	case KubeArmorNetworkPolicy:
		var networkPolicy tp.K8sKubeArmorNetworkPolicy
		if err := json.Unmarshal(js, &networkPolicy); err != nil {
			return nil, k.Kind, err
		}

		return tp.K8sKubeArmorNetworkPolicyEvent{
			Type:   t,
			Object: networkPolicy,
		}, k.Kind, nil

	default:
		return nil, k.Kind, fmt.Errorf("unsupported policy kind %q", k.Kind)
	}
}
