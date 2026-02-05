package greeter

// Version はこのライブラリのバージョンです
const Version = "v1.0.0"

// Hello は挨拶を返します
func Hello(name string) string {
	return "Hello, " + name + "!"
}
