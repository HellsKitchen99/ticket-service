package main

import (
	"github.com/HellsKitchen99/ticket-service/internal/build"
	"github.com/sirupsen/logrus"
)

func main() {
	if err := build.Run(); err != nil {
		logrus.Error(err)
	}
}
