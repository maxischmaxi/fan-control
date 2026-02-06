package hwmon

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
)

var (
	fanRegex  = regexp.MustCompile(`^fan(\d+)_input$`)
	tempRegex = regexp.MustCompile(`^temp(\d+)_input$`)
	pwmRegex  = regexp.MustCompile(`^pwm(\d+)$`)
)

// Scan discovers all hwmon devices and reads their sensor values.
func Scan() ([]Device, error) {
	matches, err := filepath.Glob("/sys/class/hwmon/hwmon*")
	if err != nil {
		return nil, fmt.Errorf("scanning hwmon: %w", err)
	}
	sort.Strings(matches)

	var devices []Device
	for _, path := range matches {
		dev, err := scanDevice(path)
		if err != nil {
			continue
		}
		if len(dev.Fans) == 0 && len(dev.Temps) == 0 && len(dev.PWMs) == 0 {
			continue
		}
		devices = append(devices, dev)
	}
	return devices, nil
}

func scanDevice(path string) (Device, error) {
	name, err := readFileString(filepath.Join(path, "name"))
	if err != nil {
		return Device{}, err
	}

	dev := Device{
		Path: path,
		Name: name,
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return Device{}, err
	}

	for _, e := range entries {
		fname := e.Name()

		if m := fanRegex.FindStringSubmatch(fname); m != nil {
			num, _ := strconv.Atoi(m[1])
			dev.Fans = append(dev.Fans, readFan(path, num))
		}

		if m := tempRegex.FindStringSubmatch(fname); m != nil {
			num, _ := strconv.Atoi(m[1])
			dev.Temps = append(dev.Temps, readTemp(path, num))
		}

		if m := pwmRegex.FindStringSubmatch(fname); m != nil {
			num, _ := strconv.Atoi(m[1])
			dev.PWMs = append(dev.PWMs, readPWM(path, num))
		}
	}

	sort.Slice(dev.Fans, func(i, j int) bool { return dev.Fans[i].Number < dev.Fans[j].Number })
	sort.Slice(dev.Temps, func(i, j int) bool { return dev.Temps[i].Number < dev.Temps[j].Number })
	sort.Slice(dev.PWMs, func(i, j int) bool { return dev.PWMs[i].Number < dev.PWMs[j].Number })

	return dev, nil
}

func readFan(path string, num int) Fan {
	f := Fan{Number: num}
	f.RPM, _ = readFileInt(filepath.Join(path, fmt.Sprintf("fan%d_input", num)))
	f.Label, _ = readFileString(filepath.Join(path, fmt.Sprintf("fan%d_label", num)))
	return f
}

func readTemp(path string, num int) Temp {
	t := Temp{Number: num}
	millideg, _ := readFileInt(filepath.Join(path, fmt.Sprintf("temp%d_input", num)))
	t.Celsius = float64(millideg) / 1000.0
	t.Label, _ = readFileString(filepath.Join(path, fmt.Sprintf("temp%d_label", num)))
	return t
}

func readPWM(path string, num int) PWM {
	p := PWM{Number: num}
	p.Value, _ = readFileInt(filepath.Join(path, fmt.Sprintf("pwm%d", num)))
	p.Percent = p.Value * 100 / 255
	return p
}
