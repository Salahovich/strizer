package disk

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Salahovich/strizer/internal/model"
)

const (
	blocks = "/sys/class/block"
	sector = 512
)

func word(way ...string) string {
	text, _ := os.ReadFile(filepath.Join(way...))
	return strings.TrimSpace(string(text))
}

func count(way ...string) int64 {
	n, _ := strconv.ParseInt(word(way...), 10, 64)
	return n
}

// Devices are the disks, sticks and cards, with their partitions in the order in which they are on them.
func Devices(volumes []model.Volume) []model.Device {
	// mounted is the drive behind a partition or a whole disk.
	mounted := map[string]string{}
	for source, root := range mounts() {
		for _, volume := range volumes {
			if volume.ID == root {
				mounted[under(source)] = root
			}
		}
	}
	list := []model.Device{}
	disks, _ := os.ReadDir("/sys/block")
	for _, disk := range disks {
		name := disk.Name()
		folder := filepath.Join(blocks, name)
		size := count(folder, "size") * sector
		if size == 0 || hasPrefix(name, "loop", "ram", "zram", "dm-", "md", "sr") {
			continue
		}
		device := model.Device{ID: name, Name: strings.TrimSpace(word(folder, "device/vendor") + " " + word(folder, "device/model")), Kind: kindOf(name, folder), Size: size}
		pieces := []piece{}
		inside, _ := filepath.Glob(filepath.Join(folder, name+"*"))
		for _, part := range inside {
			id := filepath.Base(part)
			one := piece{at: count(part, "start") * sector, size: count(part, "size") * sector, volume: mounted[id]}
			if one.volume == "" {
				one.name = "Not mounted"
			}
			pieces = append(pieces, one)
		}
		if root := mounted[name]; root != "" && len(pieces) == 0 {
			pieces = append(pieces, piece{size: size, volume: root})
		}
		device.Parts = parts(size, pieces)
		list = append(list, device)
	}
	return list
}

func hasPrefix(name string, starts ...string) bool {
	for _, start := range starts {
		if strings.HasPrefix(name, start) {
			return true
		}
	}
	return false
}

// under is the partition that a drive is on, also when it is encrypted or a part of a group.
func under(source string) string {
	if real, err := filepath.EvalSymlinks(source); err == nil {
		source = real
	}
	name := filepath.Base(source)
	for range 8 {
		below, _ := os.ReadDir(filepath.Join(blocks, name, "slaves"))
		if len(below) == 0 {
			break
		}
		name = below[0].Name()
	}
	return name
}

func kindOf(name, folder string) string {
	real, _ := filepath.EvalSymlinks(folder)
	switch {
	case strings.Contains(real, "/usb"):
		return "usb"
	case strings.HasPrefix(name, "mmcblk"):
		return "card"
	case strings.HasPrefix(name, "nvme"):
		return "nvme"
	case strings.HasPrefix(name, "vd"):
		return "virtual"
	case count(folder, "queue/rotational") == 1:
		return "hdd"
	}
	return "ssd"
}
