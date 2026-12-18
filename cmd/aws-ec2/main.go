package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/glhou/aws-ec2/internal/aws"
	"github.com/glhou/aws-ec2/internal/config"
	tui "github.com/glhou/aws-ec2/internal/tui"
)

func main() {
	var regionsFlag string
	flag.StringVar(&regionsFlag, "regions", "", "Comma-separated list of AWS regions (overrides config)")

	flag.Parse()

	cfg := config.NewConfigManager()

	var regions []string
	if len(regionsFlag) > 0 {
		var err error
		regions, err = cfg.ParseRegions(regionsFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing regions flag: %v\n", err)
			os.Exit(1)
		}
	} else {
		var err error
		regions, err = cfg.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
			os.Exit(1)
		}
	}

	if len(regions) == 0 {
		fmt.Fprintf(os.Stderr, "Warning: No regions configured. Using default region.\n")
		regions = []string{"us-east-1"}
	}

	instances, err := aws.ListInstances(regions)

	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	p := tea.NewProgram(
		tui.NewModel(instances),
	)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

}
