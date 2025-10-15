package goym2612

type phaseGenerator struct {
	// The current phase (20 bit). The position in the sine wave form.
	accumulator uint32

	// How much to increment the accumulator by on each sample.
	increment uint32

	// An 11-bit (2047 base 10) value representing the intervals within a single
	// octave (see block).
	fNumber uint32

	// A 3-bit octave number. Each number represents double the frequency of
	// the previous. The fine grained intervals within this are set with fNumber.
	block uint8

	detune     uint8
	multiplier uint8
}

func (p *phaseGenerator) tick() {
	// increment accuulator and apply 20 bit bit mask.
	// p.accumulator = (p.accumulator + p.increment) & 0xFFFFF
	p.accumulator = (p.accumulator + p.increment) & ((1 << 20) - 1)
}

func (p *phaseGenerator) phase(modulator uint32) uint32 {
	// return ((p.accumulator + modulator) >> 10)
	return p.accumulator
	// return (p.accumulator >> 10) & 0x3FF
}

func (p *phaseGenerator) setDetune(v uint8) {
	p.detune = v
	p.update()
}

func (p *phaseGenerator) setMultiplier(v uint8) {
	p.multiplier = v
	p.update()
}

func (p *phaseGenerator) setFNumber(v uint32) {
	p.fNumber = v
	p.update()
}

func (p *phaseGenerator) setBlock(v uint8) {
	p.block = v
	p.update()
}

func (p *phaseGenerator) update() {
	// Shift fNumber into correct octave (block).
	p.increment = (p.fNumber << uint32(p.block)) >> 1

	// this is broken.
	keycode := keyCode(p.fNumber, p.block)
	detuneMagnitude := detuneLookupTable[keycode][p.detune&0x03]

	if p.detune&(1<<2) != 0 {
		p.increment -= uint32(detuneMagnitude)
	} else {
		p.increment += uint32(detuneMagnitude)
	}
	// Handle detune overlow by applying mask
	p.increment &= (1 << 17) - 1

	if p.multiplier == 0 {
		p.increment >>= 1
	} else {
		p.increment *= uint32(p.multiplier)
	}
}

func (p *phaseGenerator) reset() {
	p.accumulator = 0x00
	p.increment = 0x00
	p.update()
}

var n3LookupTable = [16]uint8{
	0x00: 0,
	0x01: 0,
	0x02: 0,
	0x03: 0,
	0x04: 0,
	0x05: 0,
	0x06: 0,
	0x07: 1,
	0x08: 0,
	0x09: 1,
	0x0A: 1,
	0x0B: 1,
	0x0C: 1,
	0x0D: 1,
	0x0E: 1,
	0x0F: 1,
}

// bit    0 = N3 (see n3LookupTable)
// bit    1 = N4 (MSB of fNumber)
// bits 2-4 = block
func keyCode(fNumber uint32, block byte) uint8 {
	index := uint8(fNumber>>7) & 0x0F
	return n3LookupTable[index] | // bit 0
		uint8(fNumber>>10&0x01) | // bit 1
		((block & 0x07) << 2) // bits 2,3,4
}
