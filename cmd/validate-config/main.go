package main

import (
	"fmt"
	"os"

	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
)

func main() {
	fmt.Println("🔍 Validating GridTelemetry configuration files...")
	
	if err := conf.ValidateAllConfigurations(); err != nil {
		fmt.Printf("❌ Configuration validation failed: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("\n✅ All configuration files validated successfully!")
	fmt.Println("✅ All configurations can be loaded via kratos config")
}