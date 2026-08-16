package database

import "time"

type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Avatar       string `json:"avatar"`
}

func (db *DB) CreateUser(username, passwordHash string) (*User, error) {
	res, err := db.conn.Exec(`INSERT INTO users(username,password_hash,created_at) VALUES(?,?,?)`, username, passwordHash, time.Now().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &User{ID: id, Username: username}, nil
}

func (db *DB) GetUserByUsername(username string) (*User, error) {
	u := &User{}
	err := db.conn.QueryRow(`SELECT id,username,password_hash,avatar FROM users WHERE username=?`, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Avatar)
	return u, err
}

func (db *DB) GetUserByID(id int64) (*User, error) {
	u := &User{}
	err := db.conn.QueryRow(`SELECT id,username,password_hash,avatar FROM users WHERE id=?`, id).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Avatar)
	return u, err
}

func (db *DB) UpdateUserAvatar(id int64, avatar string) error {
	_, err := db.conn.Exec(`UPDATE users SET avatar=? WHERE id=?`, avatar, id)
	return err
}
