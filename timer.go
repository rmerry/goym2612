package goym2612

const (
	coreFrequencyHz = 7_670_454
	fmFrequencyHz   = coreFrequencyHz / 6
)

type lfo struct {
	enabled bool
	freq    float32

	// freqDivision represents the division of the FM
	// frequency by the variable LFO frequency.
	freqDivision uint32

	clockCounter uint32

	modifier int

	sample uint8
}

func (l *lfo) tick() {
	l.clockCounter -= 1
	if l.clockCounter > 0 {
		return
	}

	l.clockCounter = l.freqDivision // reset the conter

	l.sample += uint8(l.modifier)
	if l.sample == 0xFF || l.sample == 0x00 {
		l.modifier = -l.modifier
	}
}

type timer struct {
	enable  bool
	running bool
	timeµS  uint32
}

func (t *timer) tick() {}

type timerModule struct {
	ticker uint32

	lfo    lfo
	timerA timer
	timerB timer
}

func (tm *timerModule) setLFOFreq(b byte) {
	tm.lfo.freq = lfoFrequencyLookupTable[b]
	tm.lfo.freqDivision = uint32(fmFrequencyHz / (tm.lfo.freq * 256))
	tm.lfo.clockCounter = tm.lfo.freqDivision
	tm.lfo.sample = 0
	tm.lfo.modifier = 1
}

func (tm *timerModule) setLFOEnable(v bool) {
	tm.lfo.enabled = v
}

func (tm *timerModule) setTimerA(v uint16) {
	tm.timerA.timeµS = uint32(144 * (1024 - int(v)) / (masterFrequency / 1_000_000))
}

func (tm *timerModule) setTimerB(v byte) {
	tm.timerB.timeµS = uint32(2304 * (256 - int(v)) / (masterFrequency / 1_000_000))
}

func (tm *timerModule) resetTimerA() {
	tm.timerA.timeµS = 0x00
	tm.timerA.enable = false
	tm.timerA.running = false
}

func (tm *timerModule) resetTimerB() {
	tm.timerB.timeµS = 0x00
	tm.timerB.enable = false
	tm.timerB.running = false
}

func (tm *timerModule) setTimerAEnable(b bool) {
	tm.timerA.enable = b
}

func (tm *timerModule) setTimerBEnable(b bool) {
	tm.timerB.enable = b
}

func (tm *timerModule) setTimerALoad(b bool) {
	tm.timerA.running = b
}

func (tm *timerModule) setTimerBLoad(b bool) {
	tm.timerB.running = b
}

func (tm *timerModule) val() float32 {
	return 0.0
}

func (tm *timerModule) tick() {
	// Advance timers.
	tm.timerA.tick()
	tm.timerB.tick()
	tm.lfo.tick()
}
