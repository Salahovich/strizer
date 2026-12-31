package disk

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/Salahovich/strizer/internal/model"
	"golang.org/x/sys/windows"
)

// What Windows is asked. None of it needs an administrator, and none of it reads or changes a file.
const (
	askExtents  = 0x560000
	askProperty = 0x2d1400
	askGeometry = 0x700a0
	askLayout   = 0x70050

	mostDevices = 32
)

// The kinds of partitions that have no letter, by the first part of their GUID.
var kindsOfParts = map[uint32]string{
	0xc12a7328: "Starts the computer",
	0xe3c9e316: "Kept by Windows",
	0xde94bba4: "Repairs Windows",
	0x0fc63daf: "Linux",
	0x0657fd6d: "Linux",
}

// Devices are the disks, sticks and cards, with their partitions in the order in which they are on them.
func Devices(volumes []model.Volume) []model.Device {
	type place struct {
		disk uint32
		at   int64
	}
	letters := map[place]string{}
	for _, volume := range volumes {
		out := ask(`\\.\`+strings.TrimSuffix(volume.ID, `\`), askExtents, nil, 1<<10)
		// One that is spread over several disks is shown on the first of them.
		if len(out) >= 32 && binary.LittleEndian.Uint32(out) > 0 {
			letters[place{binary.LittleEndian.Uint32(out[8:]), number(out, 16)}] = volume.ID
		}
	}
	list := []model.Device{}
	for n := range uint32(mostDevices) {
		path := fmt.Sprintf(`\\.\PhysicalDrive%d`, n)
		geometry := ask(path, askGeometry, nil, 256)
		if len(geometry) < 32 || number(geometry, 24) == 0 {
			continue
		}
		device := model.Device{ID: fmt.Sprint("disk", n), Size: number(geometry, 24)}
		device.Name, device.Kind = about(path)
		pieces := layout(path)
		for i := range pieces {
			at := place{n, pieces[i].at}
			if id := letters[at]; id != "" {
				pieces[i].volume, pieces[i].name = id, ""
				delete(letters, at)
			}
		}
		// A stick without a table of partitions, or a drive that begins inside of one.
		for at, id := range letters {
			if at.disk == n && len(pieces) == 0 {
				pieces = append(pieces, piece{at: at.at, size: device.Size - at.at, volume: id})
			}
		}
		device.Parts = parts(device.Size, pieces)
		list = append(list, device)
	}
	return list
}

func number(from []byte, at int) int64 { return int64(binary.LittleEndian.Uint64(from[at:])) }

// ask opens a device without any right to read or write it.
func ask(path string, what uint32, in []byte, room int) []byte {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	device, err := windows.CreateFile(name, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(device) }()
	out, got := make([]byte, room), uint32(0)
	var from *byte
	if len(in) > 0 {
		from = &in[0]
	}
	if windows.DeviceIoControl(device, what, from, uint32(len(in)), &out[0], uint32(room), &got, nil) != nil {
		return nil
	}
	return out[:got]
}

// about is the name of a device, and what kind of one it is.
func about(path string) (name, kind string) {
	property := func(id uint32) []byte {
		in := make([]byte, 12)
		binary.LittleEndian.PutUint32(in, id)
		return ask(path, askProperty, in, 1<<10)
	}
	out := property(0)
	if len(out) < 32 {
		return "", "other"
	}
	text := func(at int) string {
		from := int(binary.LittleEndian.Uint32(out[at:]))
		if from == 0 || from >= len(out) {
			return ""
		}
		value, _, _ := strings.Cut(string(out[from:]), "\x00")
		return strings.TrimSpace(value)
	}
	name = strings.Join(strings.Fields(text(12)+" "+text(16)), " ")
	// Some drivers say that a fast disk is a slow one, but still name it.
	if short, yes := strings.CutPrefix(name, "NVMe "); yes {
		return short, "nvme"
	}
	switch binary.LittleEndian.Uint32(out[28:]) {
	case 7:
		return name, "usb"
	case 12, 13:
		return name, "card"
	case 14, 15:
		return name, "virtual"
	case 17:
		return name, "nvme"
	}
	// A disk that turns has to move its head, and says so.
	if seeks := property(7); len(seeks) >= 9 {
		if seeks[8] != 0 {
			return name, "hdd"
		}
		return name, "ssd"
	}
	return name, "other"
}

func layout(path string) (list []piece) {
	const head, each = 48, 144
	out := ask(path, askLayout, nil, 64<<10)
	if len(out) < head {
		return nil
	}
	const mbr, gpt = 0, 1
	style := binary.LittleEndian.Uint32(out)
	for i := range int(binary.LittleEndian.Uint32(out[4:])) {
		at := head + i*each
		if at+each > len(out) {
			break
		}
		one := piece{at: number(out, at+8), size: number(out, at+16), name: "Without a letter"}
		if one.size <= 0 {
			continue
		}
		if style == gpt {
			if name := kindsOfParts[binary.LittleEndian.Uint32(out[at+32:])]; name != "" {
				one.name = name
			}
		}
		// An empty line, or a frame around other partitions.
		if kind := out[at+32]; style == mbr && (kind == 0 || kind == 0x05 || kind == 0x0f) {
			continue
		}
		list = append(list, one)
	}
	return list
}
