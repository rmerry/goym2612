package goym2612

const (
	masterFrequency = 7_987_200

	freqDivisorRateEGClock = 351
)

type Bank int

const (
	Bank0 Bank = iota
	Bank1
)

func New() *YM2612 {
	ym2612 := YM2612{}

	// // EG Clock.
	// ym2612.timerModule.registerFreqDivider(freqDivisorRateEGClock, func() {
	// 	// Envelope generators
	// 	// Attack/Decay/Sustain/Release processing
	// 	// SSG-EG mode processing
	// 	// Rate calculations
	// })

	return &ym2612
}

type channelIndexAlias int

const (
	_1 channelIndexAlias = iota
	_2
	_3
	_4
	_5
	_6
)

type outputMode int

const (
	FM outputMode = iota
	DAC
)

type operatorMode int

const (
	Normal operatorMode = iota
	Special

	// In other contexts this is known as "oscillator sync."
	CompositeSign
)

type YM2612 struct {
	timerModule timerModule
	channels    [6]channel

	channel_3_OperatorMode operatorMode
	channel_6_OutputMode   outputMode

	dacData int16

	timerA_MSBLatch byte
}

func (ym *YM2612) Write(in byte, addr byte, bank Bank) {
	switch addr {

	// LFO (low frequency ocillator)
	//
	// Used to distort the FM sounds' amplitude and phase. It is triply enabled
	// in the following way:
	//
	// 1. This global enable register (_22H)
	// 2. A sensitivity enable on a channel by channel basis (_B4H to _B6H)
	// 3. An amplitude enable on an operation by operation basis, in registers
	// (_60H to _6EH)
	//
	// +----+----+----+----+------------+------+----+----+
	// | D7 | D6 | D5 | D4 |     D3     |  D2  | D1 | D0 |
	// +----+----+----+----+------------+------+----+----+
	// |                   | LFO enable | LFO Frequency  |
	// +-------------------+------------+----------------+
	//
	// * LFO enable: 1 (enabled), 0 (disabled)
	//
	// * LFO Frequency (Hz):
	//    +------+------+------+------+------+------+------+------+
	//    |  0   |  1   |  2   |  3   |  4   |  5   |  6   |  7   |
	//    +------+------+------+------+------+------+------+------+
	//    | 3.98 | 5.56 | 6.02 | 6.37 | 6.88 | 9.63 | 48.1 | 72.2 |
	//    +------+------+------+------+------+------+------+------+
	//
	case 0x22:

		ym.timerModule.setLFOEnable(0x08&in == 0x08)
		ym.timerModule.setLFOFreq(0x07 & in)

	// Timer A (8 MSBs)
	//
	// Registers _24H and _25H are ganged together to form a 10 bit number.
	// Register _24H holds the 8 most significant bits.
	//
	// The duration of the timer is as follows:
	//
	//     18(1024 - Timer A)µs
	//
	// Timer A = all 1's -> 18µs = 0.018ms
	// Timer A = all 0's -> 18400µs = 18.4ms
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// | Timer A MSBs                          |
	// +---------------------------------------+
	//
	case 0x24:

		ym.timerA_MSBLatch = in

	// Timer A (2 LSBs)
	//
	// Registers _24H and _25H are ganged together to form a 10 bit number.
	// Register _25H holds the 2 least significant bits.
	//
	// +----+----+----+----+----+----+-------+------+
	// | D7 | D6 | D5 | D4 | D3 | D2 |  D1   |  D0  |
	// +----+----+----+----+----+----+-------+------+
	// |                             | Timer A LSBs |
	// +-----------------------------+--------------+
	case 0x25:

		ym.timerModule.setTimerA(
			uint16(ym.timerA_MSBLatch)<<2 | uint16(in&0x03))
		ym.timerA_MSBLatch = 0x00 // Should the latch be reset?

	// Timer B
	//
	// An 8 bit timer with duration:
	//
	//     288(256 - Timer B)µs
	//
	// Timer B = all 1's -> 0.288ms
	// Timer B = all 0's -> 73.44ms
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// | Timer B                               |
	// +---------------------------------------+
	//
	case 0x26:

		ym.timerModule.setTimerB(in)

	// Timers; Ch3 mode
	//
	// Controls for timers A and B.
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// | Mode    |  Reset  | Enable  |  Load   |
	// |         | B  | A  | B  | A  | B  | A  |
	// +---------+----+----+----+----+----+----+
	//
	// * Mode: Sets the mode for channel 3 (and 6) in the following way:
	//    D7  D6  Mode     Description
	//    ----------------------------
	//    0   0   Normal   Behaves like other channels
	//    1   0   Special  The channel is composed of 4 separate frequencies
	//                     i.e., each operator has an independent frequency.
	//
	// * Reset:  Resets the timer when set to 1 (this flag will also be reset to 0)
	// * Enable: Causes timer overflow to set the read register flag. 0 timer
	//           continues to flow without setting the flag.
	// * Load:   1 starts the timer, 0 stops it
	//
	case 0x27:

		if in&0x10 == 0x10 {
			ym.timerModule.resetTimerA()
		}
		if in&0x20 == 0x20 {
			ym.timerModule.resetTimerB()
		}
		ym.timerModule.setTimerAEnable(in&0x04 == 0x04)
		ym.timerModule.setTimerALoad(in&0x01 == 0x01)
		ym.timerModule.setTimerBEnable(in&0x08 == 0x08)
		ym.timerModule.setTimerBLoad(in&0x02 == 0x02)
		if (in >> 0x06) == 0x02 { // Channel 3 mode
			ym.channels[_3].mode = Special
		} else {
			ym.channels[_3].mode = Normal
		}

	// Key on/off
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// |     Operator      |    |   Channel    |
	// +-------------------+----+--------------+
	//
	case 0x28:

		chIndx := keyOnChannelLookUp[in&0x07]
		if chIndx < 0 || chIndx > 5 {
			return
		}

		ym.channels[chIndx].operators[0].setKeyOn(((in >> 4) & 0x01) == 0x01)
		ym.channels[chIndx].operators[1].setKeyOn(((in >> 5) & 0x01) == 0x01)
		ym.channels[chIndx].operators[2].setKeyOn(((in >> 6) & 0x01) == 0x01)
		ym.channels[chIndx].operators[3].setKeyOn(((in >> 7) & 0x01) == 0x01)

	// DAC Data
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// |               DAC Data                |
	// +---------------------------------------+
	//
	// This data is in "offset binary format."
	case 0x2A:

		ym.dacData = (int16(in) - 128) << 6

	// DAC Select
	//
	// +-----+----+----+----+----+----+----+----+
	// | D7  | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +-----+----+----+----+----+----+----+----+
	// | Sel |                                  |
	// +-----+----------------------------------+
	//
	// Used to indicate whether channel 6 should output FM sound or the DAC data
	// written to register 2AH.
	//
	// * Sel: Channel 6 output mode selector:
	//
	//    D7   Description
	//    ----------------
	//    0    Output FM sound
	//    1    Output DAC data
	//
	case 0x2B:

		ym.channel_6_OutputMode = outputMode(in >> 7)

		// Detune & multiple (30H through 3FH)
		//
		// +----+----+----+----+----+----+----+----+
		// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
		// +----+----+----+----+----+----+----+----+
		// |    | DT1          | MUL               |
		// +----+--------------+-------------------+
		//
		// Both values relate an operator's frequency to the overall
		// channel frequency.
		//
		// * Detune: Allows for a small deviation from the overall frequency.
		//   The MSB (D6) is the sign bit. D5-D4 are the magnitude.
		//
		//     +----+----+----+-----------------------+
		//     | D6 | D5 | D4 | Multiplicative effect |
		//     +----+----+----+-----------------------+
		//     | 0  | 0  | 0  | No change             |
		//     +----+----+----+-----------------------+
		//     | 0  | 0  | 1  | *(1+ε)                |
		//     +----+----+----+-----------------------+
		//     | 0  | 1  | 0  | *(1+2ε)               |
		//     +----+----+----+-----------------------+
		//     | 0  | 1  | 1  | *(1+3ε)               |
		//     +----+----+----+-----------------------+
		//     | 1  | 0  | 0  | No change             |
		//     +----+----+----+-----------------------+
		//     | 1  | 0  | 1  | *(1-ε)                |
		//     +----+----+----+-----------------------+
		//     | 1  | 1  | 0  | *(1-2ε)               |
		//     +----+----+----+-----------------------+
		//     | 1  | 1  | 1  | *(1-3ε)               |
		//     +----+----+----+-----------------------+
		//
		// * Multiple: Ranges from 0-15 and multiplies the overall frequency.
		//   0 multiplies by 1/2: 0=f*1/2, 1=f*1, 2=f*2 ...
	case 0x30, 0x31, 0x32, 0x34,
		0x35, 0x36, 0x38, 0x39,
		0x3A, 0x3C, 0x3D, 0x3E:

		chIdx := chIndex(addr, bank)
		opIdx := opIndex(addr)

		ym.channels[chIdx].operators[opIdx].setMultiplier(in & 0x0F)
		ym.channels[chIdx].operators[opIdx].setDetune((in << 1) >> 5)

		// Total level (40H through 4FH)
		//
		// +----+----+----+----+----+----+----+----+
		// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
		// +----+----+----+----+----+----+----+----+
		// |    | TL                               |
		// +----+----------------------------------+
	case 0x40, 0x41, 0x42, 0x44,
		0x45, 0x46, 0x48, 0x49,
		0x4A, 0x4C, 0x4D, 0x4E:

		chIdx := chIndex(addr, bank)
		opIdx := opIndex(addr)

		ym.channels[chIdx].operators[opIdx].setTotalLevel(in & 0x7F)

		// Rate scaling; attack rate
		//
		// +----+----+----+----+----+----+----+----+
		// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
		// +----+----+----+----+----+----+----+----+
		// | KS      | X  | AR                     |
		// +---------+----+------------------------+
	case 0x50, 0x51, 0x52, 0x54,
		0x55, 0x56, 0x58, 0x59,
		0x5A, 0x5C, 0x5D, 0x5E:

		chIdx := chIndex(addr, bank)
		opIdx := opIndex(addr)

		ym.channels[chIdx].operators[opIdx].setAttackRate(in & 0x1F)
		ym.channels[chIdx].operators[opIdx].setKeyScale((in >> 6) & 0x03)

		// First decay rate; amplitude modulation
		//
		// +----+----+----+----+----+----+----+----+
		// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
		// +----+----+----+----+----+----+----+----+
		// | AM |         | D1R                    |
		// +----+---------+------------------------+
	case 0x60, 0x61, 0x62, 0x64,
		0x65, 0x66, 0x68, 0x69,
		0x6A, 0x6C, 0x6D, 0x6E:

		chIdx := chIndex(addr, bank)
		opIdx := opIndex(addr)

		ym.channels[chIdx].operators[opIdx].setDecayRate(in & 0x1F)
		ym.channels[chIdx].operators[opIdx].setAmon((in >> 7) == 0x01)

		// Sustain Rate
		//
		// +----+----+----+----+----+----+----+----+
		// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
		// +----+----+----+----+----+----+----+----+
		// |              | SR                     |
		// +--------------+------------------------+
	case 0x70, 0x71, 0x72, 0x74,
		0x75, 0x76, 0x78, 0x79,
		0x7A, 0x7C, 0x7D, 0x7E:

		chIdx := chIndex(addr, bank)
		opIdx := opIndex(addr)

		ym.channels[chIdx].operators[opIdx].setSustainRate(in & 0x1F)

		// Sustain level; release rate
		//
		// +-----+----+----+----+----+----+----+----+
		// |  D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
		// +-----+----+----+----+----+----+----+----+
		// | SL                 | RR                |
		// +---- +--------------+-------------------+
		//
	case 0x80, 0x81, 0x82, 0x84,
		0x85, 0x86, 0x88, 0x89,
		0x8A, 0x8C, 0x8D, 0x8E:

		chIdx := chIndex(addr, bank)
		opIdx := opIndex(addr)

		ym.channels[chIdx].operators[opIdx].setSustainLevel((in >> 4) & 0x1F)
		ym.channels[chIdx].operators[opIdx].setReleaseRate(in & 0x1F)

		// SSG-EG
		//
		// +----+----+----+----+----+----+----+----+
		// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
		// +----+----+----+----+----+----+----+----+
		// |                   | SSG-EG            |
		// +-------------------+-------------------+
	case 0x90, 0x91, 0x92, 0x94,
		0x95, 0x96, 0x98, 0x99,
		0x9A, 0x9C, 0x9D, 0x9E:

		chIdx := chIndex(addr, bank)
		opIdx := opIndex(addr)

		ym.channels[chIdx].operators[opIdx].setSSG_EG(in & 0x0F)

	// Frequency number (LSB)
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// | Frequency LSB                         |
	// +---------------------------------------+
	case 0xA0, 0xA1, 0xA2:

		chIdx := chIndex(addr, bank)

		// Channel 3 is a special case: when not in "normal mode" each
		// operator is set independently using registers 0xA8-0xAE.
		if channelIndexAlias(chIdx) == _3 && ym.channel_3_OperatorMode != Normal {
			ym.channels[chIdx].operators[3].setFNumberLSB(in)
			break
		}

		ym.channels[chIdx].operators[0].setFNumberLSB(in)
		ym.channels[chIdx].operators[1].setFNumberLSB(in)
		ym.channels[chIdx].operators[2].setFNumberLSB(in)
		ym.channels[chIdx].operators[3].setFNumberLSB(in)

	// Frequency number (MSB) and Block
	//
	// +----+----+----+----+----+------+----+----+
	// | D7 | D6 | D5 | D4 | D3 |  D2  | D1 | D0 |
	// +----+----+----+----+----+------+----+----+
	// |         | Block        | Frequency MSB  |
	// +---------+--------------+----------------+
	case 0xA4, 0xA5, 0xA6:

		chIdx := chIndex(addr, bank)

		// Channel 3 is a special case: when not in "normal mode" each
		// operator is set independently using registers 0xA8-0xAE.
		if channelIndexAlias(chIdx) == _3 && ym.channel_3_OperatorMode != Normal {
			ym.channels[chIdx].operators[3].setFNumberMSB(in & 0x07)
			ym.channels[chIdx].operators[3].setBlock((in >> 3) & 0x07)
			break
		}

		ym.channels[chIdx].operators[0].setFNumberMSB(in & 0x07)
		ym.channels[chIdx].operators[0].setBlock((in >> 3) & 0x07)
		ym.channels[chIdx].operators[1].setFNumberMSB(in & 0x07)
		ym.channels[chIdx].operators[1].setBlock((in >> 3) & 0x07)
		ym.channels[chIdx].operators[2].setFNumberMSB(in & 0x07)
		ym.channels[chIdx].operators[2].setBlock((in >> 3) & 0x07)
		ym.channels[chIdx].operators[3].setFNumberMSB(in & 0x07)
		ym.channels[chIdx].operators[3].setBlock((in >> 3) & 0x07)

	// Channel 3 "special mode" frequency LSB. In this mode channel 3's
	// operator frequencies can be distinct from one another.
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// | Ch3 Operator Specific Frequency LSB   |
	// +---------------------------------------+
	case 0xA8, 0xA9, 0xAA:

		opIdx := opIndex(addr)

		ym.channels[_3].operators[opIdx].setFNumberLSB(in)

	// Channel 3 "special mode" frequency number (MSB) and block. In this mode
	// channel 3's operator frequencies can be distinct from one another.
	//
	// +----+----+----+----+----+------+----+----+
	// | D7 | D6 | D5 | D4 | D3 |  D2  | D1 | D0 |
	// +----+----+----+----+----+------+----+----+
	// |         | Block        | Frequency MSB  |
	// +---------+--------------+----------------+
	case 0xAC, 0xAD, 0xAE:

		opIdx := opIndex(addr)

		ym.channels[_3].operators[opIdx].setFNumberMSB(in & 0x07)
		ym.channels[_3].operators[opIdx].setBlock((in >> 3) & 0x07)

	// Feedback; algorithm
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// |         | Feedback     | Algorithm    |
	// +---------+--------------+--------------+
	case 0xB0, 0xB1, 0xB2:

		chIdx := chIndex(addr, bank)

		ym.channels[chIdx].setFeedback((in >> 3) & 0x07)
		ym.channels[chIdx].setAlgorithm(in & 0x07)

	// LR/AMS/PMS
	//
	// +----+----+----+----+----+----+----+----+
	// | D7 | D6 | D5 | D4 | D3 | D2 | D1 | D0 |
	// +----+----+----+----+----+----+----+----+
	// | L  | R  |   AMS   |    |     PMS      |
	// +---------+---------+----+--------------+
	case 0xB4, 0xB5, 0xB6:

		chIdx := chIndex(addr, bank)

		ym.channels[chIdx].setLeftChannel(in&0x80 == 0x80)
		ym.channels[chIdx].setRightChannel(in&0x40 == 0x40)
		ym.channels[chIdx].setAMS(in >> 4 & 0x03)
		ym.channels[chIdx].setPMS(in & 0x07)

	}
}

func (ym *YM2612) Tick() {
	ym.timerModule.tick()
	ym.channels[0].tick()
	ym.channels[1].tick()
	ym.channels[2].tick()
	ym.channels[3].tick()
	ym.channels[4].tick()
	ym.channels[5].tick()
}

func (ym *YM2612) Sample() float64 {
	var sample float64
	sample += 0.3 * ym.channels[0].sample()
	sample += 0.3 * ym.channels[1].sample()
	sample += 0.3 * ym.channels[2].sample()
	sample += 0.3 * ym.channels[3].sample()
	sample += 0.3 * ym.channels[4].sample()

	if ym.channel_6_OutputMode == FM {
		sample += 0.3 * ym.channels[5].sample()
	} else { // DAC
		sample += float64(ym.dacData) / float64(1<<13)
	}

	return sample / 6
}

// go:inline
func opIndex(addr byte) byte {
	return (addr>>3)&0x01 | (addr>>1)&2
}

// go:inline
func chIndex(addr byte, bnk Bank) byte {
	// bits 0 and 1 are the channel index
	return (addr & 0x03) + (byte(bnk) * 3)
}
