package common

import (
	"flag"
	"fmt"
	"os"

	"github.com/53AI/53AIHub/config"
)

var (
	Port         = flag.Int("1port", 3000, "the listening port")
	PrintVersion = flag.Bool("1version", false, "print version and exit")
	PrintHelp    = flag.Bool("1help", false, "print help and exit")
	LogDir       = flag.String("1log-dir", "./logs", "specify the log directory")
)

func printHelp() {
	fmt.Println("Centra AI API " + config.Version + " - Fast, simple, and efficient AI Portal.")
	fmt.Println("Copyright (C) 2025 Centra AI. All rights reserved.")
	fmt.Println("GitHub: https://github.com/CentraAI/CentraAI")
	fmt.Println("Usage: centra-ai [--port <port>] [--log-dir <log directory>] [--version] [--help]")
}

func Init() {
	flag.Parse()

	if *PrintHelp {
		printHelp()
		os.Exit(0) // 仅在 --help 参数存在时退出
	}

	if *PrintVersion {
		fmt.Println(config.Version)
		os.Exit(0) // 仅在 --version 参数存在时退出
	}

	// Initialize the logger
	InitRedisClient()
	InitLocker()
}
