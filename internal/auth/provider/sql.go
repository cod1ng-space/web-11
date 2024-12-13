package provider

import (
	"database/sql"
	"errors"
)

func (p *Provider) CheckLoginExit(msg string) (bool, error) {
	// Получаем одно сообщение из таблицы login
	err := p.conn.QueryRow("SELECT login FROM user_data WHERE login = $1 LIMIT 1", msg).Scan(&msg)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (p *Provider) InsertUserData(username, password string) error {
	_, err := p.conn.Exec("INSERT INTO user_data(login, password) VALUES($1, $2)", username, password)
	if err != nil {
		return err
	}
	return nil
}

func (p *Provider) CheckUserData(username, password string) (bool, error) {
	var msg string

	// Проверяем данные пользователя на корректность
	err := p.conn.QueryRow("SELECT login FROM user_data WHERE login = $1 AND password = $2 LIMIT 1", username, password).Scan(&msg)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}
