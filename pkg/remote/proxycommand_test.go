package remote

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wavetermdev/waveterm/pkg/wconfig"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func TestProxyCommandArgs(t *testing.T) {
	opts := SSHOpts{SSHHost: "dev.example", SSHUser: "alice", SSHPort: "2222"}
	args, err := proxyCommandArgs(`'/opt/bin/my proxy' -W "[%h]:%p" %r@jump %n %%h "%h %p"`, "work", opts)
	want := []string{"/opt/bin/my proxy", "-W", "[dev.example]:2222", "alice@jump", "work", "%h", "dev.example 2222"}
	if err != nil || !slices.Equal(args, want) {
		t.Fatalf("got %q, %v, want %q", args, err, want)
	}
	opts.SSHUser = "two words %h"
	args, err = proxyCommandArgs("proxy %r", "work", opts)
	if err != nil || !slices.Equal(args, []string{"proxy", opts.SSHUser}) {
		t.Fatalf("token was expanded or split twice: %q, %v", args, err)
	}
	for _, cmd := range []string{"", "none", "'unclosed", "nc %x", "nc %", "%h proxy"} {
		if _, err := proxyCommandArgs(cmd, "work", opts); err == nil {
			t.Errorf("accepted %q", cmd)
		}
	}
}

func TestProxyCommandConfig(t *testing.T) {
	if _, err := exec.LookPath("ssh"); err != nil {
		t.Skip("OpenSSH unavailable")
	}
	dir := t.TempDir()
	include := filepath.Join(dir, "ssh config")
	config := filepath.Join(dir, "config")
	hosts := filepath.Join(dir, "known hosts")
	for path, data := range map[string]string{
		config: "Include \"" + filepath.ToSlash(include) + "\"\n",
		include: fmt.Sprintf(`Host work
  HostName dev.example
  User alice
  Port 2222
  StrictHostKeyChecking yes
  HostKeyAlias pinned
  UserKnownHostsFile "%s"
  ProxyCommand=nc %%h %%p
  ProxyJump ignored
Host jump
  ProxyJump gateway
  ProxyCommand ignored
Host disabled
  ProxyCommand none
Host fdpass
  ProxyCommand nc %%h %%p
  ProxyUseFdpass yes
`, filepath.ToSlash(hosts)),
		hosts: "",
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	settings, proxy, err := readProxyConfig(t.Context(), &SSHOpts{SSHHost: "work"}, "-F", config)
	if err != nil {
		t.Fatal(err)
	}
	if proxy.command != "nc %h %p" || proxy.hostKeyAlias != "pinned" || !proxy.strict ||
		*settings.SshHostName != "dev.example" || *settings.SshUser != "alice" || *settings.SshPort != "2222" ||
		!slices.Equal(settings.SshUserKnownHostsFile, []string{filepath.ToSlash(hosts)}) || len(settings.SshProxyJump) != 0 {
		t.Fatalf("unexpected config: %+v, %+v", settings, proxy)
	}
	overrides := &SSHOpts{SSHHost: "work", SSHUser: "bob", SSHPort: "2200"}
	settings, _, err = readProxyConfig(t.Context(), overrides, "-F", config)
	if err != nil || *settings.SshUser != "bob" || *settings.SshPort != "2200" {
		t.Fatalf("explicit SSH options lost: %+v, %v", settings, err)
	}
	for _, name := range []string{"jump", "disabled", "fdpass"} {
		if _, _, err := readProxyConfig(t.Context(), &SSHOpts{SSHHost: name}, "-F", config); err == nil {
			t.Errorf("unexpectedly allowed proxy for %s", name)
		}
	}
}

func TestProxyCommandSSH(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	wrongKey, err := ssh.NewPublicKey(other)
	if err != nil {
		t.Fatal(err)
	}
	hosts := filepath.Join(t.TempDir(), "known_hosts")
	keys := knownhosts.Line([]string{"pinned"}, signer.PublicKey()) + "\n" + knownhosts.Line([]string{"changed"}, wrongKey) + "\n"
	if err := os.WriteFile(hosts, []byte(keys), 0600); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		srv := &ssh.ServerConfig{NoClientAuth: true}
		srv.AddHostKey(signer)
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			conn, _, reqs, err := ssh.NewServerConn(c, srv)
			if err != nil {
				c.Close()
				continue
			}
			ssh.DiscardRequests(reqs)
			conn.Close()
		}
	}()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	user := "alice"
	k := &wconfig.ConnKeywords{
		SshHostName: &host, SshPort: &port, SshUser: &user,
		SshUserKnownHostsFile: []string{hosts}, SshGlobalKnownHostsFile: []string{hosts},
	}
	helper := "'" + filepath.ToSlash(program) + "' -test.run=^TestProxyHelper$ -- wave-test-proxy "
	proxy := &proxyConfig{command: helper + "%h %p", hostKeyAlias: "pinned", strict: true}
	debug := &ConnectionDebugInfo{NextOpts: &SSHOpts{SSHHost: "work"}}
	connect := func(ctx context.Context) (*ssh.Client, error) {
		return connectWithProxy(ctx, k, debug, proxy)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	client, err := connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	defer client.Close()
	if client.RemoteAddr().String() != ln.Addr().String() {
		t.Fatal(client.RemoteAddr())
	}
	if _, _, err := client.SendRequest("probe", true, nil); err != nil {
		t.Fatal(err)
	}
	client.Close()
	for _, alias := range []string{"unknown", "changed"} {
		proxy.hostKeyAlias = alias
		bad, err := connect(t.Context())
		if err == nil {
			bad.Close()
			t.Fatalf("accepted %s key under strict checking", alias)
		}
		var keyErr *knownhosts.KeyError
		if !errors.As(err, &keyErr) || (len(keyErr.Want) > 0) != (alias == "changed") {
			t.Fatalf("unexpected %s key error: %v", alias, err)
		}
	}

	proxy.command = helper + "wait"
	timeout, stop := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer stop()
	if _, err := connect(timeout); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected handshake cancellation, got %v", err)
	}
	proxy.command = helper + "exit"
	if _, err := connect(t.Context()); err == nil {
		t.Fatal("accepted failed proxy")
	}
	k.SshProxyJump = []string{"jump"}
	if _, err := connect(t.Context()); err == nil || !strings.Contains(err.Error(), "proxyjump") {
		t.Fatal(err)
	}
}

func TestProxyHelper(t *testing.T) {
	i := slices.Index(os.Args, "wave-test-proxy")
	if i < 0 {
		return
	}
	args := os.Args[i+1:]
	if len(args) == 1 && args[0] == "wait" {
		time.Sleep(10 * time.Second)
	}
	if len(args) != 2 {
		os.Exit(1)
	}
	conn, err := net.Dial("tcp", net.JoinHostPort(args[0], args[1]))
	if err != nil {
		os.Exit(1)
	}
	go func() { io.Copy(conn, os.Stdin); conn.Close() }()
	io.Copy(os.Stdout, conn)
	os.Exit(0)
}
