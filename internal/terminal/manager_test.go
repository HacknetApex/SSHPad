package terminal

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"

	"golang.org/x/crypto/ssh"
)

// startTestServer 启动一个仅用于测试的最小 SSH 服务端，支持密码认证与交互式 Shell。
func startTestServer(t *testing.T) (string, int) {
	t.Helper()

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("生成主机密钥失败: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatalf("创建签名器失败: %v", err)
	}

	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "tester" && string(pass) == "secret" {
				return nil, nil
			}
			return nil, fmt.Errorf("认证失败")
		},
	}
	cfg.AddHostKey(signer)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go handleTestConn(conn, cfg)
		}
	}()

	addr := listener.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port
}

func handleTestConn(nConn net.Conn, cfg *ssh.ServerConfig) {
	serverConn, chans, reqs, err := ssh.NewServerConn(nConn, cfg)
	if err != nil {
		return
	}
	defer serverConn.Close()
	go ssh.DiscardRequests(reqs)

	for newChan := range chans {
		if newChan.ChannelType() != "session" {
			_ = newChan.Reject(ssh.UnknownChannelType, "仅支持 session")
			continue
		}
		channel, requests, err := newChan.Accept()
		if err != nil {
			return
		}
		go func() {
			for req := range requests {
				switch req.Type {
				case "pty-req", "shell", "window-change":
					if req.WantReply {
						_ = req.Reply(true, nil)
					}
					if req.Type == "shell" {
						_, _ = channel.Write([]byte("test-shell-ready\r\n"))
						go func() { _, _ = io.Copy(channel, channel) }()
					}
				default:
					if req.WantReply {
						_ = req.Reply(false, nil)
					}
				}
			}
		}()
	}
}

func TestManagerStartWriteClose(t *testing.T) {
	host, port := startTestServer(t)

	var mu sync.Mutex
	var output strings.Builder
	mgr := NewManager(func(name string, data ...any) bool {
		if name == "terminal:data" && len(data) == 1 {
			if payload, ok := data[0].(model.TerminalData); ok {
				mu.Lock()
				output.WriteString(payload.Data)
				mu.Unlock()
			}
		}
		return true
	})

	id, err := mgr.Start(model.Connection{
		Host:     host,
		Port:     port,
		Username: "tester",
		AuthType: "password",
		Password: "secret",
	}, 80, 24)
	if err != nil {
		t.Fatalf("启动终端会话失败: %v", err)
	}
	if id == "" {
		t.Fatal("会话 ID 不应为空")
	}

	if err := waitForOutput(&mu, &output, "test-shell-ready", 3*time.Second); err != nil {
		t.Fatalf("未收到 shell 输出: %v", err)
	}

	if err := mgr.Write(id, "echo-ok\r"); err != nil {
		t.Fatalf("写入失败: %v", err)
	}
	if err := waitForOutput(&mu, &output, "echo-ok", 3*time.Second); err != nil {
		t.Fatalf("未收到回显: %v", err)
	}

	if err := mgr.Close(id); err != nil {
		t.Fatalf("关闭会话失败: %v", err)
	}
	mgr.CloseAll()
}

func waitForOutput(mu *sync.Mutex, output *strings.Builder, want string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		mu.Lock()
		content := output.String()
		mu.Unlock()
		if strings.Contains(content, want) {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("超时未找到 %q，当前输出: %s", want, strconv.Quote(output.String()))
}
