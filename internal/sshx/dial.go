// Package sshx 封装 SSH 连通性探测、认证与终端会话。
package sshx

import (
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"

	"golang.org/x/crypto/ssh"
)

// TestConnectivity 对目标 host:port 做 TCP 探测。
func TestConnectivity(host string, port int) model.ConnectivityResult {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return model.ConnectivityResult{OK: false, Message: "无法连接到 " + addr + "：" + err.Error()}
	}
	_ = conn.Close()
	return model.ConnectivityResult{OK: true, Message: "TCP 连接正常"}
}

func buildConfig(c model.Connection) (*ssh.ClientConfig, error) {
	auth := make([]ssh.AuthMethod, 0, 2)
	switch c.AuthType {
	case "key":
		if c.PrivateKey == "" {
			return nil, fmt.Errorf("私钥内容为空")
		}
		var signer ssh.Signer
		var err error
		if c.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(c.PrivateKey), []byte(c.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(c.PrivateKey))
		}
		if err != nil {
			return nil, fmt.Errorf("解析私钥失败：%w", err)
		}
		auth = append(auth, ssh.PublicKeys(signer))
	default:
		auth = append(auth, ssh.Password(c.Password))
	}
	return &ssh.ClientConfig{
		User:            c.Username,
		Auth:            auth,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         15 * time.Second,
	}, nil
}

// Dial 建立到目标服务器的 SSH 连接。
func Dial(c model.Connection) (*ssh.Client, error) {
	cfg, err := buildConfig(c)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	client, err := ssh.Dial("tcp", addr, cfg)
	if err != nil {
		return nil, fmt.Errorf("SSH 连接失败：%w", err)
	}
	return client, nil
}
