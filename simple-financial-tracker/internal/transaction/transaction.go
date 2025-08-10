package transaction

import (
	"time"
	"math"

	"simple-financial-tracker/internal/asset"
	"simple-financial-tracker/internal/database"
)

type Transaction struct {
	ID       int       `db:"id"`
	AssetID  int       `db:"asset_id"`
	Date     time.Time `db:"date"`
	Amount   float64   `db:"amount"`
	Comment  string    `db:"comment"`
}

func CreateTransaction(assetID int, amount float64, comment string) (*Transaction, error) {
	query := `INSERT INTO transactions (asset_id, date, amount, comment) VALUES (:asset_id, :date, :amount, :comment)`
	result, err := database.DB.NamedExec(query, map[string]interface{}{
		"asset_id": assetID,
		"date":     time.Now(),
		"amount":   amount,
		"comment":  comment,
	})
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	asset, _ := asset.Find(assetID)
	var new_asset_balance float64
	if math.Signbit(amount) { // true for negative
		new_asset_balance = asset.Balance - math.Abs(amount)
	} else {
		new_asset_balance = asset.Balance + amount
	}
	asset.ChangeBalance(new_asset_balance)

	return &Transaction{
		ID:      int(id),
		AssetID: assetID,
		Date:    time.Now(),
		Amount:  amount,
		Comment: comment,
	}, nil
}

func (transaction Transaction) Delete() error {
	query := `DELETE FROM transactions WHERE id = ?`
	_, err := database.DB.Exec(query, transaction.ID)

	if err == nil {
		asset, _ := asset.Find(transaction.AssetID)
		var new_asset_balance float64
		amount := transaction.Amount
		if math.Signbit(amount) { // true for negative
			new_asset_balance = asset.Balance + math.Abs(amount)
		} else {
			new_asset_balance = asset.Balance - amount
		}
		asset.ChangeBalance(new_asset_balance)
	}
	return err
}

func GetTransactions(assetID int) ([]Transaction, error) {
	var transactions []Transaction
	query := `SELECT id, asset_id, date, amount, comment FROM transactions WHERE asset_id = ? ORDER BY date DESC`
	err := database.DB.Select(&transactions, query, assetID)
	return transactions, err
}
