package main

import (
	"fmt"
	"math/big"
)

type share struct {
	x     *big.Int
	y     *big.Int
	index string
}

func parseValue(baseStr, valStr string) (*big.Int, error) {
	base, ok := new(big.Int).SetString(baseStr, 10)
	if !ok {
		return nil, fmt.Errorf("invalid base %q", baseStr)
	}
	b := int(base.Int64())
	out := new(big.Int)
	if _, ok := out.SetString(valStr, b); !ok {
		return nil, fmt.Errorf("failed to parse %q in base %d", valStr, b)
	}
	return out, nil
}

func secretAtZero(shares []share) (*big.Int, error) {
	sum := new(big.Rat).SetInt64(0)

	for i := range shares {
		num := new(big.Rat).SetInt64(1)
		den := new(big.Rat).SetInt64(1)

		for j := range shares {
			if i == j {
				continue
			}
			// multiply numerator by (-x_j)
			nj := new(big.Rat).SetInt(new(big.Int).Neg(shares[j].x))
			num.Mul(num, nj)

			// multiply denominator by (x_i - x_j)
			diff := new(big.Int).Sub(shares[i].x, shares[j].x)
			// guard against zero diff (duplicate x)
			if diff.Sign() == 0 {
				return nil, fmt.Errorf("duplicate x detected: %s", shares[i].x.String())
			}

			dj := new(big.Rat).SetInt(diff)
			den.Mul(den, dj)
		}

		Li := new(big.Rat).Quo(num, den) // L_i(0)
		yi := new(big.Rat).SetInt(shares[i].y)

		term := new(big.Rat).Mul(yi, Li)
		sum.Add(sum, term)
	}
	if sum.IsInt() {
		out := new(big.Int)
		out.Set(sum.Num())
		return out, nil
	}

	// If it's not an integer, try to reduce and check divisibility
	sum.Num().Quo(sum.Num(), new(big.Int).GCD(nil, nil, sum.Num(), sum.Denom())) // already reduced, but ok

	// As a fallback, try exact division if possible
	if new(big.Int).Mod(sum.Num(), sum.Denom()).Sign() == 0 {
		out := new(big.Int).Quo(sum.Num(), sum.Denom())
		return out, nil
	}

	return nil, fmt.Errorf("interpolation did not yield integer secret: %s/%s", sum.Num().String(), sum.Denom().String())
}

func ValidateShares(all []share, k int) (*big.Int, []string) {
	subsets := generateSubsets(all, k)
	counts := make(map[string]int)
	secrets := make(map[string]*big.Int)

	for _, subset := range subsets {
		sec, err := secretAtZero(subset)
		if err != nil || sec == nil {
			continue // skip invalid subsets
		}
		key := sec.String()
		counts[key]++
		secrets[key] = sec
	}

	// Find majority secret
	var majSecret *big.Int
	maxCount := 0
	for k, c := range counts {
		if c > maxCount {
			majSecret = secrets[k]
			maxCount = c
		}
	}

	if majSecret == nil {
		return nil, nil // no valid secret found at all
	}

	// Flag bad shares = shares that appear in subsets producing the wrong secret
	bad := map[string]bool{}
	for _, subset := range subsets {
		sec, err := secretAtZero(subset)
		if err != nil || sec == nil {
			// treat all these shares as suspicious
			for _, s := range subset {
				bad[s.index] = true
			}
			continue
		}
		if sec.Cmp(majSecret) != 0 {
			for _, s := range subset {
				bad[s.index] = true
			}
		}
	}

	badList := make([]string, 0, len(bad))
	for idx := range bad {
		badList = append(badList, idx)
	}

	return majSecret, badList
}
func generateSubsets(shs []share, k int) [][]share {
	var res [][]share
	var helper func(start int, comb []share)
	helper = func(start int, comb []share) {
		if len(comb) == k {
			tmp := make([]share, k)
			copy(tmp, comb)
			res = append(res, tmp)
			return
		}
		for i := start; i < len(shs); i++ {
			helper(i+1, append(comb, shs[i]))
		}
	}
	helper(0, []share{})
	return res
}
