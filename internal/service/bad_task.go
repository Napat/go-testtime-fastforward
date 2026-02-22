package service

import "time"

type BadTaskService struct{}

func NewBadTaskService() *BadTaskService {
	return &BadTaskService{}
}

func (s *BadTaskService) Process() (string, error) {
	// ปัญหา: โค้ดนี้ผูกมัดกับ package time โดยตรง (Tightly Coupled)
	time.Sleep(3 * time.Second)
	return "done", nil
}
