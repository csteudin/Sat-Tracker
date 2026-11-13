package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type IssValues struct {
	ObjectName   string  `json:"OBJECT_NAME"`
	Epoch        string  `json:"EPOCH"`
	MeanMotion   float64 `json:"MEAN_MOTION"`
	Eccentricity float64 `json:"ECCENTRICITY"`
	Inclination  float64 `json:"INCLINATION"`
}

func main() {
	data, err := os.ReadFile("testdata/iss.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "read error:", err)
		os.Exit(1)
	}

	var items []IssValues
	err = json.Unmarshal(data, &items)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse error: Unmarshal: ", err)
		os.Exit(1)
	}

	for _, it := range items {
		t, err := time.Parse("2006-01-02T15:04:05", it.Epoch)
		if err != nil {
			fmt.Fprintln(os.Stderr, "parsing error: epoch:  ", err)
			os.Exit(1)
		}
		age := time.Since(t)
		fmt.Println(it.ObjectName)
		fmt.Println(it.Epoch)
		fmt.Println(it.MeanMotion)
		fmt.Println(it.Eccentricity)
		fmt.Println(it.Inclination)
		fmt.Printf("data age: %.1f hours\n", age.Hours())
	}
}
