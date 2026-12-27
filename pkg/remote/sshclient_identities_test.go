// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package remote

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"
)

func generateTestSSHKey(t *testing.T) (ed25519.PrivateKey, ssh.PublicKey, ssh.Signer) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate ed25519 key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatalf("new signer: %v", err)
	}
	return priv, signer.PublicKey(), signer
}

func writeTestPublicKeyFile(t *testing.T, pub ssh.PublicKey) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "id_ed25519.pub")
	if err := os.WriteFile(path, ssh.MarshalAuthorizedKey(pub), 0600); err != nil {
		t.Fatalf("write public key: %v", err)
	}
	return path
}

func writeTestPrivateKeyFile(t *testing.T, path string, priv ed25519.PrivateKey, passphrase []byte) {
	t.Helper()
	var block *pem.Block
	var err error
	if passphrase == nil {
		block, err = ssh.MarshalPrivateKey(priv, "")
	} else {
		block, err = ssh.MarshalPrivateKeyWithPassphrase(priv, "", passphrase)
	}
	if err != nil {
		t.Fatalf("marshal private key: %v", err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatalf("write private key: %v", err)
	}
}

func TestIdentityFilePublicKey(t *testing.T) {
	priv, pub, _ := generateTestSSHKey(t)

	pubPath := writeTestPublicKeyFile(t, pub)
	if got := identityFilePublicKey(pubPath); !publicKeyEqual(got, pub) {
		t.Fatalf("public key file not parsed: got %v", got)
	}

	privPath := filepath.Join(t.TempDir(), "id_ed25519")
	writeTestPrivateKeyFile(t, privPath, priv, nil)
	if got := identityFilePublicKey(privPath); !publicKeyEqual(got, pub) {
		t.Fatalf("private key file not parsed: got %v", got)
	}

	encryptedPath := filepath.Join(t.TempDir(), "id_ed25519")
	writeTestPrivateKeyFile(t, encryptedPath, priv, []byte("passphrase"))
	if err := os.WriteFile(encryptedPath+".pub", ssh.MarshalAuthorizedKey(pub), 0600); err != nil {
		t.Fatalf("write sibling public key: %v", err)
	}
	if got := identityFilePublicKey(encryptedPath); !publicKeyEqual(got, pub) {
		t.Fatalf("passphrase-protected key did not fall back to .pub sibling: got %v", got)
	}

	if got := identityFilePublicKey(filepath.Join(t.TempDir(), "missing")); got != nil {
		t.Fatalf("missing identity file should return nil, got %v", got)
	}
}

func TestFilterAgentSigners(t *testing.T) {
	privA, pubA, signerA := generateTestSSHKey(t)
	_, pubB, signerB := generateTestSSHKey(t)
	pubAPath := writeTestPublicKeyFile(t, pubA)

	filtered := filterAgentSigners([]ssh.Signer{signerA, signerB}, []string{pubAPath})
	if len(filtered) != 1 || !publicKeyEqual(filtered[0].PublicKey(), pubA) {
		t.Fatalf("expected only the matching agent signer, got %d signers", len(filtered))
	}

	if got := filterAgentSigners([]ssh.Signer{signerA, signerB}, nil); len(got) != 0 {
		t.Fatalf("expected no signers when no identity files are configured, got %d", len(got))
	}

	missingPath := filepath.Join(t.TempDir(), "missing.pub")
	if got := filterAgentSigners([]ssh.Signer{signerA}, []string{missingPath}); len(got) != 0 {
		t.Fatalf("expected no signers for unreadable identity file, got %d", len(got))
	}

	privPath := filepath.Join(t.TempDir(), "id_ed25519")
	writeTestPrivateKeyFile(t, privPath, privA, nil)
	filtered = filterAgentSigners([]ssh.Signer{signerB, signerA}, []string{privPath})
	if len(filtered) != 1 || !publicKeyEqual(filtered[0].PublicKey(), pubA) {
		t.Fatalf("expected private key identity file to match its agent signer, got %d signers", len(filtered))
	}

	if publicKeyEqual(nil, pubA) || publicKeyEqual(pubA, nil) || publicKeyEqual(pubA, pubB) {
		t.Fatalf("publicKeyEqual returned unexpected result")
	}
}

func TestPublicKeyEqualCertificate(t *testing.T) {
	_, pub, _ := generateTestSSHKey(t)
	_, otherPub, _ := generateTestSSHKey(t)
	cert := &ssh.Certificate{
		Key:         pub,
		CertType:    ssh.UserCert,
		KeyId:       "test",
		ValidAfter:  0,
		ValidBefore: ssh.CertTimeInfinity,
	}
	if !publicKeyEqual(cert, pub) {
		t.Fatalf("certificate should match its underlying public key")
	}
	if publicKeyEqual(cert, otherPub) {
		t.Fatalf("certificate should not match an unrelated public key")
	}
}
