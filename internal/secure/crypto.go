// Package secure 提供基于本机密钥文件的对称加密，用于保护保存的 SSH 凭据。
package secure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

const keyFileName = "secret.key"

var (
	keyOnce sync.Once
	keyData []byte
	keyErr  error
)

// LoadKey 从指定目录读取或生成本机加密密钥。
func LoadKey(dir string) ([]byte, error) {
	keyOnce.Do(func() {
		path := filepath.Join(dir, keyFileName)
		if data, err := os.ReadFile(path); err == nil && len(data) == 32 {
			keyData = data
			return
		}
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			keyErr = err
			return
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			keyErr = err
			return
		}
		if err := os.WriteFile(path, key, 0o600); err != nil {
			keyErr = err
			return
		}
		keyData = key
	})
	return keyData, keyErr
}

// Encrypt 使用 AES-GCM 加密明文，返回 base64 字符串。空字符串原样返回。
func Encrypt(dir, plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	key, err := LoadKey(dir)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt 解密由 Encrypt 生成的密文。空字符串原样返回。
func Decrypt(dir, encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	key, err := LoadKey(dir)
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("密文格式错误")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
