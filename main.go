package main

import (
	"context"
	"fmt"
	"wp-cmp/config"
	"wp-cmp/services/WPServices"
)

func main() {
	if err := config.InitConfigFile("."); err != nil {
		fmt.Printf("InitConfigFile error: %v\n", err)
	}

	if err := config.InitDB(); err != nil {
		fmt.Printf("InitDB error: %v\n", err)
	}

	wpService := WPServices.New(config.DB, config.Params)
	client, err := wpService.CreateClient(context.Background(), wpService.GetDSN())
	if err != nil {
		fmt.Printf("Create WP Client failed: %v\n", err)
	}
	wpService.UseClient(client)
	err = wpService.Start()
	if err != nil {
		fmt.Printf("Start WP Service failed: %v\n", err)
	}
	wpService.WaitForShutdown()
}
