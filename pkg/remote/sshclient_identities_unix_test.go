//go:build !windows

// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package remote

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/wavetermdev/waveterm/pkg/util/utilfn"
	"github.com/wavetermdev/waveterm/pkg/wconfig"
	"golang.org/x/crypto/ssh/agent"
)

func startTestSSHAgent(t *testing.T, keyring agent.Agent) (string, <-chan struct{}) {
	t.Helper()
	// unix socket paths are limited to ~108 bytes; keep it short even when TMPDIR is deep
	sockDir, err := os.MkdirTemp("/tmp", "wsagent-")
	if err != nil {
		t.Fatalf("create socket dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(sockDir) })
	socketPath := filepath.Join(sockDir, "agent.sock")
	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatalf("listen unix socket: %v", err)
	}
	accepted := make(chan struct{}, 4)
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
			accepted <- struct{}{}
			go func(c net.Conn) {
				_ = agent.ServeAgent(keyring, c)
			}(conn)
		}
	}()
	t.Cleanup(func() {
		ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range conns {
			conn.Close()
		}
	})
	return socketPath, accepted
}

func TestCreateClientConfigIdentitiesOnlyDialsAgent(t *testing.T) {
	priv, pub, _ := generateTestSSHKey(t)
	pubPath := writeTestPublicKeyFile(t, pub)

	keyring := agent.NewKeyring()
	if err := keyring.Add(agent.AddedKey{PrivateKey: priv}); err != nil {
		t.Fatalf("add key to test agent: %v", err)
	}
	socketPath, accepted := startTestSSHAgent(t, keyring)

	knownHostsPath := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(knownHostsPath, nil, 0600); err != nil {
		t.Fatalf("write known_hosts: %v", err)
	}

	keywords := &wconfig.ConnKeywords{
		SshUser:                     utilfn.Ptr("testuser"),
		SshHostName:                 utilfn.Ptr("testhost"),
		SshPort:                     utilfn.Ptr("22"),
		SshIdentityFile:             []string{pubPath},
		SshIdentitiesOnly:           utilfn.Ptr(true),
		SshIdentityAgent:            utilfn.Ptr(socketPath),
		SshPubkeyAuthentication:     utilfn.Ptr(true),
		SshPreferredAuthentications: []string{"publickey"},
		SshUserKnownHostsFile:       []string{knownHostsPath},
		SshGlobalKnownHostsFile:     []string{knownHostsPath},
	}

	cfg, err := createClientConfig(context.Background(), keywords, &ConnectionDebugInfo{})
	if err != nil {
		t.Fatalf("createClientConfig: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil client config")
	}
	select {
	case <-accepted:
	case <-time.After(2 * time.Second):
		t.Fatal("IdentitiesOnly should still dial the SSH identity agent")
	}
}
