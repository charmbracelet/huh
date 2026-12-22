package main

import (
	"fmt"
	"log"

	"charm.land/huh/v2"
)

func main() {
	const other = "other"
	var location, customPath string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Installation path").
				Options(
					huh.NewOption("/usr/lib", "/usr/lib"),
					huh.NewOption("/usr/local/lib", "/usr/local/lib"),
					huh.NewOption("Other", other),
				).
				Value(&location),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Custom installation path").
				Value(&customPath),
		).WithHideFunc(func() bool {
			return location != other
		}),
	)
	if err := form.Run(); err != nil {
		log.Fatal(err)
	}

	if location == other {
		if customPath == "" {
			log.Fatal("installation path cannot be empty")
		}
		location = customPath
	}
	fmt.Println(location)
}
