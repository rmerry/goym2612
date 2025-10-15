package goym2612

type operator struct {
	phaseGenerator phaseGenerator

	// totalLevel is a 7 bit unsigned value in the range [0-127]
	totalLevel byte

	// attackRate is a 5 bit unsigned value in the range [0-31].
	// When set to 0 the attack rate is infinate and the EG will no start.
	attackRate byte

	// keyScale is a 2 bit unsigned value in the range [0-3].
	// A value of 0 has no effect.
	keyScale byte

	// amon represents amplitude modulation on/off
	amon bool

	// decayRate is a 5 bit unsigned value in the range [0-31].
	// When set to 0 the decay rate is infinate and the sound will
	// be sustained at the maximum level.
	decayRate byte

	// sustainRate is a 5 bit unsigned value in the range [0-31].
	// A setting of 0 will result in the sustain level being sustained.
	sustainRate byte

	// sustainLevel is a 4 bit unsigned value in the range [0-15].
	// A setting of 0 will result in no attenuation.
	sustainLevel byte

	// releaseRate is the speed of decay after a key-off event.
	// The higher the release rate the faster the decay.
	// This is a 4 bit unsigned value in the range [0-15].
	releaseRate byte

	ssgEG byte

	keyOn bool

	fNumberMSBLatch byte
}

func (op *operator) setBlock(v uint8) {
	op.phaseGenerator.setBlock(v)
}

func (op *operator) setFNumberMSB(v byte) {
	op.fNumberMSBLatch = v
}

func (op *operator) setFNumberLSB(v byte) {
	op.phaseGenerator.setFNumber(uint32(op.fNumberMSBLatch)<<8 | uint32(v))
	op.fNumberMSBLatch = 0x00
}

func (op *operator) setAmon(v bool) {
	op.amon = v
}

func (op *operator) setDetune(v uint8) {
	op.phaseGenerator.setDetune(v)
}

func (op *operator) setMultiplier(v uint8) {
	op.phaseGenerator.setMultiplier(v)
}

func (op *operator) setTotalLevel(v byte) {
	op.totalLevel = v
}

func (op *operator) setAttackRate(v byte) {
	op.attackRate = v
}

func (op *operator) setDecayRate(v byte) {
	op.decayRate = v
}

func (op *operator) setKeyScale(v byte) {
	op.keyScale = v
}

func (op *operator) setSustainRate(v byte) {
	op.sustainRate = v
}

func (op *operator) setSustainLevel(v byte) {
	op.sustainLevel = v
}

func (op *operator) setReleaseRate(v byte) {
	op.releaseRate = v
}

func (op *operator) setSSG_EG(v byte) {
	op.ssgEG = v
}

func (op *operator) setKeyOn(v bool) {
	// Keying on an already on operator has no effect.
	if v && op.keyOn {
		return
	} else if v && !op.keyOn {
		op.phaseGenerator.reset()
	}

	op.keyOn = v
}

func (op *operator) tick() {
	op.phaseGenerator.tick() // Accumulator keeps running even if keyed off.
}

func (op *operator) sample(modulator uint32) uint32 {
	if op.keyOn {
		return op.phaseGenerator.phase(modulator)
	} else {
		op.phaseGenerator.phase(0) // Accumulator keeps running even if keyed off.
		return 0
	}
}
