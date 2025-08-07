package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/motionplan/armplanning"
)

func main() {
	ctx := context.Background()
	logger := logging.NewDebugLogger(os.Args[0])
	if len(os.Args) != 2 {
		fmt.Printf("usage: %s plan_request.json\n", os.Args[0])
		os.Exit(1)
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err.Error())
	}
	var planRequest armplanning.PlanRequest
	if err := json.Unmarshal(b, &planRequest); err != nil {
		log.Fatal(err.Error())
	}

	_, err = armplanning.PlanMotion(ctx, logger, &planRequest)
	if err != nil {
		log.Fatal(err.Error())
	}
}
