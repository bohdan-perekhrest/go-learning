package asset

import (
	"simple-financial-tracker/internal/database"
)

type Currency string

const (
	USD Currency = "USD"
	UAH 				 = "UAH"
	EUR 				 = "EUR"
)

type Asset struct {
	ID       int     `db:"id"`
	Name     string  `db:"name"`
	Balance  float64 `db:"balance"`
	Currency string  `db:"currency"`
}

func CreateAsset(name string, balance float64, currency string) (*Asset, error) {
	query := `INSERT INTO assets (name, balance, currency) VALUES (:name, :balance, :currency)`
	result, err := database.DB.NamedExec(query, map[string]interface{}{
		"name":     name,
		"balance":  balance,
		"currency": currency,
	})
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &Asset{ID: int(id), Name: name, Balance: balance, Currency: currency}, nil
}

func Find(id int) (Asset, error) {
	var asset Asset
	query := `SELECT id, name, balance, currency FROM assets WHERE id = ?`
	err := database.DB.Get(&asset, query, id)
	return asset, err
}

func (asset Asset) Delete() error {
	query := `DELETE FROM assets WHERE id = ?`
	_, err := database.DB.Exec(query, asset.ID)
	return err
}

func (asset *Asset) ChangeBalance(balance float64) error {
	query := `UPDATE assets SET balance = ? WHERE id = ?`
	_, err := database.DB.Exec(query, balance, asset.ID)
	if err == nil {
		asset.Balance = balance
	}
	return err
}

func GetAssets() ([]Asset, error) {
	var assets []Asset
	query := `SELECT id, name, balance, currency FROM assets`
	err := database.DB.Select(&assets, query)
	return assets, err
}
