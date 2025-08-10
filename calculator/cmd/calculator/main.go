package main

import (
	"fmt"
	"strings"
	"strconv"
	"unicode"
	"calculator/pkg/calculator"
)

type TokenType int

const (
	NUMBER TokenType = iota
	OPERATOR
	LEFT_PAREN
	RIGHT_PAREN
)

type Token struct {
	Type TokenType
	Value string
}

func main() {
	input := GetInput();

	operands := []float64{}
	operators := []string{}

	tokens := tokenize(input)

	for _, token := range tokens {
		if token.Type == NUMBER {
			val, err := strconv.ParseFloat(token.Value, 64)
			if err != nil {
				fmt.Println("Cannot parse string into float64")
				continue
			}
			operands = append(operands, val)
		} else if token.Type == LEFT_PAREN {
			operators = append(operators, token.Value)
		} else if token.Type == RIGHT_PAREN {
			// Process operators until we find the matching left parenthesis
			for len(operators) > 0 && len(operands) >= 2 {
				topOp := operators[len(operators)-1]
				if topOp == "(" {
					break
				}
				operators = operators[:len(operators)-1]

				op2 := operands[len(operands)-1]
				op1 := operands[len(operands)-2]
				operands = operands[:len(operands)-2]

				result := evaluate(op1, op2, topOp)
				operands = append(operands, result)
			}
			// Remove the left parenthesis
			if len(operators) > 0 && operators[len(operators)-1] == "(" {
				operators = operators[:len(operators)-1]
			}
		} else if token.Type == OPERATOR {
			presedence := GetPrecedence(token.Value)
			// Process operators with higher or equal precedence
			for len(operators) > 0 && len(operands) >= 2 {
				topOp := operators[len(operators)-1]
				if topOp == "(" {
					break
				}
				topPrecedence := GetPrecedence(topOp)

				if topPrecedence < presedence {
					break
				}

				// Pop operator and operands, evaluate
				operators = operators[:len(operators)-1]
				op2 := operands[len(operands)-1]
				op1 := operands[len(operands)-2]
				operands = operands[:len(operands)-2]

				result := evaluate(op1, op2, topOp)
				operands = append(operands, result)
			}
			// Add current operator
			operators = append(operators, token.Value)
		}
	}

	// Process remaining operators
	for len(operators) > 0 && len(operands) >= 2 {
		topOp := operators[len(operators)-1]
		operators = operators[:len(operators)-1]

		op2 := operands[len(operands)-1]
		op1 := operands[len(operands)-2]
		operands = operands[:len(operands)-2]

		result := evaluate(op1, op2, topOp)
		operands = append(operands, result)
	}

	if len(operands) > 0 {
		fmt.Printf("Result: %f\n", operands[0])
	}
}

func tokenize(expression string) []Token {
	var tokens []Token
	expression = strings.ReplaceAll(expression, "", " ")

	i := 0
	for i < len(expression) {
		char := expression[i]

		if unicode.IsDigit(rune(char)) || rune(char) == '.' {
			numStart := i
			for i < len(expression) && (unicode.IsDigit(rune(expression[i])) || expression[i] == '.') {
				i++
			}
			tokens = append(tokens, Token{
				Type: NUMBER,
				Value: expression[numStart:i],
			})
			continue
		}

		if char == '+' || char == '-' || char == '*' || char == '/' {
			tokens = append(tokens, Token{
				Type: OPERATOR,
				Value: string(char),
			})
		} else if char == '(' {
			tokens = append(tokens, Token{
				Type: LEFT_PAREN,
				Value: string(char),
			})
		} else if char == ')' {
			tokens = append(tokens, Token{
				Type: RIGHT_PAREN,
				Value: string(char),
			})
		}

		i++
	}
	return tokens
}

func IsOperator(token string) bool {
	if token == "+" || token == "-" || token == "*" || token == "/" {
		return true
	}
	return false
}

func GetPrecedence(operator string) int {
	var value int
	if operator == "+" || operator == "-" {
		value = 1
	} else if operator == "*" || operator == "/" {
		value = 2
	} else if operator == "(" || operator == ")" {
		value = 0
	}

	return value
}

func evaluate(op1, op2 float64, operator string) float64 {
	c := calculator.NewCalculator()
	return c.Evaluate(op1, op2, operator)
}

func GetInput() string {
	var value string
	fmt.Println("Type expression: ")
	fmt.Scan(&value)
	return value
}
