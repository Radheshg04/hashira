package main

import (
	"encoding/json"
	"hashira/models"
	"log"
	"math/big"
	"os"
	"strconv"
)

func main() {
	// Read input.json (you can swap to stdin by decoding os.Stdin)
	f, err := os.Open("input.json")
	if err != nil {
		log.Fatalf("open input.json: %v", err)
	}
	defer f.Close()

	var in models.InputJSON
	if err := json.NewDecoder(f).Decode(&in); err != nil {
		log.Fatalf("decode JSON: %v", err)
	}

	// Build shares (x from key, y parsed from base/value)
	shs := make([]share, 0, len(in.Data))
	for idxStr, r := range in.Data {
		// x from the entry key (decimal)
		xInt, err := strconv.Atoi(idxStr)
		if err != nil {
			log.Fatalf("invalid share index %q: %v", idxStr, err)
		}
		yInt, err := parseValue(r.Base, r.Value)
		if err != nil {
			log.Fatalf("parse value at index %s: %v", idxStr, err)
		}
		shs = append(shs, share{
			x:     big.NewInt(int64(xInt)),
			y:     yInt,
			index: idxStr,
		})
	}

	// Sort by x and pick first k
	secret, bad := ValidateShares(shs, in.Keys.K)

	if in.Keys.K <= 0 || in.Keys.K > len(shs) {
		log.Fatalf("invalid k=%d for n=%d", in.Keys.K, len(shs))
	}
	use := make([]share, in.Keys.K)
	copy(use, shs[:in.Keys.K])
	out := models.OutputJSON{
		Keys: in.Keys,
		Secret: map[string]string{
			"base":  "10",
			"value": secret.String(),
		},
		BadIndices:     bad,
		Check:          "Validated across subsets; flagged inconsistent shares",
		Implementation: "big.Rat Lagrange interpolation with subset validation",
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		log.Fatalf("encode output: %v", err)
	}
}
