package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"practice/http_remover/service"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Not enough args, enter path to produce")
		fmt.Println("Usage: ./run.exe [inputPath] [outputPath]")
		return
	}
	inputPath := os.Args[1]
	fileProducer := service.NewFileProducer(inputPath)
	outputPath := ""
	if len(os.Args) >= 3 {
		outputPath = os.Args[2]
	}
	filePresenter := service.NewFilePresenter(outputPath)
	service := service.NewService(fileProducer, filePresenter)
	ctx := context.Background()
	ctx, _ = context.WithTimeout(ctx, time.Second*5)
	if err := service.Run(ctx); err != nil {
		log.Print(err)
	}
}
