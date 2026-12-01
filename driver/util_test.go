package driver

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/rancher/kontainer-engine/types"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestPopulateClusterInfoFromKubeconfig(t *testing.T) {
	ca := base64.StdEncoding.EncodeToString([]byte("ca-bytes"))
	cert := base64.StdEncoding.EncodeToString([]byte("cert-bytes"))
	key := base64.StdEncoding.EncodeToString([]byte("key-bytes"))

	kubeconfig := `apiVersion: v1
kind: Config
current-context: main
clusters:
- name: c1
  cluster:
    server: https://k8s.example.com:6443
    certificate-authority-data: ` + ca + `
contexts:
- name: main
  context:
    cluster: c1
    user: u1
users:
- name: u1
  user:
    client-certificate-data: ` + cert + `
    client-key-data: ` + key + `
    token: bearer-tok
`
	info := &types.ClusterInfo{}
	if err := populateClusterInfoFromKubeconfig(info, kubeconfig); err != nil {
		t.Fatalf("populateClusterInfoFromKubeconfig() error = %v", err)
	}
	if info.Endpoint != "https://k8s.example.com:6443" {
		t.Errorf("Endpoint = %q", info.Endpoint)
	}
	if info.RootCaCertificate != ca {
		t.Errorf("RootCaCertificate = %q, want %q", info.RootCaCertificate, ca)
	}
	if info.ClientCertificate != cert || info.ClientKey != key {
		t.Errorf("client cert/key mismatch")
	}
	if info.ServiceAccountToken != "bearer-tok" {
		t.Errorf("ServiceAccountToken = %q, want bearer-tok", info.ServiceAccountToken)
	}
}

func TestPopulateClusterInfoFromKubeconfigErrors(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{"invalid yaml", ":\n\tbad"},
		{"no current context", "apiVersion: v1\nkind: Config\n"},
		{"missing context", "apiVersion: v1\nkind: Config\ncurrent-context: missing\n"},
		{"missing cluster", "apiVersion: v1\nkind: Config\ncurrent-context: ctx\ncontexts:\n- name: ctx\n  context:\n    cluster: missing\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := populateClusterInfoFromKubeconfig(&types.ClusterInfo{}, tc.yaml); err == nil {
				t.Errorf("expected error for %s", tc.name)
			}
		})
	}
}

func TestServiceAccountAndTokenHelpers(t *testing.T) {
	ctx := context.Background()
	cs := fake.NewSimpleClientset()

	if err := createServiceAccount(ctx, cs); err != nil {
		t.Fatalf("createServiceAccount() error = %v", err)
	}
	// Idempotent second call.
	if err := createServiceAccount(ctx, cs); err != nil {
		t.Fatalf("second createServiceAccount() error = %v", err)
	}

	if err := createClusterRoleBinding(ctx, cs); err != nil {
		t.Fatalf("createClusterRoleBinding() error = %v", err)
	}
	// Idempotent second call.
	if err := createClusterRoleBinding(ctx, cs); err != nil {
		t.Fatalf("second createClusterRoleBinding() error = %v", err)
	}

	// Pre-create token secret with token data populated (as the k8s token controller would).
	_, err := cs.CoreV1().Secrets(rancherNamespace).Create(ctx, &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      tokenSecretName,
			Namespace: rancherNamespace,
		},
		Type: corev1.SecretTypeServiceAccountToken,
		Data: map[string][]byte{"token": []byte("populated-sa-token")},
	}, metav1.CreateOptions{})
	if err != nil {
		t.Fatalf("seed secret: %v", err)
	}

	tok, err := getOrCreateToken(ctx, cs)
	if err != nil {
		t.Fatalf("getOrCreateToken() error = %v", err)
	}
	if tok != "populated-sa-token" {
		t.Errorf("token = %q, want populated-sa-token", tok)
	}
}
