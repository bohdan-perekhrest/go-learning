package page

import (
	"fmt"
	"log"
	"bufio"
	"os"

	"simple-financial-tracker/internal/asset"
	"simple-financial-tracker/internal/transaction"
)

type PageType int

const (
	AssetsPageType PageType = iota
	AssetDetailsPageType
	TransactionsPageType
)

type Page struct {
	Type               PageType
	SelectedIndex    	 int
	SelectedAssetID  	 *int
	TotalCount       	 int
	CachedAssets       []asset.Asset
	CachedTransactions map[int][]transaction.Transaction
}

func (p *Page) ChangePage(value PageType) {
	p.Type = value
	if p.Type == TransactionsPageType {
		p.SelectedAssetID = &p.CachedAssets[p.SelectedIndex].ID
	}
	p.SelectedIndex = 0
}

func (p *Page) ChangeTotalCount(count int) {
	p.TotalCount = count
}

func (p *Page) GetAssets() []asset.Asset {
 	var assets []asset.Asset
	if p.CachedAssets == nil {
		var err error
		assets, err = asset.GetAssets()
		if err != nil {
			fmt.Printf("Error loading assets: %v\r\n", err)
			return nil
		}
		p.CachedAssets = assets
	}
	assets = p.CachedAssets
	return assets
}

func (p *Page) CacheTransactions(assetID int, transactions []transaction.Transaction) {
	if p.CachedTransactions == nil {
		p.CachedTransactions = make(map[int][]transaction.Transaction)
	}
	p.CachedTransactions[assetID] = transactions
}

func (p *Page) GetTransactions(assetID int) []transaction.Transaction {
	var transactions []transaction.Transaction
	if p.CachedTransactions == nil {
		var err error
		transactions, err = transaction.GetTransactions(*p.SelectedAssetID)
		if err != nil {
			fmt.Printf("Error loading transactions: %v\r\n", err)
			return nil
		}
		p.CacheTransactions(*p.SelectedAssetID, transactions)
	}
	transactions = p.CachedTransactions[assetID]
	return transactions
}

func (p *Page) RenderPage() {
	switch p.Type {
	case AssetsPageType:
		fmt.Print("Financial Tracker - Assets\r\n")

		assets := p.GetAssets()
		if len(assets) > 0 {
			fmt.Print("List of Assets:\r\n")
			for i, asset := range assets {
				prefix := "  "
				if i == p.SelectedIndex {
					prefix = "→ "
				}
				fmt.Printf("%s%-4d Name: %s, Balance: %.2f %s\r\n", prefix, i, asset.Name, asset.Balance, asset.Currency)
			}
		} else {
			fmt.Print("You do not have any assets\r\n")
		}

		p.ChangeTotalCount(len(assets))
	case AssetDetailsPageType:
		// TODO: asset details logic
	case TransactionsPageType:
		fmt.Print("Financial Tracker - Transactions\r\n")

		if p.SelectedAssetID == nil {
			fmt.Print("No asset selected\r\n")
			return
		}

		transactions := p.GetTransactions(*p.SelectedAssetID)
		if len(transactions) > 0 {
			fmt.Print("List of Transactions:\r\n")
			for i, transaction := range transactions {
				prefix := "  "
				if i == p.SelectedIndex {
					prefix = "→ "
				}
				fmt.Printf("%s%-4d Date: %s, Amount: %.2f, Comment: %s\r\n", prefix, i, transaction.Date, transaction.Amount, transaction.Comment)
			}
		} else {
			fmt.Print("You do not have any transactions\r\n")
		}
		p.ChangeTotalCount(len(transactions))
	}
}

func (p *Page) CreateEntity() {
	switch p.Type {
	case AssetsPageType:
		var balance float64
		var currency string
		fmt.Print("Enter asset name: ")
		reader := bufio.NewReader(os.Stdin)
		name, err := reader.ReadString('\n')
		fmt.Print("Enter asset balance: ")
		fmt.Scan(&balance)
		fmt.Print("Enter asset currency: ")
		fmt.Scan(&currency)
		asset, err := asset.CreateAsset(name, balance, currency)
		if err == nil {
			p.CachedAssets = append(p.CachedAssets, *asset)
		}
	case TransactionsPageType:
		var amount float64
		fmt.Print("Enter transaction amount: ")
		fmt.Scan(&amount)
		fmt.Print("Enter transaction comment: ")
		reader := bufio.NewReader(os.Stdin)
		comment, err := reader.ReadString('\n')
		transaction, err := transaction.CreateTransaction(*p.SelectedAssetID, amount, comment)
		if err == nil {
			p.CachedTransactions[*p.SelectedAssetID] = append(p.CachedTransactions[*p.SelectedAssetID], *transaction)
			p.CachedAssets = nil
		}
	default:
		log.Printf("Create Entity is not supported for this type: %T", p.Type)
	}
}

func (p *Page) DeleteEntity() {
	var answer string
	fmt.Print("Are you sure you want to delete [Y/n]: ")
	fmt.Scan(&answer)
	if answer != "Y" && answer != "y" {
		return
	}
	switch p.Type {
	case AssetsPageType:
		err := p.CachedAssets[p.SelectedIndex].Delete()
		if err == nil {
			p.CachedAssets = append(p.CachedAssets[:p.SelectedIndex], p.CachedAssets[p.SelectedIndex+1:]...)
			p.SelectedIndex = 0
		}
	case TransactionsPageType:
		log.Print(p.SelectedIndex)
		err := p.CachedTransactions[*p.SelectedAssetID][p.SelectedIndex].Delete()
		if err == nil {
			p.CachedTransactions = nil
			p.CachedAssets = nil
			p.SelectedIndex = 0
		}
	default:
		log.Printf("Create Entity is not supported for this type: %T", p.Type)
	}
}
