package calculator

import "fmt"

type Calculator struct {}

func NewCalculator() *Calculator {
	return &Calculator{}
}

func (c Calculator) Add(a, b float64) float64 {
	return a + b
}

func (c Calculator) Sub(a, b float64) float64 {
	return a - b
}

func (c Calculator) Multiply(a, b float64) float64 {
	return a * b
}

func (c Calculator) Divide(a, b float64) float64 {
	return float64(a / b)
}

func (c Calculator) Evaluate(a, b float64, operator string) float64 {
	switch operator {
		case "+":
			return c.Add(a, b)
		case "-":
			return c.Sub(a, b)
		case "*":
			return c.Multiply(a, b)
		case "/":
			return c.Divide(a, b)
		case "(":
			return 0
		case ")":
			return 0
		default:
			fmt.Println("Wrong operator")
			return 0
	}
}
