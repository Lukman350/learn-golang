package helper

var version = "1.0.0"
var Application = "learn-golang"

// Huruf kapital di depan = public
// Huruf kecil di depan = private
func getApplicationName() string {
	return Application + "v" + version
}

func SayHello(name string) string {
	return "Hello " + name
}

type Person struct {
	Name    string
	Age     int
	Address string
}