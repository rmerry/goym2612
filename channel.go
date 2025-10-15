package goym2612

import "math"

type algorithm byte

const (
	// Single Carrier

	FourWaySerialMode algorithm = iota
	DoubleModulationSerialTriple
	DoubleModulationMode
	DoubleModulationSansFeedbackMode

	// Multiple Carriers

	TwoSerialTwoParallelMode
	ThreeParallelMode
	TwoSerialTwoSignMode
	FourParallelMode
)

type channel struct {
	operators [4]operator
	mode      operatorMode

	feedback  byte
	algorithm byte

	leftChannel  bool
	rightChannel bool

	ams byte
	pms byte
}

func (ch *channel) setLeftChannel(v bool) {
	ch.leftChannel = v
}

func (ch *channel) setRightChannel(v bool) {
	ch.rightChannel = v
}

func (ch *channel) setAMS(v byte) {
	ch.ams = v
}

func (ch *channel) setPMS(v byte) {
	ch.pms = v
}

func (ch *channel) setAlgorithm(v byte) {
	ch.algorithm = v
}

func (ch *channel) setFeedback(v byte) {
	ch.feedback = v
}

func (ch *channel) tick() {
	ch.operators[0].tick()
	ch.operators[1].tick()
	ch.operators[2].tick()
	ch.operators[3].tick()
}

func (ch *channel) sample() float64 {

	carrier := ch.operators[3].sample(0)

	return math.Sin(
		float64(carrier) /
			float64(1<<10) * 2.0 * math.Pi)
}
