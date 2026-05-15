package main

import (
	"errors"
	"fmt"
	//uncomment the line below if the package is available in the same location in github
	//"github.com/pkg/errors"
	//"github.com/sirupsen/logrus"
)

func main() {
	err := errors.New("an error occurred")
	fmt.Println(err)

	//logrus.Info("This is a log message")

}
