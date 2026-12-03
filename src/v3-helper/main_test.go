package main

import (
	"reflect"
	"testing"
)

func TestMap(t *testing.T) {
	r := &Remapper{0, 32767, 0, 32767}
	cases := []struct {
		in   Event
		want []Event
	}{
		{Event{evKey, btnC, 1}, []Event{{evKey, btnThumbR, 1}}},
		{Event{evKey, btnZ, 0}, []Event{{evKey, btnThumbL, 0}}},
		{Event{evKey, btnTL, 1}, []Event{{evKey, btnTL2, 1}, {evAbs, absBrake, 32767}}},
		{Event{evKey, btnTL, 0}, []Event{{evKey, btnTL2, 0}, {evAbs, absBrake, 0}}},
		{Event{evKey, btnTR, 1}, []Event{{evKey, btnTR2, 1}, {evAbs, absGas, 32767}}},
		{Event{evKey, btnTL2, 1}, []Event{{evKey, btnTL, 1}}},
		{Event{evKey, btnTR2, 0}, []Event{{evKey, btnTR, 0}}},
		{Event{evAbs, absBrake, 32767}, nil},
		{Event{evAbs, absGas, 0}, nil},
		{Event{evAbs, 0x00, 1234}, []Event{{evAbs, 0x00, 1234}}},
		{Event{evKey, 304, 1}, []Event{{evKey, 304, 1}}},
		{Event{evSyn, 0, 0}, []Event{{evSyn, 0, 0}}},
		{Event{0x04, 4, 9}, nil},
	}
	for _, c := range cases {
		if got := r.Map(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Map(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	if eviocGAbs(0) != 0x80184540 || uiSetKeyBit != 0x40045565 || eviocGrab != 0x40044590 || uiDevCreate != 0x5501 || eviocGID != 0x80084502 {
		t.Errorf("ioctl constants wrong")
	}
}
