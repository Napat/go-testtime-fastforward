package service

import (
	"time"

	"github.com/Napat/go-testtime-fastforward/internal/pkg/clock"
)

type DITaskService struct {
	clock clock.IClock // เก็บ Dependency ไว้ใน Struct
}

// Inject Dependency เข้ามาตอนสร้าง Struct
func NewDITaskService(clock clock.IClock) *DITaskService {
	return &DITaskService{clock: clock}
}

func (s *DITaskService) Process() (string, error) {
	// เรียกใช้ Sleep ผ่าน Interface แทน time.Sleep() ตรงๆ
	s.clock.Sleep(3 * time.Second)
	return "done", nil
}
