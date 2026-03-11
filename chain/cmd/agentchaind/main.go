package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/agentchain/agentchain/chain/app"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg := app.DefaultConfig()
	if len(args) == 0 {
		printUsage(cfg.AppName)
		return nil
	}

	switch args[0] {
	case "print-devnet":
		return printJSON(app.DefaultDevnetConfig())
	case "init":
		return runInit(args[1:])
	case "start":
		return runStart(args[1:])
	case "status":
		return runStatus(args[1:])
	case "precompiles":
		return runPrecompiles(args[1:])
	case "genesis":
		return printJSON(app.DefaultGenesisDoc())
	default:
		printUsage(cfg.AppName)
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func runInit(args []string) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	home := flags.String("home", app.DefaultConfig().DefaultNodeHome, "node home directory")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Join(*home, "config"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(*home, "data"), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(*home, "chain.json")); errors.Is(err, os.ErrNotExist) {
		if err := copyFile(filepath.Join("networks", "localnet", "chain.json"), filepath.Join(*home, "chain.json")); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(*home, "config", "genesis.json")); errors.Is(err, os.ErrNotExist) {
		if err := copyFile(filepath.Join("networks", "localnet", "genesis.base.json"), filepath.Join(*home, "config", "genesis.json")); err != nil {
			return err
		}
	}

	fmt.Printf("initialized %s\n", *home)
	return nil
}

func runStart(args []string) error {
	flags := flag.NewFlagSet("start", flag.ContinueOnError)
	home := flags.String("home", app.DefaultConfig().DefaultNodeHome, "node home directory")
	rpcAddr := flags.String("json-rpc-address", "", "JSON-RPC listen address")
	if err := flags.Parse(args); err != nil {
		return err
	}

	node, err := app.NewRuntimeNode(*home)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	status := node.Status()
	fmt.Printf("starting %s at %s\n", status["chainIdentifier"], chooseAddress(*rpcAddr, *home))
	err = node.Start(ctx, *rpcAddr)
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, syscall.EINVAL) && err.Error() != "http: Server closed" {
		return err
	}
	return nil
}

func runStatus(args []string) error {
	flags := flag.NewFlagSet("status", flag.ContinueOnError)
	home := flags.String("home", app.DefaultConfig().DefaultNodeHome, "node home directory")
	if err := flags.Parse(args); err != nil {
		return err
	}

	node, err := app.NewRuntimeNode(*home)
	if err != nil {
		return err
	}
	return printJSON(node.Status())
}

func runPrecompiles(args []string) error {
	flags := flag.NewFlagSet("precompiles", flag.ContinueOnError)
	home := flags.String("home", app.DefaultConfig().DefaultNodeHome, "node home directory")
	if err := flags.Parse(args); err != nil {
		return err
	}

	node, err := app.NewRuntimeNode(*home)
	if err != nil {
		return err
	}
	return printJSON(node.Status()["precompiles"])
}

func chooseAddress(flagValue, home string) string {
	if flagValue != "" {
		return flagValue
	}
	cfg, err := app.LoadRuntimeChainConfig(filepath.Join(home, "chain.json"))
	if err != nil {
		return fmt.Sprintf("127.0.0.1:%d", 8545)
	}
	return fmt.Sprintf("127.0.0.1:%d", cfg.Ports.JSONRPC)
}

func copyFile(src, dst string) error {
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0o644)
}

func printJSON(value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(raw))
	return nil
}

func printUsage(appName string) {
	fmt.Printf("%s commands: init | start | status | precompiles | genesis | print-devnet\n", appName)
}
