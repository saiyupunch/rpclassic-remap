// rpremap: grabs the Retroid Pocket Classic built-in controller and re-emits
// remapped events through a uinput virtual gamepad.
//
//	C  -> R3           Z  -> L3
//	L1 -> L2 (digital + full analog ABS_BRAKE)
//	R1 -> R2 (digital + full analog ABS_GAS)
//	L2 -> L1 (its analog ABS_BRAKE is dropped)
//	R2 -> R1 (its analog ABS_GAS is dropped)
//
// If this program exits for any reason, the kernel releases the grab and the
// original controller works again.
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	evSyn = 0x00
	evKey = 0x01
	evAbs = 0x03

	btnC      = 306
	btnZ      = 309
	btnTL     = 310
	btnTR     = 311
	btnTL2    = 312
	btnTR2    = 313
	btnThumbL = 317
	btnThumbR = 318

	absGas   = 0x09
	absBrake = 0x0a

	keyMax = 0x2ff
	absMax = 0x3f

	srcVendor  = 0x2022
	srcProduct = 0x3002
	virtVendor = 0x2022
	virtProd   = 0x3003 // different product -> Android uses Generic.kl for it
	virtName   = "Retroid Pocket Classic Remap"

	eventSize = 24 // struct input_event on 64-bit
)

func ioc(dir, typ, nr, size uintptr) uintptr { return dir<<30 | size<<16 | typ<<8 | nr }

const iocWrite, iocRead = 1, 2

var (
	uiSetEvBit  = ioc(iocWrite, 'U', 100, 4)
	uiSetKeyBit = ioc(iocWrite, 'U', 101, 4)
	uiSetAbsBit = ioc(iocWrite, 'U', 103, 4)
	uiDevCreate = ioc(0, 'U', 1, 0)
	uiDevDestr  = ioc(0, 'U', 2, 0)
	eviocGrab   = ioc(iocWrite, 'E', 0x90, 4)
	eviocGID    = ioc(iocRead, 'E', 0x02, 8)
)

func eviocGName(n uintptr) uintptr    { return ioc(iocRead, 'E', 0x06, n) }
func eviocGBit(ev, n uintptr) uintptr { return ioc(iocRead, 'E', 0x20+ev, n) }
func eviocGAbs(axis uintptr) uintptr  { return ioc(iocRead, 'E', 0x40+axis, 24) }

func ioctl(fd, req, arg uintptr) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, arg)
	if e != 0 {
		return e
	}
	return nil
}

type inputID struct{ Bus, Vendor, Product, Version uint16 }
type absInfo struct{ Value, Min, Max, Fuzz, Flat, Res int32 }

type Event struct {
	Type, Code uint16
	Value      int32
}

// Remapper holds the mapping state. It is pure logic so it can be unit tested.
type Remapper struct {
	BrakeMin, BrakeMax int32
	GasMin, GasMax     int32
}

func (r *Remapper) Map(e Event) []Event {
	switch e.Type {
	case evKey:
		switch e.Code {
		case btnC:
			return []Event{{evKey, btnThumbR, e.Value}}
		case btnZ:
			return []Event{{evKey, btnThumbL, e.Value}}
		case btnTL:
			v := r.BrakeMin
			if e.Value != 0 {
				v = r.BrakeMax
			}
			return []Event{{evKey, btnTL2, e.Value}, {evAbs, absBrake, v}}
		case btnTR:
			v := r.GasMin
			if e.Value != 0 {
				v = r.GasMax
			}
			return []Event{{evKey, btnTR2, e.Value}, {evAbs, absGas, v}}
		case btnTL2:
			return []Event{{evKey, btnTL, e.Value}}
		case btnTR2:
			return []Event{{evKey, btnTR, e.Value}}
		}
		return []Event{e}
	case evAbs:
		if e.Code == absBrake || e.Code == absGas {
			return nil // physical L2/R2 analog is dropped; L1/R1 generate it now
		}
		return []Event{e}
	case evSyn:
		return []Event{e}
	}
	return nil // EV_MSC etc. not forwarded
}

func testBit(bits []byte, n int) bool { return n/8 < len(bits) && bits[n/8]&(1<<(uint(n)%8)) != 0 }

func findSource() (*os.File, string, string, error) {
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, p := range paths {
		f, err := os.OpenFile(p, os.O_RDONLY, 0)
		if err != nil {
			continue
		}
		var id inputID
		if ioctl(f.Fd(), eviocGID, uintptr(unsafe.Pointer(&id))) != nil {
			f.Close()
			continue
		}
		name := make([]byte, 256)
		ioctl(f.Fd(), eviocGName(uintptr(len(name))), uintptr(unsafe.Pointer(&name[0])))
		n := strings.TrimRight(string(name), "\x00")
		if id.Vendor == srcVendor && id.Product == srcProduct && n != virtName {
			return f, p, n, nil
		}
		f.Close()
	}
	return nil, "", "", fmt.Errorf("controller %04x:%04x not found", srcVendor, srcProduct)
}

// stateFile records the hidden node so service.sh can restore it after a crash.
const stateFile = "/data/local/tmp/rpremap.node"

type hiddenNode struct {
	path string
	rdev uint64
}

var hidden *hiddenNode

func hideNode(path string) error {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFCHR {
		return fmt.Errorf("%s is not a char device", path)
	}
	maj, min := (st.Rdev>>8)&0xfff, (st.Rdev&0xff)|((st.Rdev>>12)&0xfff00)
	if err := os.WriteFile(stateFile, []byte(fmt.Sprintf("%s %d %d\n", path, maj, min)), 0600); err != nil {
		return fmt.Errorf("write state: %v", err)
	}
	if err := os.Remove(path); err != nil {
		os.Remove(stateFile)
		return err
	}
	hidden = &hiddenNode{path, uint64(st.Rdev)}
	log.Printf("hid original controller node %s (%d:%d)", path, maj, min)
	return nil
}

func restoreNode() {
	if hidden == nil {
		return
	}
	h := hidden
	hidden = nil
	if _, err := os.Stat(h.path); err == nil {
		os.Remove(stateFile)
		return
	}
	if err := syscall.Mknod(h.path, syscall.S_IFCHR|0660, int(h.rdev)); err != nil {
		log.Printf("restore %s failed: %v (service.sh will retry)", h.path, err)
		return
	}
	os.Chown(h.path, 0, 1004) // root:input
	os.Chmod(h.path, 0660)
	syscall.Setxattr(h.path, "security.selinux", []byte("u:object_r:input_device:s0\x00"), 0)
	os.Remove(stateFile)
	log.Printf("restored original controller node %s", h.path)
}

func run() error {
	var src *os.File
	var srcPath, srcName string
	var err error
	for i := 0; i < 60; i++ { // wait up to ~60s for the controller at boot
		if src, srcPath, srcName, err = findSource(); err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		return err
	}
	defer src.Close()
	log.Printf("source: %s (%s)", srcPath, srcName)
	sfd := src.Fd()

	keyBits := make([]byte, keyMax/8+1)
	if err := ioctl(sfd, eviocGBit(evKey, uintptr(len(keyBits))), uintptr(unsafe.Pointer(&keyBits[0]))); err != nil {
		return fmt.Errorf("EVIOCGBIT key: %v", err)
	}
	absBits := make([]byte, absMax/8+1)
	if err := ioctl(sfd, eviocGBit(evAbs, uintptr(len(absBits))), uintptr(unsafe.Pointer(&absBits[0]))); err != nil {
		return fmt.Errorf("EVIOCGBIT abs: %v", err)
	}
	abs := map[int]absInfo{}
	for a := 0; a <= absMax; a++ {
		if testBit(absBits, a) {
			var ai absInfo
			if ioctl(sfd, eviocGAbs(uintptr(a)), uintptr(unsafe.Pointer(&ai))) == nil {
				abs[a] = ai
			}
		}
	}
	// Ensure trigger axes exist on the virtual device even if the source lacks them.
	for _, a := range []int{absBrake, absGas} {
		if _, ok := abs[a]; !ok {
			abs[a] = absInfo{Min: 0, Max: 32767}
		}
	}
	r := &Remapper{abs[absBrake].Min, abs[absBrake].Max, abs[absGas].Min, abs[absGas].Max}

	if err := ioctl(sfd, eviocGrab, 1); err != nil {
		return fmt.Errorf("EVIOCGRAB: %v", err)
	}
	// Hide the original from Android before the virtual device appears, so the
	// virtual one takes its controller slot. Restored on exit.
	if err := hideNode(srcPath); err != nil {
		log.Printf("warning: could not hide original controller: %v", err)
	} else {
		defer restoreNode()
		time.Sleep(500 * time.Millisecond)
	}

	ui, err := os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open /dev/uinput: %v", err)
	}
	defer ui.Close()
	ufd := ui.Fd()

	for _, ev := range []uintptr{evSyn, evKey, evAbs} {
		if err := ioctl(ufd, uiSetEvBit, ev); err != nil {
			return fmt.Errorf("UI_SET_EVBIT: %v", err)
		}
	}
	extra := map[int]bool{btnThumbL: true, btnThumbR: true, btnTL: true, btnTR: true, btnTL2: true, btnTR2: true}
	for k := 0; k <= keyMax; k++ {
		if testBit(keyBits, k) || extra[k] {
			ioctl(ufd, uiSetKeyBit, uintptr(k))
		}
	}
	for a := range abs {
		ioctl(ufd, uiSetAbsBit, uintptr(a))
	}

	// legacy struct uinput_user_dev: name[80], input_id, ff_effects_max, absmax/min/fuzz/flat[64]
	dev := make([]byte, 80+8+4+4*64*4)
	copy(dev, virtName)
	le := binary.LittleEndian
	le.PutUint16(dev[80:], 0x03) // BUS_USB
	le.PutUint16(dev[82:], virtVendor)
	le.PutUint16(dev[84:], virtProd)
	le.PutUint16(dev[86:], 1)
	base := 92
	for a, ai := range abs {
		le.PutUint32(dev[base+a*4:], uint32(ai.Max))
		le.PutUint32(dev[base+256+a*4:], uint32(ai.Min))
		le.PutUint32(dev[base+512+a*4:], uint32(ai.Fuzz))
		le.PutUint32(dev[base+768+a*4:], uint32(ai.Flat))
	}
	if _, err := ui.Write(dev); err != nil {
		return fmt.Errorf("write uinput_user_dev: %v", err)
	}
	if err := ioctl(ufd, uiDevCreate, 0); err != nil {
		return fmt.Errorf("UI_DEV_CREATE: %v", err)
	}
	defer ioctl(ufd, uiDevDestr, 0)
	log.Printf("virtual device created; remapping")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	done := make(chan error, 1)

	go func() {
		in := make([]byte, eventSize*64)
		out := make([]byte, 0, eventSize*128)
		for {
			n, err := src.Read(in)
			if err != nil {
				done <- fmt.Errorf("read source: %v", err)
				return
			}
			out = out[:0]
			for off := 0; off+eventSize <= n; off += eventSize {
				e := Event{le.Uint16(in[off+16:]), le.Uint16(in[off+18:]), int32(le.Uint32(in[off+20:]))}
				for _, m := range r.Map(e) {
					var rec [eventSize]byte
					le.PutUint16(rec[16:], m.Type)
					le.PutUint16(rec[18:], m.Code)
					le.PutUint32(rec[20:], uint32(m.Value))
					out = append(out, rec[:]...)
				}
			}
			if len(out) > 0 {
				if _, err := ui.Write(out); err != nil {
					done <- fmt.Errorf("write uinput: %v", err)
					return
				}
			}
		}
	}()

	select {
	case s := <-sig:
		log.Printf("signal %v, exiting", s)
		return nil
	case err := <-done:
		return err
	}
}

func main() {
	log.SetFlags(log.LstdFlags)
	log.SetPrefix("rpremap: ")
	if err := run(); err != nil {
		log.Printf("error: %v", err)
		os.Exit(1)
	}
}
