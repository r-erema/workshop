package coin_change

// Time O(N*A), where n number of coins, A target amount
// Space O(A), allocated array of Amount + 1 integers

func coinChange(coins []int, amount int) int {
	if amount == 0 {
		return 0
	}

	dpCache := make([]int, amount+1)

	for i := 1; i <= amount; i++ {
		dpCache[i] = amount + 1
	}

	for _, coin := range coins {
		for current := coin; current <= amount; current++ {
			dpCache[current] = min(dpCache[current], dpCache[current-coin]+1)
		}
	}

	if dpCache[amount] == amount+1 {
		return -1
	}

	return dpCache[amount]
}
