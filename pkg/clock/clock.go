package clock

import "time"

//go:generate mockgen -source=./clock.go -destination=./mock_clock/clock_mock.go -package=mock_clock

// IClock คือ Interface สำหรับจัดการเวลา เอาไว้ครอบ time ปกติ
type IClock interface {
	Now() time.Time
	Sleep(d time.Duration)
}

// RealClock คือตัวจัดการเวลาที่จะใช้รันจริงบน Production
type RealClock struct{}

func NewRealClock() *RealClock             { return &RealClock{} }
func (c *RealClock) Now() time.Time        { return time.Now() }
func (c *RealClock) Sleep(d time.Duration) { time.Sleep(d) }
