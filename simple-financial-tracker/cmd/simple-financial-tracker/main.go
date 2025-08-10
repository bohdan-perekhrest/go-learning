package main

import (
	"fmt"
	"log"
	"os"

	"simple-financial-tracker/internal/page"
	"simple-financial-tracker/internal/database"

	"golang.org/x/term"
)

// starts CLI
// shows list of assets(name, balance, currency) and All statistic(balance for all assets converted to USD currency) or ask to create new one
// after creation again show list of assets and ask to select one of them (start with inputing integers, then maybe add some interface like selecting)
// Asset details: shows data of asset(name, balance, currency) and select(create new transaction, list of transactions)
// Transactions List: shows transactions(date, amount, balance before, balance after, comment) then maybe add ability to use select on transactions and add hotkeys for deleting, editing

func handleInput(p *page.Page, oldState *term.State) int {
	// Read a single byte from stdin
	buf := make([]byte, 1)
	_, err := os.Stdin.Read(buf)
	if err != nil {
		log.Fatal(err)
	}

	switch buf[0] {
	case 'k':
		if p.SelectedIndex > 0 {
			p.SelectedIndex--
		}
		return 0
	case 'j':
		if p.SelectedIndex < p.TotalCount-1 {
			p.SelectedIndex++
		}
		return 0
	case 'l':
		if p.Type == page.AssetsPageType && p.TotalCount > 0 {
			p.ChangePage(page.TransactionsPageType)
		}
		return 0
	case 'h':
		if p.Type == page.TransactionsPageType {
			p.ChangePage(page.AssetsPageType)
		}
		return 0
	case 'c', 'C':
		term.Restore(int(os.Stdin.Fd()), oldState)

		p.CreateEntity()

		// Put terminal back in raw mode
		newState, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err != nil {
			log.Fatal(err)
		}
		*oldState = *newState
		return 0
	case 'd', 'D':
		term.Restore(int(os.Stdin.Fd()), oldState)

		p.DeleteEntity()

		// Put terminal back in raw mode
		newState, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err != nil {
			log.Fatal(err)
		}
		*oldState = *newState
		return 0
	case 'q', 'Q':
		return -1 // exit
	case 27: // ESC key
		return -1 // exit
	}

	return 0 // continue
}

func main() {
	// Put terminal in raw mode
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		log.Fatal(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	database.InitDB()
	defer database.CloseDB()

	p := page.Page{Type: page.AssetsPageType, SelectedIndex: 0}
	for {
		fmt.Print("\033[H\033[2J")
		p.RenderPage()

		result := handleInput(&p, oldState)
		if result == -1 {
			break
		}
	}
}
