package main

import (
	"flag"
	"fmt"
	"os"
)

func printUsage() {
	fmt.Fprintln(os.Stderr, "uso: cli <init|check|run|schedule> [args]")
}

func run(args []string) {
	runCmd := flag.NewFlagSet("run", flag.ExitOnError)
	target := runCmd.String("target", "", "alvo de execução")

	if err := runCmd.Parse(args); err != nil {
		os.Exit(2)
	}

	fmt.Printf("run target=%q args=%v\n", *target, runCmd.Args())
}

func main() {

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "run":
		run(args)
	case "init", "check", "schedule":
		fmt.Printf("%s args=%v\n", cmd, args)
	default:
		printUsage()
		os.Exit(2)
	}	
}