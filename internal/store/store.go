// Package store 负责连接配置的本地 SQLite 持久化。
package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/secure"

	_ "modernc.org/sqlite"
)

// Store 封装数据库与凭据加密目录。
type Store struct {
	db  *sql.DB
	dir string
}

// New 打开（或创建）本地数据库并完成建表。
func New() (*Store, error) {
	dir, err := appDir()
	if err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dir, "sshgo.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;"); err != nil {
		return nil, err
	}
	s := &Store{db: db, dir: dir}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func appDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "SSHPad")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS connections (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL,
	host        TEXT NOT NULL,
	port        INTEGER NOT NULL,
	username    TEXT NOT NULL,
	auth_type   TEXT NOT NULL,
	password    TEXT NOT NULL DEFAULT '',
	private_key TEXT NOT NULL DEFAULT '',
	passphrase  TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`)
	return err
}

// GetSetting 读取一项应用设置，不存在时返回空字符串。
func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key=?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

// SetSetting 写入（或覆盖）一项应用设置。
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Close 关闭数据库。
func (s *Store) Close() error { return s.db.Close() }

// List 返回连接列表，凭据字段始终为空。
func (s *Store) List(ctx context.Context) ([]model.Connection, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, host, port, username, auth_type, created_at FROM connections ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Connection, 0)
	for rows.Next() {
		var c model.Connection
		if err := rows.Scan(&c.ID, &c.Name, &c.Host, &c.Port, &c.Username, &c.AuthType, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// Save 新增连接，凭据加密后入库。
func (s *Store) Save(ctx context.Context, c model.Connection) (int64, error) {
	password, err := secure.Encrypt(s.dir, c.Password)
	if err != nil {
		return 0, err
	}
	privateKey, err := secure.Encrypt(s.dir, c.PrivateKey)
	if err != nil {
		return 0, err
	}
	passphrase, err := secure.Encrypt(s.dir, c.Passphrase)
	if err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO connections (name, host, port, username, auth_type, password, private_key, passphrase, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.Host, c.Port, c.Username, c.AuthType, password, privateKey, passphrase,
		time.Now().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Update 更新连接；若提交的凭据为空则保留旧值。
func (s *Store) Update(ctx context.Context, c model.Connection) error {
	old, err := s.GetWithSecrets(ctx, c.ID)
	if err != nil {
		return err
	}

	password, err := s.resolveSecret(c.Password, old.Password)
	if err != nil {
		return err
	}
	privateKey, err := s.resolveSecret(c.PrivateKey, old.PrivateKey)
	if err != nil {
		return err
	}
	passphrase, err := s.resolveSecret(c.Passphrase, old.Passphrase)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx,
		`UPDATE connections SET name=?, host=?, port=?, username=?, auth_type=?, password=?, private_key=?, passphrase=? WHERE id=?`,
		c.Name, c.Host, c.Port, c.Username, c.AuthType, password, privateKey, passphrase, c.ID)
	return err
}

func (s *Store) resolveSecret(plain, oldCipher string) (string, error) {
	if plain != "" {
		return secure.Encrypt(s.dir, plain)
	}
	return oldCipher, nil
}

// Delete 删除连接。
func (s *Store) Delete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM connections WHERE id=?`, id)
	return err
}

// GetWithSecrets 返回解密后的完整连接信息，仅供后端建立 SSH 连接使用。
func (s *Store) GetWithSecrets(ctx context.Context, id int64) (model.Connection, error) {
	var c model.Connection
	var password, privateKey, passphrase string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, host, port, username, auth_type, password, private_key, passphrase, created_at
		 FROM connections WHERE id=?`, id).
		Scan(&c.ID, &c.Name, &c.Host, &c.Port, &c.Username, &c.AuthType,
			&password, &privateKey, &passphrase, &c.CreatedAt)
	if err != nil {
		return c, err
	}
	if c.Password, err = secure.Decrypt(s.dir, password); err != nil {
		return c, err
	}
	if c.PrivateKey, err = secure.Decrypt(s.dir, privateKey); err != nil {
		return c, err
	}
	if c.Passphrase, err = secure.Decrypt(s.dir, passphrase); err != nil {
		return c, err
	}
	return c, nil
}
