//go:build linux && (amd64 || arm64)

package linux

import (
	"image"
	"syscall"
	"unsafe"
)

const (
	x11IPCPrivate = 0
	x11IPCCreat   = 0x200
	x11IPCRmid    = 0
)

func (w *X11Window) queryMITSHM() {
	const name = "MIT-SHM"
	req := make([]byte, 8+padded(len(name)))
	req[0] = 98 // QueryExtension
	le.PutUint16(req[4:], uint16(len(name)))
	copy(req[8:], name)
	if err := w.send(req); err != nil {
		return
	}
	reply, err := w.reply()
	if err != nil || len(reply) < 12 || reply[8] == 0 || reply[9] == 0 {
		return
	}
	major := reply[9]
	// MIT-SHM QueryVersion (minor opcode 0).
	qver := []byte{major, 0, 1, 0}
	if err := w.send(qver); err != nil {
		return
	}
	if _, err := w.reply(); err != nil {
		return
	}
	w.shmOpcode = major
}

func (w *X11Window) ensureSHMBuffer(size int) bool {
	if w.shmOpcode == 0 || size <= 0 || size > 256<<20 {
		return false
	}
	if len(w.shmBuf) == size && w.shmSeg != 0 {
		return true
	}
	w.destroySHM()

	shmid, _, errno := syscall.Syscall(syscall.SYS_SHMGET, x11IPCPrivate, uintptr(size), x11IPCCreat|0600)
	if errno != 0 {
		return false
	}
	addr, _, errno := syscall.Syscall(syscall.SYS_SHMAT, shmid, 0, 0)
	if errno != 0 || addr == ^uintptr(0) {
		_, _, _ = syscall.Syscall(syscall.SYS_SHMCTL, shmid, x11IPCRmid, 0)
		return false
	}
	seg, err := w.resource()
	if err != nil {
		_, _, _ = syscall.Syscall(syscall.SYS_SHMDT, addr, 0, 0)
		_, _, _ = syscall.Syscall(syscall.SYS_SHMCTL, shmid, x11IPCRmid, 0)
		return false
	}
	// MIT-SHM Attach (minor opcode 1, length 4 words = 16 bytes).
	attach := make([]byte, 16)
	attach[0] = w.shmOpcode
	attach[1] = 1
	le.PutUint32(attach[4:], seg)
	le.PutUint32(attach[8:], uint32(shmid))
	attach[12] = 1 // readOnly for X server
	if err := w.send(attach); err != nil {
		_, _, _ = syscall.Syscall(syscall.SYS_SHMDT, addr, 0, 0)
		_, _, _ = syscall.Syscall(syscall.SYS_SHMCTL, shmid, x11IPCRmid, 0)
		return false
	}
	// Sync via GetInputFocus (opcode 43) so X server attaches before IPC_RMID.
	syncReq := []byte{43, 0, 1, 0}
	if err := w.send(syncReq); err == nil {
		_, _ = w.reply()
	}
	// Mark segment for automatic kernel cleanup once both processes detach.
	_, _, _ = syscall.Syscall(syscall.SYS_SHMCTL, shmid, x11IPCRmid, 0)

	w.shmSeg = seg
	w.shmID = int(shmid)
	w.shmAddr = addr
	w.shmBuf = unsafe.Slice((*byte)(unsafe.Add(nil, addr)), size)
	return true
}

func (w *X11Window) destroySHM() {
	if w.shmSeg != 0 && w.conn != nil && w.shmOpcode != 0 {
		detach := make([]byte, 8)
		detach[0] = w.shmOpcode
		detach[1] = 2 // MIT-SHM Detach
		le.PutUint32(detach[4:], w.shmSeg)
		_ = w.send(detach)
	}
	if w.shmAddr != 0 {
		_, _, _ = syscall.Syscall(syscall.SYS_SHMDT, w.shmAddr, 0, 0)
	}
	w.shmSeg = 0
	w.shmID = 0
	w.shmAddr = 0
	w.shmBuf = nil
}

func (w *X11Window) putSHMImage(dirty image.Rectangle) error {
	if w.depth == 24 {
		// Zero unused pad byte in 24-bit ZPixmap within dirty region only.
		for y := dirty.Min.Y; y < dirty.Max.Y; y++ {
			row := w.shmBuf[(y*w.width+dirty.Min.X)*4 : (y*w.width+dirty.Max.X)*4]
			for x := 3; x < len(row); x += 4 {
				row[x] = 0
			}
		}
	}
	// MIT-SHM PutImage (minor opcode 3, length 10 words = 40 bytes).
	req := make([]byte, 40)
	req[0] = w.shmOpcode
	req[1] = 3
	le.PutUint32(req[4:], w.id)
	le.PutUint32(req[8:], w.gc)
	le.PutUint16(req[12:], uint16(w.width))
	le.PutUint16(req[14:], uint16(w.height))
	le.PutUint16(req[16:], uint16(dirty.Min.X))
	le.PutUint16(req[18:], uint16(dirty.Min.Y))
	le.PutUint16(req[20:], uint16(dirty.Dx()))
	le.PutUint16(req[22:], uint16(dirty.Dy()))
	le.PutUint16(req[24:], uint16(int16(dirty.Min.X)))
	le.PutUint16(req[26:], uint16(int16(dirty.Min.Y)))
	req[28] = w.depth
	req[29] = 2 // ZPixmap
	req[30] = 0 // send_event = false
	le.PutUint32(req[32:], w.shmSeg)
	le.PutUint32(req[36:], 0) // offset
	return w.send(req)
}
