package hwmon

// Device represents a single hwmon device (e.g. nct6687, amdgpu, k10temp).
type Device struct {
	Path  string // e.g. "/sys/class/hwmon/hwmon8"
	Name  string // e.g. "nct6687", "amdgpu"
	Fans  []Fan
	Temps []Temp
	PWMs  []PWM
}

// Fan represents a fan sensor reading.
type Fan struct {
	Number int
	Label  string
	RPM    int
}

// Temp represents a temperature sensor reading.
type Temp struct {
	Number  int
	Label   string
	Celsius float64
}

// PWM represents a PWM output channel.
type PWM struct {
	Number  int
	Value   int // 0-255
	Percent int // 0-100
}
