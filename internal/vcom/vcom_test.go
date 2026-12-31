package vcom_test

import (
	"testing"

	"serial-simulator/internal/vcom"
)

func TestParseSetupCList(t *testing.T) {
	sample := `
       CNCA0 PortName=COM10
       CNCB0 PortName=COM11
       CNCA1 PortName=-
       CNCB1 PortName=COM13,EmuBR=yes
       CNCA2 PortName=COM#,RealPortName=COM20
       CNCB2 PortName=COM#,RealPortName=COM21
`
	pairs := vcom.ParseSetupCList(sample)
	if len(pairs) != 3 {
		t.Fatalf("got %d pairs, want 3: %+v", len(pairs), pairs)
	}
	if pairs[0].Index != 0 || pairs[0].PortA != "COM10" || pairs[0].PortB != "COM11" || pairs[0].Standard {
		t.Fatalf("unexpected pair[0]: %+v", pairs[0])
	}
	if pairs[1].Index != 1 || pairs[1].PortA != "CNCA1" || pairs[1].PortB != "COM13" {
		t.Fatalf("unexpected pair[1]: %+v", pairs[1])
	}
	if pairs[2].Index != 2 || pairs[2].PortA != "COM20" || pairs[2].PortB != "COM21" || !pairs[2].Standard {
		t.Fatalf("unexpected pair[2]: %+v", pairs[2])
	}
}

func TestSuggestFreePair(t *testing.T) {
	a, b := vcom.SuggestFreePair([]string{"COM1", "COM3", "COM10", "COM11"})
	if a != "COM12" || b != "COM13" {
		t.Fatalf("got %s, %s; want COM12, COM13", a, b)
	}
}

func TestParsePairsFromDevices(t *testing.T) {
	devs := []vcom.DeviceDiag{
		{Name: "com0com - bus for serial port pair emulator 0 (COM10 <-> COM11)", Status: "OK", ErrorCode: 0},
		{Name: "com0com - serial port emulator CNCA0 (COM10)", Status: "OK", ErrorCode: 0},
		{Name: "com0com - serial port emulator CNCB0 (COM11)", Status: "OK", ErrorCode: 0},
	}
	pairs := vcom.ParsePairsFromDevices(devs)
	if len(pairs) != 1 || pairs[0].Index != 0 || pairs[0].PortA != "COM10" || pairs[0].PortB != "COM11" {
		t.Fatalf("unexpected pairs: %+v", pairs)
	}
}
