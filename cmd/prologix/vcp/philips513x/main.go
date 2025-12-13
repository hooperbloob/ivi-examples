// Copyright (c) 2017-2024 The ivi-examples developers. All rights reserved.
// Project site: https://github.com/gotmc/ivi-examples
// Use of this source code is governed by a MIT-style license that
// can be found in the LICENSE.txt file for the project.

package main

import (
	"log"
	"net"

	"github.com/gotmc/ivi-examples/test"

	"github.com/gotmc/ivi/fgen"
	"github.com/gotmc/ivi/fgen/philips/pm513x"
	"github.com/gotmc/prologix"
)

func TestStdFunctions2(channel fgen.StdFuncChannel) {

	//amplitudes := []float64{0, 1.5, 20, 7}

	// test.NumericAccessors(&channel, "amplitude",
	// 	(fgen.StdFuncChannel).SetAmplitude,
	// 	(fgen.StdFuncChannel).Amplitude,
	// 	amplitudes,
	// )
}

func TestBaseFunctionChannel(ch pm513x.Channel) {

	//TODO
	//name := ch.Name()	// check for nil or empty name

	modes := []fgen.OperationMode{fgen.BurstMode, fgen.ContinuousMode}

	test.NumericAccessors(&ch, "operationMode",
		(*pm513x.Channel).SetOperationMode,
		(*pm513x.Channel).OperationMode,
		modes,
	)

	// TODO ensure output control works (or not)

	impedances := []float64{50, 600}

	test.NumericAccessors(&ch, "outputImpedance",
		(*pm513x.Channel).SetOutputImpedance,
		(*pm513x.Channel).OutputImpedance,
		impedances,
	)
}

func TestStdFunctionChannel(ch pm513x.Channel) {

	waveforms := []fgen.StandardWaveform{
		fgen.Sine, fgen.Square, fgen.Triangle,
		fgen.RampUp, fgen.RampDown, fgen.DC,
	}

	test.NumericAccessors(&ch, "waveform",
		(*pm513x.Channel).SetStandardWaveform,
		(*pm513x.Channel).StandardWaveform,
		waveforms,
	)

	// test.NumericAccessors(&ch, "amplitude",
	// 	(*pm513x.Channel).SetAmplitude,
	// 	(*pm513x.Channel).Amplitude,
	// 	[]float64{0, 1.5, 20, 7},
	// )

	// test.NumericAccessors(&ch, "dcOffset",
	// 	(*pm513x.Channel).SetDCOffset,
	// 	(*pm513x.Channel).DCOffset,
	// 	[]float64{0, 1.5, -6, 7, 0},
	// )

	// test.NumericAccessors(&ch, "frequency",
	// 	(*pm513x.Channel).SetFrequency,
	// 	(*pm513x.Channel).Frequency,
	// 	[]float64{0.1, 1, 123.6, 100, 999, 333, 10},
	// )

	// test.NumericAccessors(&ch, "dutyCycles",
	// 	(*pm513x.Channel).SetDutyCycleHigh,
	// 	(*pm513x.Channel).DutyCycleHigh,
	// 	[]float64{0, 1, 5, 22, 50, 75, 99, 100, 50},
	// )

	// test.NumericAccessors(&ch, "startPhase",
	// 	(*pm513x.Channel).SetStartPhase,
	// 	(*pm513x.Channel).StartPhase,
	// 	[]float64{0, 1, 5, 22, 50, 90, 180, 359, 360},
	// )
}

func main() {

	const prologixAddress = "192.168.1.101:1234"

	conn, err := net.Dial("tcp", prologixAddress)
	if err != nil {
		log.Fatalf("failed to connect to Prologix Ethernet adapter: %v", err)
	}
	defer conn.Close()

	// Create a new GPIB controller using the aforementioned serial port and
	// communicating with the instrument at GPIB address 10.
	gpib, err := prologix.NewController(conn, 10, true)
	if err != nil {
		log.Fatalf("NewController error: %s", err)
	}
	prologixVer, err := gpib.Version()
	if err != nil {
		log.Fatalf("Unable to determine Prologix controller version: %s", err)
	}
	log.Printf("Using %s", prologixVer)

	// Create a new IVI instance of the Philips function generator
	fg, err := pm513x.New(gpib, true)
	if err != nil {
		log.Fatalf("IVI instrument error: %s", err)
	}

	//test.TestIDN(fg.Inherent, "PHILIPS", "PM5138")

	ch := fg.Channels[0] // just a single output available

	//TestBaseFunctionChannel(ch)
	TestStdFunctionChannel(ch)

	//TestStdFunctions2(ch.)

	// phase, err := ch.StartPhase()
	// log.Printf("Starting phase = %f", phase)

	// err = ch.SetStartPhase(12.5)
	// phase, err = ch.StartPhase()
	// log.Printf("Set phase = %f", phase)

	// err = ch.SetStartPhase(67)
	// phase, err = ch.StartPhase()
	// log.Printf("Set phase = %f", phase)

	// outputs := fg.OutputCount()
	// log.Printf("Outputs: %d", outputs)

	// Return local control to the front panel.
	err = gpib.FrontPanel(true)
	if err != nil {
		log.Fatalf("error setting local control for front panel: %s", err)
	}

	// Discard any unread data on the serial port and then close.
	err = conn.Close()
	if err != nil {
		log.Printf("error closing serial port: %s", err)
	}
}
