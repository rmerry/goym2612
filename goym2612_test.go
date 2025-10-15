package goym2612

import (
	"math"
	"reflect"
	"testing"
)

var opIndexLookupTable = [...]int{
	0: 0x00,
	1: 0x08,
	2: 0x04,
	3: 0x0C,
}

// Has a subtle bug if the types differ, fix this.
func assert(t *testing.T, val any, expected any) {
	t.Helper()

	switch reflect.TypeOf(val).Kind() {
	case reflect.Bool:
		if val != expected {
			t.Errorf("expected: %t, got: %t", expected, val)
		}
	case reflect.Float32, reflect.Float64:
		if math.Abs(reflect.ValueOf(val).Float()-reflect.ValueOf(expected).Float()) > 1e-9 {
			t.Errorf("expected: %f, got: %f", expected, val)
		}
	case reflect.Int,
		reflect.Int8,
		reflect.Int16,
		reflect.Int32,
		reflect.Int64:
		if reflect.ValueOf(val).Int() != reflect.ValueOf(expected).Int() {
			t.Errorf("expected: %d, got: %d", expected, val)
		}
	case reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64:
		if reflect.ValueOf(val).Uint() != reflect.ValueOf(expected).Uint() {
			t.Errorf("expected: %d, got: %d", expected, val)
		}
	default:
		if val != expected {
			t.Errorf("expected: %+v, got: %+v", expected, val)
		}
	}
}

func TestTimerA(t *testing.T) {
}

func TestTimerB(t *testing.T) {

}

func TestTimerAMSBLatch(t *testing.T) {
}

func TestWrite(t *testing.T) {

	t.Run("0x22 (LFO)", func(t *testing.T) {
		t.Run("LFO Enable", func(t *testing.T) {
			ym := New()

			// Test LFO enable bit (bit 3)
			ym.Write(0x08, 0x22, Bank0) // LFO enabled (bit 3 = 1)
			assert(t, ym.timerModule.lfo.enabled, true)

			ym.Write(0x00, 0x22, Bank0) // LFO disabled (bit 3 = 0)
			assert(t, ym.timerModule.lfo.enabled, false)
		})

		t.Run("LFO Frequency", func(t *testing.T) {
			ym := New()

			ym.Write(0x00, 0x22, Bank0) // Frequency 0
			assert(t, ym.timerModule.lfo.freq, float32(3.98))

			ym.Write(0x01, 0x22, Bank0) // Frequency 1
			assert(t, ym.timerModule.lfo.freq, float32(5.56))

			ym.Write(0x02, 0x22, Bank0) // Frequency 2
			assert(t, ym.timerModule.lfo.freq, float32(6.02))

			ym.Write(0x03, 0x22, Bank0) // Frequency 3
			assert(t, ym.timerModule.lfo.freq, float32(6.37))

			ym.Write(0x04, 0x22, Bank0) // Frequency 4
			assert(t, ym.timerModule.lfo.freq, float32(6.88))

			ym.Write(0x05, 0x22, Bank0) // Frequency 5
			assert(t, ym.timerModule.lfo.freq, float32(9.63))

			ym.Write(0x06, 0x22, Bank0) // Frequency 6
			assert(t, ym.timerModule.lfo.freq, float32(48.1))

			ym.Write(0x07, 0x22, Bank0) // Frequency 7
			assert(t, ym.timerModule.lfo.freq, float32(72.2))
		})
	})

	t.Run("0x24/0x25 (Timer A)", func(t *testing.T) {
		t.Run("Timer A MSB Latch", func(t *testing.T) {
			ym := New()

			// Test that writing to 0x24 latches the MSB value
			ym.Write(0x42, 0x24, Bank0) // Latch MSB = 0x42
			assert(t, ym.timerA_MSBLatch, byte(0x42))

			ym.Write(0x99, 0x24, Bank0) // Latch MSB = 0x99
			assert(t, ym.timerA_MSBLatch, byte(0x99))
		})

		t.Run("Timer A Value", func(t *testing.T) {
			ym := New()

			// Maximum value
			ym.Write(0x00, 0x24, Bank0) // MSB = 0
			ym.Write(0x00, 0x25, Bank0) // LSB = 0, triggers timer set
			assert(t, ym.timerModule.timerA.timeµS, uint32(18_432))

			// Minimum value
			ym.Write(0xFF, 0x24, Bank0) // MSB = 0
			ym.Write(0x03, 0x25, Bank0) // LSB = 0, triggers timer set
			assert(t, ym.timerModule.timerA.timeµS, uint32(18))
		})
	})

	t.Run("0x26 (Timers B)", func(t *testing.T) {
		t.Run("Value", func(t *testing.T) {
			ym := New()

			// Maximum value
			ym.Write(0x00, 0x26, Bank0)
			assert(t, ym.timerModule.timerB.timeµS, uint32(73_728))

			// Minimum value
			ym.Write(0xFF, 0x26, Bank0)
			assert(t, ym.timerModule.timerB.timeµS, uint32(288))
		})
	})

	t.Run("0x27 (Timers / Channel 3 Mode)", func(t *testing.T) {
		t.Run("Timer A Control", func(t *testing.T) {
			ym := New()

			// Test Timer A Enable (bit 2)
			ym.Write(0x04, 0x27, Bank0) // Timer A Enable
			assert(t, ym.timerModule.timerA.enable, true)

			ym.Write(0x00, 0x27, Bank0) // Timer A Disable
			assert(t, ym.timerModule.timerA.enable, false)

			// Test Timer A Running (bit 0)
			ym.Write(0x01, 0x27, Bank0) // Timer A Load
			assert(t, ym.timerModule.timerA.running, true)

			ym.Write(0x00, 0x27, Bank0) // Timer A No Load
			assert(t, ym.timerModule.timerA.running, false)
		})

		t.Run("Timer B Control", func(t *testing.T) {
			ym := New()

			// Test Timer B Enable (bit 3)
			ym.Write(0x08, 0x27, Bank0) // Timer B Enable
			assert(t, ym.timerModule.timerB.enable, true)

			ym.Write(0x00, 0x27, Bank0) // Timer B Disable
			assert(t, ym.timerModule.timerB.enable, false)

			// Test Timer B Running (bit 1)
			ym.Write(0x02, 0x27, Bank0) // Timer B Load
			assert(t, ym.timerModule.timerB.running, true)

			ym.Write(0x00, 0x27, Bank0) // Timer B No Load
			assert(t, ym.timerModule.timerB.running, false)
		})

		t.Run("Channel 3 Mode", func(t *testing.T) {
			ym := New()

			// Test Normal mode (bits 7-6 = 00)
			ym.Write(0x00, 0x27, Bank0) // Normal mode
			assert(t, ym.channels[2].mode, Normal)

			// Test Special mode (bits 7-6 = 10)
			ym.Write(0x80, 0x27, Bank0) // Special mode
			assert(t, ym.channels[2].mode, Special)

			// Test back to Normal mode
			ym.Write(0x40, 0x27, Bank0) // Other combination = Normal
			assert(t, ym.channels[2].mode, Normal)
		})
	})

	t.Run("0x28 (key on/off)", func(t *testing.T) {
		t.Run("Invalid channel handled gracefully", func(t *testing.T) {
			ym := New()
			ym.Write(0b_00010111, 0x28, Bank0) // Channel 7!, operator 1
		})
		t.Run("Toggles key on/off", func(t *testing.T) {
			ym := New()

			// channel 1
			assert(t, ym.channels[0].operators[0].keyOn, false)
			assert(t, ym.channels[0].operators[1].keyOn, false)
			assert(t, ym.channels[0].operators[2].keyOn, false)
			assert(t, ym.channels[0].operators[3].keyOn, false)
			// channel 2
			assert(t, ym.channels[1].operators[0].keyOn, false)
			assert(t, ym.channels[1].operators[1].keyOn, false)
			assert(t, ym.channels[1].operators[2].keyOn, false)
			assert(t, ym.channels[1].operators[3].keyOn, false)
			// channel 3
			assert(t, ym.channels[2].operators[0].keyOn, false)
			assert(t, ym.channels[2].operators[1].keyOn, false)
			assert(t, ym.channels[2].operators[2].keyOn, false)
			assert(t, ym.channels[2].operators[3].keyOn, false)
			// channel 4
			assert(t, ym.channels[3].operators[0].keyOn, false)
			assert(t, ym.channels[3].operators[1].keyOn, false)
			assert(t, ym.channels[3].operators[2].keyOn, false)
			assert(t, ym.channels[3].operators[3].keyOn, false)
			// channel 5
			assert(t, ym.channels[4].operators[0].keyOn, false)
			assert(t, ym.channels[4].operators[1].keyOn, false)
			assert(t, ym.channels[4].operators[2].keyOn, false)
			assert(t, ym.channels[4].operators[3].keyOn, false)
			// channel 6
			assert(t, ym.channels[5].operators[0].keyOn, false)
			assert(t, ym.channels[5].operators[1].keyOn, false)
			assert(t, ym.channels[5].operators[2].keyOn, false)
			assert(t, ym.channels[5].operators[3].keyOn, false)

			ym.Write(0b_11110000, 0x28, Bank0) // Channel 1
			ym.Write(0b_11110001, 0x28, Bank0) // Channel 2
			ym.Write(0b_11110010, 0x28, Bank0) // Channel 3
			ym.Write(0b_11110100, 0x28, Bank0) // Channel 4
			ym.Write(0b_11110101, 0x28, Bank0) // Channel 5
			ym.Write(0b_11110110, 0x28, Bank0) // Channel 6

			// channel 1
			assert(t, ym.channels[0].operators[0].keyOn, true)
			assert(t, ym.channels[0].operators[1].keyOn, true)
			assert(t, ym.channels[0].operators[2].keyOn, true)
			assert(t, ym.channels[0].operators[3].keyOn, true)
			// channel 2
			assert(t, ym.channels[1].operators[0].keyOn, true)
			assert(t, ym.channels[1].operators[1].keyOn, true)
			assert(t, ym.channels[1].operators[2].keyOn, true)
			assert(t, ym.channels[1].operators[3].keyOn, true)
			// channel 3
			assert(t, ym.channels[2].operators[0].keyOn, true)
			assert(t, ym.channels[2].operators[1].keyOn, true)
			assert(t, ym.channels[2].operators[2].keyOn, true)
			assert(t, ym.channels[2].operators[3].keyOn, true)
			// channel 4
			assert(t, ym.channels[3].operators[0].keyOn, true)
			assert(t, ym.channels[3].operators[1].keyOn, true)
			assert(t, ym.channels[3].operators[2].keyOn, true)
			assert(t, ym.channels[3].operators[3].keyOn, true)
			// channel 5
			assert(t, ym.channels[4].operators[0].keyOn, true)
			assert(t, ym.channels[4].operators[1].keyOn, true)
			assert(t, ym.channels[4].operators[2].keyOn, true)
			assert(t, ym.channels[4].operators[3].keyOn, true)
			// channel 6
			assert(t, ym.channels[5].operators[0].keyOn, true)
			assert(t, ym.channels[5].operators[1].keyOn, true)
			assert(t, ym.channels[5].operators[2].keyOn, true)
			assert(t, ym.channels[5].operators[3].keyOn, true)
		})
	})

	// t.Run("0x2A/0x2B (DAC Data/Select)", func(t *testing.T) {
	// 	t.Run("DAC Data", func(t *testing.T) {
	// 		ym := New()

	// 		ym.Write(0x00, 0x2A, Bank0)
	// 		assert(t, ym.channels[5].dacData, -128<<6)

	// 		ym.Write(0x80, 0x2A, Bank0)
	// 		assert(t, ym.channels[5].dacData, 0)

	// 		ym.Write(0xFF, 0x2A, Bank0)
	// 		assert(t, ym.channels[5].dacData, 127<<6)
	// 	})
	// 	t.Run("DAC Select", func(t *testing.T) {
	// 		ym := New()

	// 		ym.Write(0x00, 0x2B, Bank0)
	// 		assert(t, ym.channels[5].outputMode, FM)

	// 		ym.Write(0x80, 0x2B, Bank0)
	// 		assert(t, ym.channels[5].outputMode, DAC)
	// 	})
	// })

	// t.Run("0x30-0x3E (Detune and Multiple)", func(t *testing.T) {
	// 	t.Run("bank 0", func(t *testing.T) {
	// 		ym := New()

	// 		// Loop through channels
	// 		for i := 0x30; i <= 0x32; i++ {
	// 			chIdx := i - 0x30

	// 			// Loop through operators
	// 			for l := 0; l < 4; l++ {
	// 				addr := i + opIndexLookupTable[l]

	// 				// Bank 0
	// 				ym.Write(0x00, byte(addr), Bank0)
	// 				assert(t, ym.channels[chIdx].operators[l].multiplier, byte(0x00))
	// 				assert(t, ym.channels[chIdx].operators[l].detune, byte(0x00))
	// 				ym.Write(0x7F, byte(addr), Bank0)
	// 				assert(t, ym.channels[chIdx].operators[l].multiplier, byte(0x0F))
	// 				assert(t, ym.channels[chIdx].operators[l].detune, byte(0x07))

	// 				// Bank 1
	// 				ym.Write(0x00, byte(addr), Bank1)
	// 				assert(t, ym.channels[chIdx+3].operators[l].multiplier, byte(0x00))
	// 				assert(t, ym.channels[chIdx+3].operators[l].detune, byte(0x00))
	// 				ym.Write(0x7F, byte(addr), Bank1)
	// 				assert(t, ym.channels[chIdx+3].operators[l].multiplier, byte(0x0F))
	// 				assert(t, ym.channels[chIdx+3].operators[l].detune, byte(0x07))
	// 			}
	// 		}
	// 	})
	// })

	t.Run("Invalid address handling", func(t *testing.T) {
		ym := New()

		defer func() {
			if r := recover(); r != nil {
				t.Error("expected no panic")
			}
		}()

		// Test that invalid addresses don't cause panics or modify state
		ym.Write(0xFF, 0x00, Bank0) // Too low
		ym.Write(0xFF, 0xB8, Bank0) // Too high

	})
}
