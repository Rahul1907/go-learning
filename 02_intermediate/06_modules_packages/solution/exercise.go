package main

import (
	"go-learning/02_intermediate/06_modules_packages/solution/mathutils"
)

// RunCalculationAndConfig uses the mathutils package.
func RunCalculationAndConfig(a, b int, appName string) (int, string) {
	sum := mathutils.Add(a, b)
	cfg := mathutils.Config{AppName: appName}
	return sum, cfg.AppName
}
