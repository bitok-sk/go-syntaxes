package main

import "fmt"

func main() {
	type Countryinfo struct {
		Capital    string
		Population int
	}
	countries := make(map[string]Countryinfo)
	countries["Ke"] = Countryinfo{
		Capital:    "Nairobi",
		Population: 54000000,
	}
	countries["ug"] = Countryinfo{
		Capital:    "Kampala",
		Population: 480000,
	}
	countries["Tz"] = Countryinfo{
		Capital:    "Daresalam",
		Population: 3450000,
	}
	fmt.Println(countries)
	fmt.Println(countries["Tz"])
}
