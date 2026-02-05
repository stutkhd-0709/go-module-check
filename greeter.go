package greeter

// Version はこのライブラリのバージョンです
const Version = "v2.0.1"

// Hello は挨拶を返します
func Hello(name string) string {
	return "Hello, " + name + "!"
}
