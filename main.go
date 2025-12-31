package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

var loader *Loader

func main() {
	webMode := flag.Bool("web", false, "Start web server")
	port := flag.String("port", "8888", "Port for web server (default: 8888)")
	flag.Parse()

	dataDir := "./data"
	if len(os.Args) > 1 && !isFlag(os.Args[1]) {
		dataDir = os.Args[1]
	}

	loader = NewLoader(dataDir)

	fmt.Printf("Loading conversations from: %s\n", dataDir)
	count, warnings, err := loader.LoadAll()
	if err != nil {
		fmt.Printf("Error loading conversations: %v\n", err)
		os.Exit(1)
	}

	for _, warning := range warnings {
		fmt.Printf("%s⚠️  %s%s\n", WarningColor, warning, ColorReset)
	}

	fmt.Printf("\n%s✅ Successfully loaded %d unique conversations%s\n\n",
		SuccessColor, count, ColorReset)

	if count == 0 {
		fmt.Println("No conversations found. Exiting.")
		return
	}

	if *webMode {
		webServer, err := NewWebServer(loader, *port)
		if err != nil {
			log.Fatalf("Failed to create web server: %v", err)
		}
		go webServer.Start()
		fmt.Printf("%s🌐 Web server started on http://localhost:%s%s\n",
			SuccessColor, *port, ColorReset)
		fmt.Printf("%s📱 Open your browser to view conversations%s\n\n",
			ColorCyan, ColorReset)
	}

	cliLoop()
}

func isFlag(arg string) bool {
	return len(arg) > 0 && arg[0] == '-'
}
