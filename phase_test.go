package goym2612

import (
	"testing"
)

func TestSample(t *testing.T) {
	t.Run("unmodulated", func(t *testing.T) {
		testCases := []struct {
			fNumber  uint32
			block    byte
			expected uint32
		}{
			{
				fNumber:  440,
				block:    0x02,
				expected: 277,
			},
		}

		for _, tc := range testCases {
			pg := phaseGenerator{}
			pg.setFNumber(tc.fNumber)
			pg.setBlock(tc.block)
			pg.tick()

			got := pg.phase(0)
			if got != tc.expected {
				t.Errorf("expected %d, got %d", tc.expected, got)
			}
		}
	})
}
