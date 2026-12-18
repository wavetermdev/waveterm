package remote

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kballard/go-shellquote"
	"github.com/kevinburke/ssh_config"
	"github.com/wavetermdev/waveterm/pkg/util/utilfn"
	"github.com/wavetermdev/waveterm/pkg/wavebase"
	"github.com/wavetermdev/waveterm/pkg/wconfig"
	"golang.org/x/crypto/ssh"
)

type proxyConfig struct {
	command      string
	hostKeyAlias string
	strict       bool
}

// Include、Match、ProxyJump との優先順位は OpenSSH に解決させる。
func readProxyConfig(ctx context.Context, opts *SSHOpts, args ...string) (*wconfig.ConnKeywords, *proxyConfig, error) {
	args = append(args, "-G")
	if opts.SSHUser != "" {
		args = append(args, "-l", opts.SSHUser)
	}
	if opts.SSHPort != "" {
		args = append(args, "-p", opts.SSHPort)
	}
	args = append(args, "--", opts.SSHHost)
	cmd := exec.CommandContext(ctx, "ssh", args...)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if err != nil {
		return nil, nil, fmt.Errorf("resolving ProxyCommand with ssh -G: %w", err)
	}
	k := &wconfig.ConnKeywords{}
	values := make(map[string]string)
	for line := range strings.SplitSeq(string(out), "\n") {
		key, value, ok := strings.Cut(strings.TrimSuffix(line, "\r"), " ")
		if !ok {
			continue
		}
		if key == "identityfile" {
			k.SshIdentityFile = append(k.SshIdentityFile, value)
		}
		values[key] = value
	}
	if values["proxycommand"] == "" || strings.EqualFold(values["proxycommand"], "none") {
		return nil, nil, errors.New("no active ProxyCommand in ssh -G output")
	}
	if values["hostname"] == "" || values["port"] == "" || values["user"] == "" {
		return nil, nil, errors.New("incomplete SSH destination in ssh -G output")
	}
	enabled := func(key string) bool { return values[key] == "yes" || values[key] == "true" }
	if enabled("proxyusefdpass") {
		return nil, nil, errors.New("ProxyUseFdpass is unsupported")
	}
	k.SshHostName = utilfn.Ptr(values["hostname"])
	k.SshPort = utilfn.Ptr(values["port"])
	k.SshUser = utilfn.Ptr(values["user"])
	k.SshBatchMode = utilfn.Ptr(enabled("batchmode"))
	k.SshIdentitiesOnly = utilfn.Ptr(enabled("identitiesonly"))
	k.SshAddKeysToAgent = utilfn.Ptr(enabled("addkeystoagent"))
	k.SshKbdInteractiveAuthentication = utilfn.Ptr(enabled("kbdinteractiveauthentication"))
	k.SshPasswordAuthentication = utilfn.Ptr(enabled("passwordauthentication"))
	pubkey := values["pubkeyauthentication"]
	k.SshPubkeyAuthentication = utilfn.Ptr(enabled("pubkeyauthentication") || pubkey == "host-bound" || pubkey == "unbound")
	pref := values["preferredauthentications"]
	if pref == "" {
		pref = ssh_config.Default("PreferredAuthentications")
	}
	k.SshPreferredAuthentications = strings.Split(pref, ",")
	agent := values["identityagent"]
	switch agent {
	case "", "SSH_AUTH_SOCK":
		agent = os.Getenv("SSH_AUTH_SOCK")
	case "none":
		agent = ""
	default:
		agent, err = wavebase.ExpandHomeDir(agent)
		if err != nil {
			return nil, nil, err
		}
	}
	k.SshIdentityAgent = &agent
	k.SshUserKnownHostsFile = proxyKnownHostsFiles(values["userknownhostsfile"])
	k.SshGlobalKnownHostsFile = proxyKnownHostsFiles(values["globalknownhostsfile"])
	// ssh -G が小文字化した別名を、鍵ファイルに記載された元の表記に戻す。
	alias := values["hostkeyalias"]
	if strings.EqualFold(alias, opts.SSHHost) {
		alias = opts.SSHHost
	}
	return k, &proxyConfig{command: values["proxycommand"], hostKeyAlias: alias, strict: enabled("stricthostkeychecking")}, nil
}

// ssh -G は空白入りのファイル名を引用符なしで出力する。
func proxyKnownHostsFiles(value string) []string {
	if value == "none" || value == "" {
		return nil
	}
	if _, err := os.Stat(value); err == nil {
		return []string{value}
	}
	files := strings.Fields(value)
	for _, file := range files {
		if !filepath.IsAbs(file) && !strings.HasPrefix(file, "~/") {
			return []string{value}
		}
	}
	return files
}

// 引数を分割してから置換し、接続先の文字列をシェルで再解釈しない。
func proxyCommandArgs(command, original string, target SSHOpts) ([]string, error) {
	args, err := shellquote.Split(command)
	if err != nil || len(args) == 0 || args[0] == "" || strings.EqualFold(args[0], "none") || strings.Contains(args[0], "%") {
		return nil, errors.New("invalid ProxyCommand executable or quoting")
	}
	tokens := map[byte]string{'%': "%", 'h': target.SSHHost, 'n': original, 'p': target.SSHPort, 'r': target.SSHUser}
	for i, arg := range args[1:] {
		var word strings.Builder
		for {
			part, rest, found := strings.Cut(arg, "%")
			word.WriteString(part)
			if !found {
				break
			}
			if rest == "" {
				return nil, errors.New("trailing % in ProxyCommand")
			}
			value, ok := tokens[rest[0]]
			if !ok {
				return nil, errors.New("unknown ProxyCommand token")
			}
			word.WriteString(value)
			arg = rest[1:]
		}
		args[i+1] = word.String()
	}
	return args, nil
}

func connectWithProxy(ctx context.Context, k *wconfig.ConnKeywords, debug *ConnectionDebugInfo, proxy *proxyConfig) (*ssh.Client, error) {
	if debug.CurrentClient != nil || len(k.SshProxyJump) != 0 {
		return nil, errors.New("cannot combine ProxyCommand with an existing SSH hop or ssh:proxyjump")
	}
	target := SSHOpts{SSHHost: *k.SshHostName, SSHPort: *k.SshPort, SSHUser: *k.SshUser}
	args, err := proxyCommandArgs(proxy.command, debug.NextOpts.SSHHost, target)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(target.SSHHost, target.SSHPort)
	keyAddr := addr
	if proxy.hostKeyAlias != "" {
		// HostKeyAlias は接続ポートにかかわらず known_hosts の名前そのものを指す。
		keyAddr = net.JoinHostPort(proxy.hostKeyAlias, "22")
	}
	config, err := createClientConfig(ctx, k, debug, keyAddr, proxy.strict)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := startProxyCommand(exec.Command(args[0], args[1:]...), addr)
	if err != nil {
		return nil, fmt.Errorf("starting ProxyCommand: %w", err)
	}
	// 接続確立後はリクエストの終了でプロキシを止めない。
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	client, err := handshakeSSH(ctx, conn, keyAddr, config)
	if !stop() {
		conn.Close()
		return nil, ctx.Err()
	}
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("SSH over ProxyCommand: %w", err)
	}
	return client, nil
}

type proxyAddr string

func (a proxyAddr) Network() string { return "proxycommand" }
func (a proxyAddr) String() string  { return string(a) }

type proxyConn struct {
	reader, writer *os.File
	process        *os.Process
	addr           proxyAddr
	once           sync.Once
}

func startProxyCommand(cmd *exec.Cmd, addr string) (*proxyConn, error) {
	in, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer in.Close()
	reader, out, err := os.Pipe()
	if err != nil {
		writer.Close()
		return nil, err
	}
	defer out.Close()
	cmd.Stdin, cmd.Stdout = in, out
	if err := cmd.Start(); err != nil {
		reader.Close()
		writer.Close()
		return nil, err
	}
	// SSH クライアントが切断された場合も、子プロセスを必ず回収する。
	go cmd.Wait()
	return &proxyConn{reader: reader, writer: writer, process: cmd.Process, addr: proxyAddr(addr)}, nil
}

func (c *proxyConn) Read(p []byte) (int, error)         { return c.reader.Read(p) }
func (c *proxyConn) Write(p []byte) (int, error)        { return c.writer.Write(p) }
func (c *proxyConn) LocalAddr() net.Addr                { return proxyAddr("local") }
func (c *proxyConn) RemoteAddr() net.Addr               { return c.addr }
func (c *proxyConn) SetReadDeadline(t time.Time) error  { return c.reader.SetReadDeadline(t) }
func (c *proxyConn) SetWriteDeadline(t time.Time) error { return c.writer.SetWriteDeadline(t) }
func (c *proxyConn) SetDeadline(t time.Time) error {
	return errors.Join(c.SetReadDeadline(t), c.SetWriteDeadline(t))
}
func (c *proxyConn) Close() error {
	var err error
	c.once.Do(func() {
		c.process.Kill()
		err = errors.Join(c.reader.Close(), c.writer.Close())
	})
	return err
}
