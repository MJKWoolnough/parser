package parser_test

import (
	"fmt"
	"strings"

	"vimagination.zapto.org/parser"
)

func ExampleNewByteTokeniser() {
	p := parser.NewByteTokeniser([]byte("Hello, World!"))
	alphaNum := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	p.AcceptRun(alphaNum)
	word := p.Get()
	fmt.Println("got word:", word)

	p.ExceptRun(alphaNum)
	p.Get()

	p.AcceptRun(alphaNum)
	word = p.Get()
	fmt.Println("got word:", word)
	// Output:
	// got word: Hello
	// got word: World
}

func ExampleNewStringTokeniser() {
	p := parser.NewStringTokeniser("Hello, World!")
	alphaNum := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	p.AcceptRun(alphaNum)
	word := p.Get()
	fmt.Println("got word:", word)

	p.ExceptRun(alphaNum)
	p.Get()

	p.AcceptRun(alphaNum)
	word = p.Get()
	fmt.Println("got word:", word)
	// Output:
	// got word: Hello
	// got word: World
}

func ExampleNewReaderTokeniser() {
	p := parser.NewReaderTokeniser(strings.NewReader("Hello, World!"))
	alphaNum := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	p.AcceptRun(alphaNum)
	word := p.Get()
	fmt.Println("got word:", word)

	p.ExceptRun(alphaNum)
	p.Get()

	p.AcceptRun(alphaNum)
	word = p.Get()
	fmt.Println("got word:", word)
	// Output:
	// got word: Hello
	// got word: World
}

func ExampleTokeniser_Accept() {
	p := parser.NewStringTokeniser("Hello, World!")
	p.Accept("HIJ")
	p.Accept("abcde")
	p.Accept("lL")
	p.Accept("lL")
	p.Accept("o")

	fmt.Println(p.Get())

	// Output:
	// Hello
}

func ExampleTokeniser_AcceptRun() {
	p := parser.NewStringTokeniser("8754339ABC")
	p.AcceptRun("01234567890")

	fmt.Println(p.Get())

	// Output:
	// 8754339
}

func ExampleTokeniser_AcceptRune() {
	p := parser.NewStringTokeniser("世界")
	p.AcceptRune('界')
	p.AcceptRune('世')

	fmt.Println(p.Get())

	// Output:
	// 世
}

func ExampleTokeniser_AcceptString() {
	p := parser.NewStringTokeniser("ABCDEFGHIJKLMNOPQRSTUVWXYZ")

	fmt.Println(p.AcceptString("ABCDEZ", false))

	fmt.Println(p.Get())

	// Output:
	// 5
	// ABCDE
}

func ExampleTokeniser_AcceptWord() {
	p := parser.NewStringTokeniser("Hello World!")

	fmt.Println(p.AcceptWord([]string{
		"Help",
		"Hello",
		"Goodbye",
	}, false))

	p.Except("")

	fmt.Println(p.AcceptWord([]string{
		"WORLD",
		"ME",
		"EVERYBODY",
	}, false))

	fmt.Println(p.AcceptWord([]string{
		"WORLD",
		"ME",
		"EVERYBODY",
	}, true))

	fmt.Println(p.Get())

	// Output:
	// Hello
	//
	// World
	// Hello World
}

func ExampleTokeniser_Except() {
	p := parser.NewStringTokeniser("Hello, World!")
	p.Except("l")
	p.Except("l")
	p.Except("l")
	p.Except("l")
	p.Except("l")

	fmt.Println(p.Get())

	// Output:
	// He
}

func ExampleTokeniser_ExceptRun() {
	p := parser.NewStringTokeniser("Hello, World!")
	p.ExceptRun("r")

	fmt.Println(p.Get())

	// Output:
	// Hello, Wo
}

func ExampleTokeniser_Get() {
	p := parser.NewStringTokeniser("Hello World!")
	p.ExceptRun(" ")

	fmt.Println(p.Get())

	p.ExceptRun("!")

	fmt.Println(p.Get())

	// Output:
	// Hello
	//  World
}

func ExampleTokeniser_Next() {
	p := parser.NewStringTokeniser("Hello World!")
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())

	fmt.Println(p.Get())

	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())

	fmt.Println(p.Get())

	// Output:
	// 72
	// 101
	// 108
	// 108
	// 111
	// Hello
	// 32
	// 87
	// 111
	// 114
	// 108
	// 100
	//  World
}

func ExampleTokeniser_Peek() {
	p := parser.NewStringTokeniser("Hello World!")

	fmt.Println(p.Peek())

	fmt.Println(p.Get())

	fmt.Println(p.Peek())
	fmt.Println(p.Peek())
	fmt.Println(p.Next())
	fmt.Println(p.Peek())

	fmt.Println(p.Get())

	// Output:
	// 72
	//
	// 72
	// 72
	// 72
	// 101
	// H
}

func ExampleTokeniser_Reset() {
	p := parser.NewStringTokeniser("Hello World!")
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())
	fmt.Println(p.Next())

	p.Reset()

	fmt.Println(p.Next())
	fmt.Println(p.Get())

	// Output:
	// 72
	// 101
	// 108
	// 108
	// 111
	// 72
	// H
}

func ExampleTokeniser_State() {
	p := parser.NewStringTokeniser("Hello World!")
	p.ExceptRun(" ")

	state := p.State()
	p.ExceptRun("!")

	fmt.Println(p.Next())

	state.Reset()

	fmt.Println(p.Get())

	// Output:
	// 33
	// Hello
}

func ExampleTokeniser_SubTokeniser() {
	p := parser.NewStringTokeniser("Hello World!")

	p.Next()

	sub := p.SubTokeniser()

	sub.Next()

	fmt.Println(sub.Get())

	sub.ExceptRun(" ")

	fmt.Println(sub.Get())
	fmt.Println(p.Get())

	// Output:
	// e
	// llo
	// Hello
}

func ExampleParser_Accept() {
	const (
		TokenWhitespace = iota
		TokenWord
		TokenPunctuation
	)

	const (
		whitespace  = " "
		punctuation = `,.:;!?[]{}()'"`
		nonWord     = whitespace + punctuation
	)

	var fn parser.TokenFunc

	fn = func(t *parser.Tokeniser) (parser.Token, parser.TokenFunc) {
		t.AcceptRun(" ")
		if t.Len() > 0 {
			return t.Return(TokenWhitespace, fn)
		}

		t.AcceptRun(",.:;!?[]{}()'\"")
		if t.Len() > 0 {
			return t.Return(TokenPunctuation, fn)
		}

		t.ExceptRun(nonWord)
		if t.Len() > 0 {
			return t.Return(TokenWord, fn)
		}

		return t.Done()
	}

	p := parser.New(parser.NewStringTokeniser("Hello, World!"))
	p.TokeniserState(fn)

	p.Accept(TokenWord)
	p.Accept(TokenWord)
	p.Accept(TokenPunctuation)

	fmt.Println(p.Get())

	// Output:
	// [{1 Hello} {2 ,}]
}

func ExampleParser_AcceptRun() {
	const (
		TokenWhitespace = iota
		TokenWord
		TokenPunctuation
	)

	const (
		whitespace  = " "
		punctuation = `,.:;!?[]{}()'"`
		nonWord     = whitespace + punctuation
	)

	var fn parser.TokenFunc

	fn = func(t *parser.Tokeniser) (parser.Token, parser.TokenFunc) {
		t.AcceptRun(" ")
		if t.Len() > 0 {
			return t.Return(TokenWhitespace, fn)
		}

		t.AcceptRun(",.:;!?[]{}()'\"")
		if t.Len() > 0 {
			return t.Return(TokenPunctuation, fn)
		}

		t.ExceptRun(nonWord)
		if t.Len() > 0 {
			return t.Return(TokenWord, fn)
		}

		return t.Done()
	}

	p := parser.New(parser.NewStringTokeniser("Hello, World!"))
	p.TokeniserState(fn)

	p.AcceptRun(TokenWord, TokenPunctuation)

	fmt.Println(p.Get())

	// Output:
	// [{1 Hello} {2 ,}]
}

func ExampleParser_AcceptToken() {
	const (
		TokenWhitespace = iota
		TokenWord
		TokenPunctuation
	)

	const (
		whitespace  = " "
		punctuation = `,.:;!?[]{}()'"`
		nonWord     = whitespace + punctuation
	)

	var fn parser.TokenFunc

	fn = func(t *parser.Tokeniser) (parser.Token, parser.TokenFunc) {
		t.AcceptRun(" ")
		if t.Len() > 0 {
			return t.Return(TokenWhitespace, fn)
		}

		t.AcceptRun(",.:;!?[]{}()'\"")
		if t.Len() > 0 {
			return t.Return(TokenPunctuation, fn)
		}

		t.ExceptRun(nonWord)
		if t.Len() > 0 {
			return t.Return(TokenWord, fn)
		}

		return t.Done()
	}

	p := parser.New(parser.NewStringTokeniser("Hello, World!"))
	p.TokeniserState(fn)

	p.AcceptToken(parser.Token{Type: TokenWord, Data: "HELLO"})
	fmt.Println(p.Get())

	p.AcceptToken(parser.Token{Type: TokenWhitespace, Data: "Hello"})
	fmt.Println(p.Get())

	p.AcceptToken(parser.Token{Type: TokenWord, Data: "Hello"})
	fmt.Println(p.Get())

	// Output:
	// []
	// []
	// [{1 Hello}]
}

func ExampleParser_Except() {
	const (
		TokenWhitespace = iota
		TokenWord
		TokenPunctuation
	)

	const (
		whitespace  = " "
		punctuation = `,.:;!?[]{}()'"`
		nonWord     = whitespace + punctuation
	)

	var fn parser.TokenFunc

	fn = func(t *parser.Tokeniser) (parser.Token, parser.TokenFunc) {
		t.AcceptRun(" ")
		if t.Len() > 0 {
			return t.Return(TokenWhitespace, fn)
		}

		t.AcceptRun(",.:;!?[]{}()'\"")
		if t.Len() > 0 {
			return t.Return(TokenPunctuation, fn)
		}

		t.ExceptRun(nonWord)
		if t.Len() > 0 {
			return t.Return(TokenWord, fn)
		}

		return t.Done()
	}

	p := parser.New(parser.NewStringTokeniser("Hello, World!"))
	p.TokeniserState(fn)

	p.Except(TokenWhitespace)
	p.Except(TokenWhitespace)

	fmt.Println(p.Get())

	// Output:
	// [{1 Hello} {2 ,}]
}

func ExampleParser_ExceptRun() {
	const (
		TokenWhitespace = iota
		TokenWord
		TokenPunctuation
	)

	const (
		whitespace  = " "
		punctuation = `,.:;!?[]{}()'"`
		nonWord     = whitespace + punctuation
	)

	var fn parser.TokenFunc

	fn = func(t *parser.Tokeniser) (parser.Token, parser.TokenFunc) {
		t.AcceptRun(" ")
		if t.Len() > 0 {
			return t.Return(TokenWhitespace, fn)
		}

		t.AcceptRun(",.:;!?[]{}()'\"")
		if t.Len() > 0 {
			return t.Return(TokenPunctuation, fn)
		}

		t.ExceptRun(nonWord)
		if t.Len() > 0 {
			return t.Return(TokenWord, fn)
		}

		return t.Done()
	}

	p := parser.New(parser.NewStringTokeniser("Hello, World!"))
	p.TokeniserState(fn)

	p.ExceptRun(TokenWhitespace)

	fmt.Println(p.Get())

	// Output:
	// [{1 Hello} {2 ,}]
}

func ExampleParser_Next() {
	const (
		TokenWhitespace = iota
		TokenWord
		TokenPunctuation
	)

	const (
		whitespace  = " "
		punctuation = `,.:;!?[]{}()'"`
		nonWord     = whitespace + punctuation
	)

	var fn parser.TokenFunc

	fn = func(t *parser.Tokeniser) (parser.Token, parser.TokenFunc) {
		t.AcceptRun(" ")
		if t.Len() > 0 {
			return t.Return(TokenWhitespace, fn)
		}

		t.AcceptRun(",.:;!?[]{}()'\"")
		if t.Len() > 0 {
			return t.Return(TokenPunctuation, fn)
		}

		t.ExceptRun(nonWord)
		if t.Len() > 0 {
			return t.Return(TokenWord, fn)
		}

		return t.Done()
	}

	p := parser.New(parser.NewStringTokeniser("Hello, World!"))
	p.TokeniserState(fn)

	fmt.Println(p.Next())
	fmt.Println(p.Next())

	// Output:
	// {1 Hello}
	// {2 ,}
}

func ExampleParser_Peek() {
	const (
		TokenWhitespace = iota
		TokenWord
		TokenPunctuation
	)

	const (
		whitespace  = " "
		punctuation = `,.:;!?[]{}()'"`
		nonWord     = whitespace + punctuation
	)

	var fn parser.TokenFunc

	fn = func(t *parser.Tokeniser) (parser.Token, parser.TokenFunc) {
		t.AcceptRun(" ")
		if t.Len() > 0 {
			return t.Return(TokenWhitespace, fn)
		}

		t.AcceptRun(",.:;!?[]{}()'\"")
		if t.Len() > 0 {
			return t.Return(TokenPunctuation, fn)
		}

		t.ExceptRun(nonWord)
		if t.Len() > 0 {
			return t.Return(TokenWord, fn)
		}

		return t.Done()
	}

	p := parser.New(parser.NewStringTokeniser("Hello, World!"))
	p.TokeniserState(fn)

	fmt.Println(p.Peek())
	fmt.Println(p.Peek())

	// Output:
	// {1 Hello}
	// {1 Hello}
}
