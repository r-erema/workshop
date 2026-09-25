package coin_change

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoinChange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		coins  []int
		amount int
		want   int
	}{
		{
			coins:  []int{5, 8, 3},
			amount: 12,
			want:   4,
		},
		{
			coins:  []int{5, 1},
			amount: 11,
			want:   3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, coinChange(tt.coins, tt.amount))
		})
	}
}
