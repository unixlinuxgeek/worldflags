package worldflags

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
)

var Countries = []string{
	"Abkhazia",
	"Albania",
	"Algeria",
	"Andorra",
	"Angola",
	"Antigua_and_Barbuda",
	"Argentina",
	"Armenia",
	"Australia",
	"Austria",
	"Azerbaijan",
	"Taliban",
	"Bahamas",
	"Bahrain",
	"Bangladesh",
	"Barbados",
	"Belarus",
	"Belgium",
	"Belize",
	"Belize",
	"Benin",
	"Bhutan",
	"Bolivia",
	"Bosnia_and_Herzegovina",
	"Botswana",
	"Brazil",
	"Brunei",
	"Bulgaria",
	"Burkina_Faso",
	"Burundi",
	"Hungary",
	"Timor",
	"United_Kingdom",
	"Vanuatu",
	"Vatican_City",
	"Venezuela",
	"Vietnam",
}

//go:embed assets/flags/*.svg
var staticFS embed.FS

// GetFlag returns the country's national flag
func GetFlag(name string) (*fs.File, error) {
	flag := fmt.Sprintf("assets/flags/%s.svg", name)

	f, err := staticFS.Open(flag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "staticFS open: %v\n", err)
		return nil, err
	}

	return &f, nil
}
