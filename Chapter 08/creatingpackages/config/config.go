package config

import "fmt"

var AppName string

func init() {
	AppName = "MyApp"
	fmt.Println("App initialized:", AppName)
}
