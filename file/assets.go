package file

import (
	_ "embed"
	"encoding/base64"
)

//go:embed yriser-logo.png
var yriserLogo []byte

func YriserLogoDataURI() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(yriserLogo)
}
